package cdp

import (
	"strings"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

func (c Config) hasExtraEmulation() bool {
	return c.Mobile || (c.DeviceScaleFactor != 0 && c.DeviceScaleFactor != 1) || c.UserAgent != ""
}

func (d *Driver) reapplyEmulation() {
	if !d.config.hasExtraEmulation() {
		return
	}
	_ = applyEmulation(d.page, d.config, d.viewportW, d.viewportH)
}

func applyEmulation(page *rod.Page, cfg Config, w, h int) error {
	metrics := &proto.EmulationSetDeviceMetricsOverride{Width: w, Height: h}
	if cfg.hasExtraEmulation() {
		metrics.Mobile = cfg.Mobile
		metrics.DeviceScaleFactor = cfg.DeviceScaleFactor
		if metrics.DeviceScaleFactor == 0 {
			metrics.DeviceScaleFactor = 1
		}
	}
	if err := page.SetViewport(metrics); err != nil {
		return err
	}
	if cfg.Mobile {
		maxTouch := 5
		if err := (proto.EmulationSetTouchEmulationEnabled{Enabled: true, MaxTouchPoints: &maxTouch}).Call(page); err != nil {
			return err
		}
	}
	if cfg.UserAgent != "" {
		override := proto.EmulationSetUserAgentOverride{
			UserAgent: cfg.UserAgent,
			Platform:  navigatorPlatform(cfg.UserAgent),
		}
		if cfg.Mobile {
			override.UserAgentMetadata = &proto.EmulationUserAgentMetadata{
				Platform: uaCHPlatform(cfg.UserAgent),
				Mobile:   true,
			}
		}
		if err := override.Call(page); err != nil {
			return err
		}
	}
	return nil
}

func navigatorPlatform(ua string) string {
	switch {
	case strings.Contains(ua, "iPhone"):
		return "iPhone"
	case strings.Contains(ua, "iPad"):
		return "iPad"
	case strings.Contains(ua, "Android"):
		return "Linux armv8l"
	case strings.Contains(ua, "Windows"):
		return "Win32"
	case strings.Contains(ua, "Macintosh"):
		return "MacIntel"
	case strings.Contains(ua, "Linux"):
		return "Linux x86_64"
	}
	return ""
}

func uaCHPlatform(ua string) string {
	switch {
	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "iPad"):
		return "iOS"
	case strings.Contains(ua, "Android"):
		return "Android"
	case strings.Contains(ua, "Windows"):
		return "Windows"
	case strings.Contains(ua, "Macintosh"):
		return "macOS"
	}
	return "Linux"
}
