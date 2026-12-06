//go:build windows

package platform

import (
	"fmt"
	"net"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
)

// windowsPlatform provides the Windows runtime facade. Features that require
// privileged packet steering or service integration remain explicitly
// unsupported until their native backends are implemented.
type windowsPlatform struct{}

func current() Platform { return windowsPlatform{} }

// DetectNetwork selects the first active, non-loopback interface with an IPv4
// address. The interface name is the Windows interface name, not an ifconfig
// device identifier.
func (windowsPlatform) DetectNetwork() (NetworkInfo, error) {
	var info NetworkInfo
	ifaces, err := net.Interfaces()
	if err != nil {
		return info, fmt.Errorf("enumerate network interfaces: %w", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.To4() == nil || ipNet.IP.IsLoopback() {
				continue
			}
			info.Interface = iface.Name
			info.IP = ipNet.IP.To4().String()
			info.Gateway = defaultGateway()
			return info, nil
		}
	}
	return info, fmt.Errorf("未找到已启用且具有 IPv4 地址的网络接口")
}

func defaultGateway() string {
	out, err := exec.Command("route", "print", "-4", "0.0.0.0").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 4 && fields[0] == "0.0.0.0" && fields[1] == "0.0.0.0" {
			return fields[2]
		}
	}
	return ""
}

func (windowsPlatform) EnableIPForward() error { return ErrNotSupported }
func (windowsPlatform) DisableIPForward() error { return ErrNotSupported }
func (windowsPlatform) IPForwardEnabled() (bool, error) { return false, ErrNotSupported }

func (windowsPlatform) IsAdmin() (bool, error) {
	return windows.GetCurrentProcessToken().IsElevated(), nil
}

func (windowsPlatform) InstallService(string) error {
	return fmt.Errorf("Windows 服务集成尚未实现")
}
func (windowsPlatform) UninstallService() error {
	return fmt.Errorf("Windows 服务集成尚未实现")
}
func (windowsPlatform) ServiceStatus() (string, error) {
	return "Windows 服务集成尚未实现", nil
}

func (windowsPlatform) SetLocalDNSToLoopback() error { return ErrNotSupported }
func (windowsPlatform) RestoreLocalDNS() error { return ErrNotSupported }
func (windowsPlatform) LocalDNSIsLoopback() (bool, error) { return false, ErrNotSupported }
