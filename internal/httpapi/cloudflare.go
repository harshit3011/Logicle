package httpapi

import (
	_ "embed"
	"fmt"
	"net/netip"
	"strings"
)

// cloudflareIPs lists Cloudflare's published edge ranges, one CIDR per line. A request whose
// proxy-reported peer is in one of these came through Cloudflare, so its CF-Connecting-IP header
// (set by Cloudflare, not the client) names the real visitor.
//
//go:embed cloudflare_ips.txt
var cloudflareIPs string

var cloudflareRanges = mustParseRanges(cloudflareIPs)

// parseRanges reads one CIDR per line, ignoring blank lines and # comments.
func parseRanges(s string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for i, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p, err := netip.ParsePrefix(line)
		if err != nil {
			return nil, fmt.Errorf("cloudflare_ips.txt:%d: %w", i+1, err)
		}
		out = append(out, p.Masked())
	}
	return out, nil
}

func mustParseRanges(s string) []netip.Prefix {
	p, err := parseRanges(s)
	if err != nil {
		panic(err)
	}
	return p
}

func isCloudflare(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, p := range cloudflareRanges {
		if p.Contains(a) {
			return true
		}
	}
	return false
}
