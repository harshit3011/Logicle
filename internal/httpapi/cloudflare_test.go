package httpapi

import "testing"

func TestEmbeddedCloudflareRanges(t *testing.T) {
	var v4, v6 int
	for _, p := range cloudflareRanges {
		if p.Addr().Is4() {
			v4++
		} else {
			v6++
		}
	}
	if v4 < 10 || v6 < 5 {
		t.Fatalf("suspiciously few ranges: %d IPv4, %d IPv6", v4, v6)
	}
	for ip, want := range map[string]bool{
		"172.70.1.2": true, "104.16.0.1": true, "2606:4700::1": true, "::ffff:162.158.1.1": true,
		"203.0.113.50": false, "8.8.8.8": false, "2001:db8::1": false, "garbage": false,
	} {
		if got := isCloudflare(ip); got != want {
			t.Errorf("isCloudflare(%s) = %v, want %v", ip, got, want)
		}
	}
}

func TestParseRangesRejectsJunk(t *testing.T) {
	if _, err := parseRanges("# ok\n1.2.3.0/24\nnot-a-cidr\n"); err == nil {
		t.Fatal("want an error naming the bad line")
	}
}
