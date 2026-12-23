//go:build !windows

package platform

import "testing"

func TestAutostartUnsupportedOffWindows(t *testing.T) {
	if Current().Install("px.ini") == nil {
		t.Error("Install: want error")
	}
	if Current().Uninstall() == nil {
		t.Error("Uninstall: want error")
	}
}
