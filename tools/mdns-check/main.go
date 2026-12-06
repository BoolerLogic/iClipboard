// mdns-check sends real hostname and DNS-SD questions without depending on OS DNS caches.
package main

import (
	"flag"
	"fmt"
	"github.com/miekg/dns"
	"golang.org/x/net/ipv4"
	"net"
	"os"
	"time"
)

func main() {
	name := flag.String("name", "iclipboard.local", "mDNS hostname")
	local := flag.String("interface", "", "IPv4 address of the outgoing interface")
	server := flag.String("server", "224.0.0.251", "mDNS destination address")
	timeout := flag.Duration("timeout", 3*time.Second, "Response timeout")
	flag.Parse()
	for _, q := range []struct {
		name string
		kind uint16
	}{{dns.Fqdn(*name), dns.TypeA}, {"_iclipboard._tcp.local.", dns.TypePTR}} {
		if err := query(q.name, q.kind, *local, *server, *timeout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func query(name string, kind uint16, local, server string, timeout time.Duration) error {
	localIP := net.IPv4zero
	if local != "" {
		localIP = net.ParseIP(local)
		if localIP == nil {
			return fmt.Errorf("invalid interface IP")
		}
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: localIP})
	if err != nil {
		return err
	}
	defer conn.Close()
	packet := ipv4.NewPacketConn(conn)
	_ = packet.SetMulticastTTL(255)
	if local != "" {
		ifaces, _ := net.Interfaces()
		for _, iface := range ifaces {
			addresses, _ := iface.Addrs()
			for _, address := range addresses {
				ip, _, _ := net.ParseCIDR(address.String())
				if ip.Equal(localIP) {
					if err := packet.SetMulticastInterface(&iface); err != nil {
						return err
					}
				}
			}
		}
	}
	request := new(dns.Msg)
	request.SetQuestion(name, kind)
	request.RecursionDesired = false
	request.Question[0].Qclass = dns.ClassINET | 0x8000
	wire, err := request.Pack()
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err = packet.WriteTo(wire, nil, &net.UDPAddr{IP: net.ParseIP(server), Port: 5353}); err != nil {
		return err
	}
	buffer := make([]byte, 65536)
	for {
		n, _, from, err := packet.ReadFrom(buffer)
		if err != nil {
			return fmt.Errorf("no %s response for %s: %w", dns.TypeToString[kind], name, err)
		}
		var response dns.Msg
		if response.Unpack(buffer[:n]) != nil || !response.Response {
			continue
		}
		matched := false
		for _, rr := range response.Answer {
			if dns.Fqdn(rr.Header().Name) == name && rr.Header().Rrtype == kind {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		fmt.Printf("OK %s %s from %s\n", dns.TypeToString[kind], name, from)
		for _, rr := range append(response.Answer, response.Extra...) {
			fmt.Println(rr.String())
		}
		return nil
	}
}
