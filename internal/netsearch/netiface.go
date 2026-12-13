package netsearch

import (
	"errors"
	"net"
	"strings"
)

// virtualInterfacePrefixes are interface name prefixes that are never a
// real LAN link -- VPNs, tunnels, and virtual bridges. DetectLocalCIDR
// skips these so a VPN client (Tailscale, WireGuard, etc.) running
// alongside a real Wi-Fi/Ethernet connection doesn't get picked over the
// actual LAN, which would otherwise happen depending on whatever order the
// OS happens to report interfaces in.
var virtualInterfacePrefixes = []string{
	"tailscale", "wg", "tun", "tap", "docker", "veth", "br-", "virbr", "zt", "ppp",
}

func looksVirtual(name string) bool {
	for _, prefix := range virtualInterfacePrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// isPrivateIPv4 reports whether ip falls in one of the RFC 1918 private
// ranges -- the address space any real home/office LAN actually uses. A
// VPN's own tunnel address (Tailscale's 100.64.0.0/10 CGNAT range, a
// WireGuard peer's arbitrary /32, etc.) isn't a LAN to scan for SMB/NFS
// shares even when its interface name doesn't match
// virtualInterfacePrefixes.
func isPrivateIPv4(ip net.IP) bool {
	return ip[0] == 10 ||
		(ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31) ||
		(ip[0] == 192 && ip[1] == 168)
}

// DetectLocalCIDR finds the CIDR of the local LAN-facing IPv4 interface --
// a native-Go replacement for the original app's `ip route show default` /
// `ip addr show <iface>` shellouts. Two passes: first, only interfaces that
// pass every "this looks like a real LAN" check (not a VPN/virtual name,
// a private RFC 1918 address, and a real range rather than a lone /31 or
// /32 host address) are considered; if none qualify -- an unusual setup,
// but DetectLocalCIDR should still return something rather than erroring
// outright -- the second pass falls back to the first up, non-loopback
// IPv4 interface regardless, the original, looser behavior.
func DetectLocalCIDR() (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	var fallback string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipnet.IP.To4()
			if ip4 == nil {
				continue
			}
			if fallback == "" {
				fallback = ipnet.String()
			}
			ones, _ := ipnet.Mask.Size()
			if looksVirtual(iface.Name) || !isPrivateIPv4(ip4) || ones >= 31 {
				continue
			}
			return ipnet.String(), nil
		}
	}
	if fallback != "" {
		return fallback, nil
	}
	return "", errors.New("no active network interface found")
}
