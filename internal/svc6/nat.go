// SPDX-License-Identifier: AGPL-3.0-only

package svc6

import (
	"net/http"
	"strings"

	"github.com/openpak/xb-voice/internal/xmatch"
)

// Xbox Live XONLINE_NAT_* values (0/unknown fails open).
const (
	NATUnknown  uint8 = 0
	NATOpen     uint8 = 1
	NATModerate uint8 = 2
	NATStrict   uint8 = 3
)

// NATTypeHeader carries the console's reported XONLINE_NAT_* value when supplied
// by the gateway or client context.
const NATTypeHeader = "X-XB-NAT-Type"

func normalizeNAT(nat uint8) uint8 {
	if nat >= NATOpen && nat <= NATStrict {
		return nat
	}
	return NATUnknown
}

func parseNATType(raw string) uint8 {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "open":
		return NATOpen
	case "2", "moderate":
		return NATModerate
	case "3", "strict":
		return NATStrict
	default:
		return NATUnknown
	}
}

func natFromHeader(h http.Header) uint8 {
	if h == nil {
		return NATUnknown
	}
	for _, key := range []string{NATTypeHeader, "X-NAT-Type", "X-Xbox-NAT-Type"} {
		if v := h.Get(key); v != "" {
			return parseNATType(v)
		}
	}
	return NATUnknown
}

func isPrivateIPv4(ip [4]byte) bool {
	return ip[0] == 10 ||
		(ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31) ||
		(ip[0] == 192 && ip[1] == 168) ||
		(ip[0] == 169 && ip[1] == 254) ||
		ip[0] == 127
}

func sameSubnet24(a, b [4]byte) bool {
	return a[0] == b[0] && a[1] == b[1] && a[2] == b[2]
}

// sameLAN reports whether two XNADDR values represent consoles on the same local network.
func sameLAN(host, client xmatch.Addr) bool {
	var zero [4]byte
	hLAN := host.Ina()
	hPub := host.InaOnline()
	cLAN := client.Ina()
	cPub := client.InaOnline()

	if hPub != zero && hPub == cPub {
		if hLAN == cLAN {
			return true
		}
		return hLAN != zero && cLAN != zero && sameSubnet24(hLAN, cLAN)
	}
	if hPub == zero && cPub == zero && hLAN != zero && cLAN != zero &&
		isPrivateIPv4(hLAN) && isPrivateIPv4(cLAN) {
		return hLAN == cLAN || sameSubnet24(hLAN, cLAN)
	}
	return false
}

// natCompatible checks whether a host and client can connect peer-to-peer.
// Unknown NAT fails open; same-LAN peers are always compatible; strict x strict
// and strict x moderate are refused across distinct networks.
func natCompatible(hostNAT, clientNAT uint8, onSameLAN bool) bool {
	if onSameLAN {
		return true
	}
	h := normalizeNAT(hostNAT)
	c := normalizeNAT(clientNAT)
	if h == NATUnknown || c == NATUnknown {
		return true
	}
	if h == NATStrict && (c == NATModerate || c == NATStrict) {
		return false
	}
	if c == NATStrict && (h == NATModerate || h == NATStrict) {
		return false
	}
	return true
}
