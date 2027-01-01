//go:build !windows

package cdp

import "github.com/go-rod/rod/lib/launcher"

func configureBrowserProcessJob(_ *launcher.Launcher, _ string) error {
	return nil
}
