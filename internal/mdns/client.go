package mdns

import (
	"net"
	"time"

	"mdnsmap/internal/model"
)

func Query(name string, timeout time.Duration) ([]model.MDNSRecord, error) {
	pkt, err := BuildQuery(name, TypePTR)
	if err != nil {
		return nil, err
	}
	addr, err := net.ResolveUDPAddr("udp4", "224.0.0.251:5353")
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if _, err := conn.WriteTo(pkt, addr); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(timeout)
	_ = conn.SetDeadline(deadline)
	buf := make([]byte, 9000)
	var all []model.MDNSRecord
	for {
		n, _, err := conn.ReadFrom(buf)
		if err != nil {
			break
		}
		recs, err := DecodePacket(buf[:n])
		if err == nil {
			all = append(all, recs...)
		}
	}
	return all, nil
}
