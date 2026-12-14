package ip

import (
	_ "embed"
	"net/netip"
	"strings"
	"sync"
)

// Updated by running scripts/update_apple_private_relay (make apple_private_relay).
//
//go:embed apple_private_relay.txt
var applePrivateRelay string

var defaultWhitelist = sync.OnceValues(func() ([]addrRange, []addrRange) {
	ranges, _ := parseRanges(strings.NewReader(applePrivateRelay), nil)
	return mergeAddrRanges(ranges)
})

// isDefaultWhitelisted reports whether an IP address belongs to a network used by regular visitors, like Apple Private Relay.
func isDefaultWhitelisted(ip string) bool {
	addr, err := netip.ParseAddr(ip)

	if err != nil {
		return false
	}

	addr = addr.Unmap()
	v4, v6 := defaultWhitelist()

	if addr.Is4() {
		return findAddrRange(v4, addr)
	}

	return findAddrRange(v6, addr)
}
