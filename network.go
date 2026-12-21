package envguard

import "net/netip"

func validateIPValue(value string) string {
	if _, err := netip.ParseAddr(value); err != nil {
		return "must be a valid IPv4 or IPv6 address"
	}
	return ""
}

func validateCIDRValue(value string) string {
	if _, err := netip.ParsePrefix(value); err != nil {
		return "must be a valid CIDR prefix such as 10.0.0.0/8 or 2001:db8::/32"
	}
	return ""
}
