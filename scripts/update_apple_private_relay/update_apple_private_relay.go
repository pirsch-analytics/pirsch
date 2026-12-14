package main

import (
	"bufio"
	"fmt"
	"log"
	"math/bits"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"sort"
	"strings"
)

const (
	appleEgressIPRanges = "https://mask-api.icloud.com/egress-ip-ranges.csv"
	outputPath          = "pkg/ingest/ip/apple_private_relay.txt"
)

type addrRange struct {
	from, to netip.Addr
}

// run this script from the root directory to update the apple_private_relay.txt
func main() {
	log.Println("Updating Apple Private Relay whitelist")
	resp, err := http.Get(appleEgressIPRanges)

	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		log.Fatalf("Error downloading Apple Private Relay egress IP ranges: unexpected status code %d", resp.StatusCode)
	}

	var ranges []addrRange
	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		cidr, _, _ := strings.Cut(scanner.Text(), ",")
		prefix, err := netip.ParsePrefix(strings.TrimSpace(cidr))

		if err != nil {
			continue
		}

		prefix = prefix.Masked()
		ranges = append(ranges, addrRange{from: prefix.Addr(), to: lastAddr(prefix)})
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	if len(ranges) == 0 {
		log.Fatal("Apple Private Relay egress IP list is empty")
	}

	merged := mergeRanges(ranges)
	var out strings.Builder
	out.WriteString(fmt.Sprintf("# Apple Private Relay egress IP ranges, generated from %s\n", appleEgressIPRanges))
	n := 0

	for _, r := range merged {
		for _, prefix := range rangeToPrefixes(r.from, r.to) {
			out.WriteString(prefix.String())
			out.WriteString("\n")
			n++
		}
	}

	if err := os.WriteFile(outputPath, []byte(out.String()), 0644); err != nil {
		log.Fatal(err)
	}

	log.Printf("Done! %d entries merged into %d networks", len(ranges), n)
}

func lastAddr(prefix netip.Prefix) netip.Addr {
	b := prefix.Addr().AsSlice()

	for i := range b {
		networkBits := prefix.Bits() - i*8

		if networkBits <= 0 {
			b[i] = 0xff
		} else if networkBits < 8 {
			b[i] |= 0xff >> networkBits
		}
	}

	addr, _ := netip.AddrFromSlice(b)
	return addr
}

func mergeRanges(ranges []addrRange) []addrRange {
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].from.BitLen() != ranges[j].from.BitLen() {
			return ranges[i].from.BitLen() < ranges[j].from.BitLen()
		}

		return ranges[i].from.Less(ranges[j].from)
	})
	merged := make([]addrRange, 0, len(ranges))

	for _, r := range ranges {
		if n := len(merged); n > 0 {
			last := &merged[n-1]

			if last.from.BitLen() == r.from.BitLen() && (last.to.Compare(r.from) >= 0 || last.to.Next() == r.from) {
				if r.to.Compare(last.to) > 0 {
					last.to = r.to
				}

				continue
			}
		}

		merged = append(merged, r)
	}

	return merged
}

// rangeToPrefixes splits an IP range into the smallest list of CIDR networks covering it.
func rangeToPrefixes(from, to netip.Addr) []netip.Prefix {
	var prefixes []netip.Prefix

	for from.IsValid() && from.Compare(to) <= 0 {
		bitLen := from.BitLen()
		size := trailingZeroBits(from)

		for size > 0 {
			prefix := netip.PrefixFrom(from, bitLen-size)

			if lastAddr(prefix).Compare(to) <= 0 {
				break
			}

			size--
		}

		prefix := netip.PrefixFrom(from, bitLen-size)
		prefixes = append(prefixes, prefix)
		from = lastAddr(prefix).Next()
	}

	return prefixes
}

func trailingZeroBits(addr netip.Addr) int {
	b := addr.AsSlice()
	n := 0

	for _, v := range slices.Backward(b) {
		if v != 0 {
			return n + bits.TrailingZeros8(v)
		}

		n += 8
	}

	return n
}
