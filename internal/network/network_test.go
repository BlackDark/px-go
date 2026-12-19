package network

import (
	"context"
	"net/netip"
	"testing"
)

func TestMatchIPPatterns(t *testing.T) {
	matcher, err := Parse("127.0.0.1,192.168.1.*,10.0.0.1-10.0.0.9,172.16.0.0/16")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ip   string
		want bool
	}{
		{"127.0.0.1", true},
		{"192.168.1.55", true},
		{"10.0.0.8", true},
		{"172.16.2.1", true},
		{"8.8.8.8", false},
	} {
		if got := matcher.MatchIP(netip.MustParseAddr(tc.ip)); got != tc.want {
			t.Fatalf("MatchIP(%s)=%v want %v", tc.ip, got, tc.want)
		}
	}
}

func TestMatchHostDomains(t *testing.T) {
	matcher, err := Parse("example.com,<local>")
	if err != nil {
		t.Fatal(err)
	}
	resolver := func(_ context.Context, host string) ([]netip.Addr, error) {
		if host == "localhost" {
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		}
		return nil, nil
	}
	if !matcher.MatchHost(context.Background(), "api.example.com", resolver) {
		t.Fatal("expected subdomain match")
	}
	if !matcher.MatchHost(context.Background(), "localhost", resolver) {
		t.Fatal("expected local match")
	}
	if matcher.MatchHost(context.Background(), "google.com", resolver) {
		t.Fatal("unexpected match")
	}
}

func TestMatchIPv6AgainstIPv4RangesDoesNotPanic(t *testing.T) {
	matcher, err := Parse("192.168.1.*,10.0.0.1-10.0.0.9")
	if err != nil {
		t.Fatal(err)
	}
	if matcher.MatchIP(netip.MustParseAddr("::1")) {
		t.Fatal("expected ::1 not to match IPv4 ranges")
	}
	if matcher.MatchIP(netip.MustParseAddr("2001:db8::1")) {
		t.Fatal("expected IPv6 not to match IPv4 ranges")
	}
	if matcher.MatchIP(netip.Addr{}) {
		t.Fatal("expected invalid Addr not to match")
	}
}

func TestParseHyphenatedHostnames(t *testing.T) {
	matcher, err := Parse("my-app.corp.local,git-internal.example.com,10.0.0.1-10.0.0.5")
	if err != nil {
		t.Fatalf("Parse failed on hyphenated hostnames: %v", err)
	}
	if !matcher.MatchHost(context.Background(), "my-app.corp.local", nil) {
		t.Fatal("expected exact hyphenated hostname match")
	}
	if !matcher.MatchHost(context.Background(), "api.my-app.corp.local", nil) {
		t.Fatal("expected subdomain of hyphenated hostname to match")
	}
	if !matcher.MatchIP(netip.MustParseAddr("10.0.0.3")) {
		t.Fatal("expected IP range to still match")
	}
	for _, invalid := range []string{"10.0.0.1-notanip", "10.0.0.9-10.0.0.1", "10.0.0.1-::1"} {
		if _, err := Parse(invalid); err == nil {
			t.Fatalf("expected error for invalid range %q", invalid)
		}
	}
}

func TestParseInvalidWildcardOctets(t *testing.T) {
	for _, bad := range []string{"999.0.0.*", "-1.0.0.*", "192.168.256.*", "192.168.*"} {
		if _, err := Parse(bad); err == nil {
			t.Fatalf("expected error for invalid wildcard %q", bad)
		}
	}
}

func TestMatchHostSkipsDNSWithoutIPRules(t *testing.T) {
	for _, rule := range []string{"", "example.com,corp.local"} {
		matcher, err := Parse(rule)
		if err != nil {
			t.Fatal(err)
		}
		called := false
		resolver := func(context.Context, string) ([]netip.Addr, error) {
			called = true
			return nil, nil
		}
		if matcher.MatchHost(context.Background(), "external.invalid", resolver) {
			t.Fatalf("rule %q unexpectedly matched external.invalid", rule)
		}
		if called {
			t.Fatalf("rule %q invoked DNS resolver despite having no IP rules", rule)
		}
	}
}

func TestLocalMatchesIPv6Loopback(t *testing.T) {
	matcher, err := Parse("<local>")
	if err != nil {
		t.Fatal(err)
	}
	if !matcher.MatchIP(netip.MustParseAddr("::1")) {
		t.Fatal("expected <local> to match ::1")
	}
}
