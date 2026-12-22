//go:build !windows

package platform

import (
	"context"
	"errors"
)

var errNoAutostart = errors.New("--install and --uninstall are only supported on Windows; use your service manager (e.g. systemd or launchd)")

type unixPlatform struct{}

func current() Interface { return unixPlatform{} }

func (unixPlatform) LoadProxyInfo(context.Context, string) (ProxyInfo, error) {
	return ProxyInfo{}, nil
}
func (unixPlatform) Install(string) error { return errNoAutostart }
func (unixPlatform) Uninstall() error     { return errNoAutostart }
