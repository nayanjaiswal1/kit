package netguard

import (
	"net"
	"testing"
)

func TestIsDenylisted(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{"rfc1918 10/8", "10.1.2.3", true},
		{"rfc1918 172.16/12 low", "172.16.0.1", true},
		{"rfc1918 172.16/12 high", "172.31.255.254", true},
		{"rfc1918 192.168/16", "192.168.1.1", true},

		{"ipv6 ULA fc00::/7 low", "fc00::1", true},
		{"ipv6 ULA fc00::/7 high", "fdff:ffff::1", true},

		{"ipv4 loopback", "127.0.0.1", true},
		{"ipv4 loopback other", "127.5.5.5", true},
		{"ipv6 loopback", "::1", true},

		{"ipv4 link-local", "169.254.1.1", true},
		{"ipv6 link-local", "fe80::1", true},

		{"aws/gcp/azure/do metadata v4", "169.254.169.254", true},
		{"aws metadata v6", "fd00:ec2::254", true},

		{"ipv4 unspecified", "0.0.0.0", true},
		{"ipv6 unspecified", "::", true},

		{"ipv4-mapped private", "::ffff:10.0.0.1", true},
		{"ipv4-mapped loopback", "::ffff:127.0.0.1", true},
		{"ipv4-mapped link-local metadata", "::ffff:169.254.169.254", true},
		{"ipv4-mapped public", "::ffff:8.8.8.8", false},

		{"cgnat", "100.64.0.1", true},
		{"cgnat high", "100.127.255.254", true},
		{"cgnat just outside", "100.128.0.1", false},
		{"benchmarking", "198.18.0.1", true},
		{"benchmarking high", "198.19.255.254", true},
		{"this-network", "0.1.2.3", true},
		{"nat64 embedding metadata", "64:ff9b::a9fe:a9fe", true},
		{"6to4", "2002:a9fe:a9fe::1", true},

		{"ietf protocol assignments", "192.0.0.170", true},
		{"reserved class e", "240.0.0.1", true},
		{"limited broadcast", "255.255.255.255", true},
		{"ipv4 multicast", "224.0.0.1", true},
		{"ipv6 multicast", "ff02::1", true},
		{"local-use nat64", "64:ff9b:1::a9fe:a9fe", true},
		{"teredo", "2001:0:4136:e378::1", true},
		{"ipv6 site-local", "fec0::1", true},

		{"public v4 dns", "8.8.8.8", false},
		{"public v4 other", "1.1.1.1", false},
		{"public v6", "2606:4700:4700::1111", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.ip)
			if ip == nil {
				t.Fatalf("net.ParseIP(%q) returned nil", tt.ip)
			}
			if got := IsDenylisted(ip); got != tt.want {
				t.Errorf("IsDenylisted(%s) = %v, want %v", tt.ip, got, tt.want)
			}
		})
	}
}

func TestIsDenylistedNil(t *testing.T) {
	if !IsDenylisted(nil) {
		t.Error("IsDenylisted(nil) = false, want true (fail closed)")
	}
}
