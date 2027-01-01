package cdp

import "testing"

func TestHasExtraEmulation(t *testing.T) {
	tests := []struct {
		cfg  Config
		want bool
	}{
		{Config{}, false},
		{Config{DeviceScaleFactor: 1}, false},
		{Config{DeviceScaleFactor: 3}, true},
		{Config{Mobile: true}, true},
		{Config{UserAgent: "x"}, true},
	}
	for _, tt := range tests {
		if got := tt.cfg.hasExtraEmulation(); got != tt.want {
			t.Errorf("%+v.hasExtraEmulation() = %v, want %v", tt.cfg, got, tt.want)
		}
	}
}

func TestUserAgentPlatforms(t *testing.T) {
	const iphone = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1"
	if got := navigatorPlatform(iphone); got != "iPhone" {
		t.Errorf("navigatorPlatform = %q, want iPhone", got)
	}
	if got := uaCHPlatform(iphone); got != "iOS" {
		t.Errorf("uaCHPlatform = %q, want iOS", got)
	}
}
