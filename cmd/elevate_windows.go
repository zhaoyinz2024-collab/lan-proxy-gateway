//go:build windows

package cmd

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var shellExecuteW = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

// reexecWithSudo uses the Windows UAC consent prompt to relaunch this command
// with an elevated token. The name is retained to match the Unix call site.
func reexecWithSudo() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate executable: %w", err)
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	params := make([]string, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		params = append(params, syscall.EscapeArg(arg))
	}
	paramText, err := windows.UTF16PtrFromString(strings.Join(params, " "))
	if err != nil {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	dirPtr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	result, _, callErr := shellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(paramText)),
		uintptr(unsafe.Pointer(dirPtr)),
		1,
	)
	if result <= 32 {
		if callErr != syscall.Errno(0) {
			return fmt.Errorf("UAC elevation failed: %w", callErr)
		}
		return fmt.Errorf("UAC elevation failed (ShellExecuteW result %d)", result)
	}
	// The elevated child now owns the command. Do not continue the operation\n\t// in this unelevated parent process.\n\tos.Exit(0)\n\treturn nil\n}
