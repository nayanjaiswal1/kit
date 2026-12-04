package netguard

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

func GuardedTransport(dialTimeout time.Duration) *http.Transport {
	dialer := &net.Dialer{Timeout: dialTimeout}
	transport := http.DefaultTransport.(*http.Transport).Clone()

	transport.Proxy = nil
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("netguard: parse dial address %q: %w", addr, err)
		}
		if ip := net.ParseIP(host); ip != nil {
			if IsDenylisted(ip) {
				return nil, fmt.Errorf("netguard: refusing to dial denylisted address %s", host)
			}
			return dialer.DialContext(ctx, network, addr)
		}

		ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
		if err != nil {
			return nil, fmt.Errorf("netguard: resolve %q: %w", host, err)
		}
		for _, ip := range ips {
			if IsDenylisted(ip) {
				continue
			}
			conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if dialErr == nil {
				return conn, nil
			}
			err = dialErr
		}
		if err == nil {
			err = fmt.Errorf("netguard: all resolved addresses for %q are denylisted", host)
		}
		return nil, fmt.Errorf("netguard: dial %q: %w", host, err)
	}
	return transport
}

const maxRedirects = 5

func NewHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: GuardedTransport(timeout),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("netguard: stopped after %d redirects", maxRedirects)
			}
			if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return fmt.Errorf("netguard: refusing https to %s redirect", req.URL.Scheme)
			}
			return nil
		},
	}
}
