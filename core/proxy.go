package core

import (
	"fmt"
	"net"
	"net/netip"
	"strings"

	"github.com/gofiber/fiber/v2"
)

var privateRanges = []string{
	"127.0.0.0/8", "::1/128", // loopback
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", // RFC 1918
	"100.64.0.0/10", // CGNAT, used by some platforms' internal networks
	"fc00::/7",      // IPv6 unique local
}

// trustedProxies parses server.trusted-proxies into prefixes. It panics on a
// value it cannot read, so the mistake shows at startup.
func trustedProxies(spec string) []netip.Prefix {
	var out []netip.Prefix
	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		switch {
		case item == "":
			continue
		case strings.EqualFold(item, "private"):
			for _, r := range privateRanges {
				out = append(out, netip.MustParsePrefix(r))
			}
			continue
		}
		if p, err := netip.ParsePrefix(item); err == nil {
			out = append(out, p.Masked())
			continue
		}
		addr, err := netip.ParseAddr(item)
		if err != nil {
			panic(fmt.Sprintf("keel: invalid server.trusted-proxies entry %q", item))
		}
		out = append(out, netip.PrefixFrom(addr.Unmap(), addr.Unmap().BitLen()))
	}
	return out
}

func isTrusted(prefixes []netip.Prefix, ip string) bool {
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, p := range prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// proxyConfig fills the Fiber settings that make c.IP() return the client
// behind a trusted proxy, and returns the middleware that normalises
// X-Forwarded-For before anything reads it.
func proxyConfig(s ServerConfig, cfg *fiber.Config) fiber.Handler {
	header := strings.TrimSpace(s.ProxyHeader)
	if header == "" {
		return nil
	}
	prefixes := trustedProxies(s.TrustedProxies)
	if len(prefixes) == 0 {
		panic("keel: server.proxy-header needs server.trusted-proxies (IPs, CIDRs or \"private\"); without it any client could set its own IP")
	}
	cfg.ProxyHeader = header
	cfg.EnableTrustedProxyCheck = true
	cfg.EnableIPValidation = true
	for _, p := range prefixes {
		cfg.TrustedProxies = append(cfg.TrustedProxies, p.String())
	}

	if !strings.EqualFold(header, fiber.HeaderXForwardedFor) {
		return nil
	}
	return func(c *fiber.Ctx) error {
		if !isTrusted(prefixes, remoteIP(c)) {
			return c.Next()
		}
		// Proxies append to X-Forwarded-For, so its left end is whatever the
		// client sent. The client is the rightmost address that is not one of
		// our proxies.
		var hops []string
		c.Request().Header.VisitAll(func(k, v []byte) {
			if strings.EqualFold(string(k), fiber.HeaderXForwardedFor) {
				for _, h := range strings.Split(string(v), ",") {
					if h = strings.TrimSpace(h); h != "" {
						hops = append(hops, h)
					}
				}
			}
		})
		client := ""
		for i := len(hops) - 1; i >= 0; i-- {
			if !isTrusted(prefixes, hops[i]) {
				client = hops[i]
				break
			}
		}
		if client == "" && len(hops) > 0 {
			client = hops[0]
		}
		c.Request().Header.Del(fiber.HeaderXForwardedFor)
		if client != "" {
			c.Request().Header.Set(fiber.HeaderXForwardedFor, client)
		}
		return c.Next()
	}
}

func remoteIP(c *fiber.Ctx) string {
	if addr, ok := c.Context().RemoteAddr().(*net.TCPAddr); ok {
		return addr.IP.String()
	}
	return c.Context().RemoteIP().String()
}
