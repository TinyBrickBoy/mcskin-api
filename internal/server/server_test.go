package server

import (
	"net/http"
	"net/url"
	"testing"
)

func httpRequestWithQuery(key, value string) *http.Request {
	u := &url.URL{Path: "/"}
	if value != "" {
		u.RawQuery = key + "=" + url.QueryEscape(value)
	}
	return &http.Request{URL: u}
}

func TestValidPlayerName(t *testing.T) {
	valid := []string{
		"Notch",
		"jeb_",
		"Dream",
		"a",
		"Player_123",
		"069a79f444e94726a5befca90e38aaf5",
		"069a79f4-44e9-4726-a5be-fca90e38aaf5",
	}
	for _, p := range valid {
		if !validPlayerName(p) {
			t.Errorf("expected %q to be valid", p)
		}
	}

	invalid := []string{
		"",
		"name with spaces",
		"../../etc/passwd",
		"player?foo=bar",
		"player#fragment",
		"player/slash",
		"<script>alert(1)</script>",
		"name@domain",
		"a-name-with-dashes-but-not-uuid",
	}
	for _, p := range invalid {
		if validPlayerName(p) {
			t.Errorf("expected %q to be invalid", p)
		}
	}
}

func TestParseSize(t *testing.T) {
	tests := []struct {
		query string
		want  int
	}{
		{"", defaultSize},
		{"128", 128},
		{"1", 1},
		{"512", 512},
		{"999", maxSize},
		{"0", defaultSize},
		{"-5", defaultSize},
		{"abc", defaultSize},
	}
	for _, tt := range tests {
		r := httpRequestWithQuery("size", tt.query)
		if got := parseSize(r); got != tt.want {
			t.Errorf("parseSize(%q) = %d, want %d", tt.query, got, tt.want)
		}
	}
}
