package mdns

import (
	"fmt"
	"net"
	"time"

	"mdnsmap/internal/model"
)

type QueryOptions struct {
	Name      string
	QType     uint16
	Timeout   time.Duration
	Interface string
	// Address is primarily used by tests and controlled lab setups.
	// Production active discovery keeps the standard mDNS multicast address.
	Address string
	// QuietPeriod is the extra wait after the first response. It keeps active
	// discovery responsive while still allowing multiple devices to answer.
	QuietPeriod time.Duration
}

func Query(name string, timeout time.Duration) ([]model.MDNSRecord, error) {
	return QueryWithOptions(QueryOptions{Name: name, QType: TypePTR, Timeout: timeout})
}

func QueryWithOptions(opt QueryOptions) ([]model.MDNSRecord, error) {
	if opt.QType == 0 {
		opt.QType = TypePTR
	}
	if opt.Timeout <= 0 {
		opt.Timeout = 5 * time.Second
	}
	pkt, err := BuildQuery(opt.Name, opt.QType)
	if err != nil {
		return nil, err
	}
	remote := opt.Address
	if remote == "" {
		remote = "224.0.0.251:5353"
	}
	addr, err := net.ResolveUDPAddr("udp4", remote)
	if err != nil {
		return nil, err
	}
	conn, err := openMDNSPacketConn(opt.Interface, addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if _, err := conn.WriteTo(pkt, addr); err != nil {
		return nil, err
	}
	if opt.QuietPeriod <= 0 {
		opt.QuietPeriod = 200 * time.Millisecond
	}
	if opt.QuietPeriod > opt.Timeout {
		opt.QuietPeriod = opt.Timeout
	}
	_ = conn.SetDeadline(time.Now().Add(opt.Timeout))
	buf := make([]byte, 9000)
	var all []model.MDNSRecord
	gotResponse := false
	for {
		n, _, err := conn.ReadFrom(buf)
		if err != nil {
			break
		}
		recs, err := DecodePacket(buf[:n])
		if err == nil {
			all = append(all, recs...)
		}
		if !gotResponse {
			gotResponse = true
			_ = conn.SetDeadline(time.Now().Add(opt.QuietPeriod))
		}
	}
	return all, nil
}

func openMDNSPacketConn(ifaceName string, remote *net.UDPAddr) (net.PacketConn, error) {
	if ifaceName == "" {
		local := ":0"
		if remote != nil && remote.IP.IsLoopback() {
			local = "127.0.0.1:0"
		}
		return net.ListenPacket("udp4", local)
	}
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return nil, fmt.Errorf("interface %q not found: %w", ifaceName, err)
	}
	addr := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
	conn, err := net.ListenMulticastUDP("udp4", iface, addr)
	if err != nil {
		return nil, fmt.Errorf("listen multicast on interface %q: %w", ifaceName, err)
	}
	_ = conn.SetReadBuffer(1 << 20)
	return conn, nil
}
