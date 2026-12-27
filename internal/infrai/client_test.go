package infrai

import "testing"

func TestTenantHostnameRecordUsesZone(t *testing.T) {
	cases := []struct {
		name string
		zone string
		host string
		want string
	}{
		{"tenant hostname", "zone_42", "studio.example.com", "zone_42"},
		{"second tenant", "zone_99", "press.example.com", "zone_99"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := recordPayload(tc.zone, "CNAME", "@", tc.host)
			if got := payload["zone_id"]; got != tc.want {
				t.Fatalf("record key for %s = %q, want %q", tc.host, got, tc.want)
			}
			if _, exists := payload["domain"]; exists {
				t.Fatal("record payload must be keyed by zone_id")
			}
		})
	}
}
