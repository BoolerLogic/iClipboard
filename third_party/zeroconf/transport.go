package zeroconf

import (
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// Windows cannot choose the outgoing interface through WriteTo control messages.
// Serialize setting the socket interface and sending, including startup announcements.
var multicastWriteMu sync.Mutex

func writeMulticast4(conn *ipv4.PacketConn, data []byte, iface *net.Interface) error {
	multicastWriteMu.Lock()
	defer multicastWriteMu.Unlock()
	if runtime.GOOS == "windows" {
		if err := conn.SetMulticastInterface(iface); err != nil {
			return err
		}
		_, err := conn.WriteTo(data, nil, ipv4Addr)
		return err
	}
	_, err := conn.WriteTo(data, &ipv4.ControlMessage{IfIndex: iface.Index}, ipv4Addr)
	return err
}
func writeMulticast6(conn *ipv6.PacketConn, data []byte, iface *net.Interface) error {
	multicastWriteMu.Lock()
	defer multicastWriteMu.Unlock()
	if runtime.GOOS == "windows" {
		if err := conn.SetMulticastInterface(iface); err != nil {
			return err
		}
		_, err := conn.WriteTo(data, nil, ipv6Addr)
		return err
	}
	_, err := conn.WriteTo(data, &ipv6.ControlMessage{IfIndex: iface.Index}, ipv6Addr)
	return err
}

func normalizeHostName(host, domain string) string {
	host = trimDot(host)
	domain = trimDot(domain)
	if !equalDomainSuffix(host, domain) {
		host += "." + domain
	}
	return host + "."
}

func equalDomainSuffix(host, domain string) bool {
	return strings.EqualFold(host, domain) || strings.HasSuffix(strings.ToLower(host), "."+strings.ToLower(domain))
}

func (s *Server) addressesOnInterface(ips []net.IP, index int) []net.IP {
	iface, err := net.InterfaceByIndex(index)
	if err != nil {
		return nil
	}
	addresses, err := iface.Addrs()
	if err != nil {
		return nil
	}
	var result []net.IP
	for _, ip := range ips {
		for _, address := range addresses {
			local, _, err := net.ParseCIDR(address.String())
			if err == nil && local.Equal(ip) {
				result = append(result, ip)
				break
			}
		}
	}
	return result
}

func (s *Server) interfaceForPeer(peer net.IP) int {
	best, index := -1, 0
	for _, iface := range s.ifaces {
		addresses, _ := iface.Addrs()
		for _, address := range addresses {
			_, network, err := net.ParseCIDR(address.String())
			if err != nil || !network.Contains(peer) {
				continue
			}
			bits, _ := network.Mask.Size()
			if bits > best {
				best = bits
				index = iface.Index
			}
		}
	}
	return index
}

func (s *Server) interfaceForAddr(peer *net.UDPAddr) int {
	if peer.Zone != "" {
		if iface, err := net.InterfaceByName(peer.Zone); err == nil {
			return iface.Index
		}
		if index, err := strconv.Atoi(peer.Zone); err == nil {
			return index
		}
	}
	return s.interfaceForPeer(peer.IP)
}
