package network

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

type Resolver func(context.Context, string) ([]netip.Addr, error)

type ipRange struct {
	start netip.Addr
	end   netip.Addr
}

type Matcher struct {
	all      bool
	ranges   []ipRange
	prefixes []netip.Prefix
	domains  []string
	hosts    map[string]struct{}
}

func Parse(value string) (*Matcher, error) {
	m := &Matcher{hosts: map[string]struct{}{}}
	for _, item := range splitCSV(value) {
		switch {
		case item == "*" || item == "*.*.*.*":
			m.all = true
		case strings.EqualFold(item, "<local>"):
			m.domains = append(m.domains, "localhost")
			m.prefixes = append(m.prefixes,
				netip.MustParsePrefix("127.0.0.0/8"),
				netip.MustParsePrefix("::1/128"),
			)
		case strings.Contains(item, "/"):
			prefix, err := netip.ParsePrefix(item)
			if err != nil {
				return nil, err
			}
			m.prefixes = append(m.prefixes, prefix.Masked())
		case strings.Contains(item, "*"):
			rng, err := wildcardRange(item)
			if err != nil {
				return nil, err
			}
			m.ranges = append(m.ranges, rng)
		case isIP(item):
			addr, _ := netip.ParseAddr(item)
			m.prefixes = append(m.prefixes, netip.PrefixFrom(addr.Unmap(), addr.BitLen()))
		default:
			if rng, ok, err := parseIPRange(item); err != nil {
				return nil, err
			} else if ok {
				m.ranges = append(m.ranges, rng)
				continue
			}
			item = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(item), "."))
			m.domains = append(m.domains, item)
			m.hosts[item] = struct{}{}
		}
	}
	return m, nil
}

func (m *Matcher) MatchIP(ip netip.Addr) bool {
	if m == nil || !ip.IsValid() {
		return false
	}
	if m.all {
		return true
	}
	ip = ip.Unmap()
	for _, prefix := range m.prefixes {
		if prefix.Contains(ip) {
			return true
		}
	}
	for _, rng := range m.ranges {
		if ip.Is4() == rng.start.Is4() && ip.Is4() == rng.end.Is4() &&
			ip.Compare(rng.start) >= 0 && ip.Compare(rng.end) <= 0 {
			return true
		}
	}
	return false
}

func (m *Matcher) MatchHost(ctx context.Context, host string, resolver Resolver) bool {
	if m == nil {
		return false
	}
	host = normalizeHost(host)
	if host == "" {
		return false
	}
	if m.all {
		return true
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return m.MatchIP(ip)
	}
	if _, ok := m.hosts[host]; ok {
		return true
	}
	for _, domain := range m.domains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	if len(m.prefixes) == 0 && len(m.ranges) == 0 {
		return false
	}
	if resolver == nil {
		resolver = DefaultResolver
	}
	ips, err := resolver(ctx, host)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(ips, m.MatchIP)
}

func DefaultResolver(ctx context.Context, host string) ([]netip.Addr, error) {
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	out := make([]netip.Addr, 0, len(addrs))
	for _, ip := range addrs {
		out = append(out, ip.Unmap())
	}
	return out, nil
}

func normalizeHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	if strings.Contains(host, ":") {
		if h, _, err := net.SplitHostPort(host); err == nil {
			return strings.Trim(h, "[]")
		}
	}
	return strings.Trim(host, "[]")
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func parseIPRange(item string) (ipRange, bool, error) {
	if strings.Count(item, "-") != 1 {
		return ipRange{}, false, nil
	}
	left, right, _ := strings.Cut(item, "-")
	start, errStart := netip.ParseAddr(strings.TrimSpace(left))
	end, errEnd := netip.ParseAddr(strings.TrimSpace(right))
	if errStart != nil && errEnd != nil {
		// Neither side is an IP address; treat as a hyphenated hostname.
		return ipRange{}, false, nil
	}
	if errStart != nil {
		return ipRange{}, false, fmt.Errorf("invalid IP range %q: %w", item, errStart)
	}
	if errEnd != nil {
		return ipRange{}, false, fmt.Errorf("invalid IP range %q: %w", item, errEnd)
	}
	start, end = start.Unmap(), end.Unmap()
	if start.Is4() != end.Is4() {
		return ipRange{}, false, fmt.Errorf("invalid IP range %q: mixed address families", item)
	}
	if start.Compare(end) > 0 {
		return ipRange{}, false, fmt.Errorf("invalid IP range %q: start after end", item)
	}
	return ipRange{start: start, end: end}, true, nil
}

func wildcardRange(pattern string) (ipRange, error) {
	parts := strings.Split(pattern, ".")
	if len(parts) != 4 {
		return ipRange{}, fmt.Errorf("invalid wildcard %q", pattern)
	}
	startParts := make([]string, 4)
	endParts := make([]string, 4)
	for i, part := range parts {
		switch part {
		case "*":
			startParts[i] = "0"
			endParts[i] = "255"
		default:
			v, err := strconv.Atoi(part)
			if err != nil || v < 0 || v > 255 {
				return ipRange{}, fmt.Errorf("invalid wildcard %q", pattern)
			}
			startParts[i] = strconv.Itoa(v)
			endParts[i] = strconv.Itoa(v)
		}
	}
	start, err := netip.ParseAddr(strings.Join(startParts, "."))
	if err != nil {
		return ipRange{}, fmt.Errorf("invalid wildcard %q: %w", pattern, err)
	}
	end, err := netip.ParseAddr(strings.Join(endParts, "."))
	if err != nil {
		return ipRange{}, fmt.Errorf("invalid wildcard %q: %w", pattern, err)
	}
	return ipRange{start: start, end: end}, nil
}

func isIP(value string) bool {
	_, err := netip.ParseAddr(value)
	return err == nil
}
