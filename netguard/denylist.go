package netguard

import (
	"net"
)

var extraDenied = mustCIDRs("100.64.0.0/10", "198.18.0.0/15", "0.0.0.0/8", "192.0.0.0/24", "240.0.0.0/4",
	"64:ff9b::/96", "64:ff9b:1::/48", "2002::/16", "2001::/32", "fec0::/10")

func mustCIDRs(cidrs ...string) []*net.IPNet {
	nets := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic("netguard: bad CIDR " + c + ": " + err.Error())
		}
		nets = append(nets, n)
	}
	return nets
}

var awsIMDSv6 = net.ParseIP("fd00:ec2::254")

var metadataV4 = net.ParseIP("169.254.169.254")

func IsDenylisted(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsMulticast() {
		return true
	}
	for _, n := range extraDenied {
		if n.Contains(ip) {
			return true
		}
	}
	return ip.Equal(metadataV4) || ip.Equal(awsIMDSv6)
}
