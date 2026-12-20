package main

import "testing"

func TestAnnualCDN(t *testing.T) {
	for _, raw := range []string{"https://cdn.ruguoapp.com/a.png", "https://cdnv2.ruguoapp.com/fixture.jpg", "https://resources.jellow.club/a"} {
		if !annualCDN(raw) {
			t.Errorf("expected valid CDN: %s", raw)
		}
	}
	for _, raw := range []string{"http://cdn.ruguoapp.com/a", "https://cdn.ruguoapp.com.example.org/a", "https://127.0.0.1/private", "https://cdn.ruguoapp.com:1234/a", "https://u@cdn.ruguoapp.com/a", "data:image/png;base64,abcd", "https://api.ruguoapp.com/sessions.create"} {
		if annualCDN(raw) {
			t.Errorf("not a permitted photo host: %s", raw)
		}
	}
}
