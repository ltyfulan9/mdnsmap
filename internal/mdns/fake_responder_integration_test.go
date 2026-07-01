package mdns

import (
	"bytes"
	"encoding/binary"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDiscoverWithFakeUDPResponder(t *testing.T) {
	addr, stop := startFakeMDNSResponder(t)
	defer stop()

	res, err := DiscoverWithOptions(DiscoverOptions{Timeout: 1500 * time.Millisecond, Address: addr})
	if err != nil {
		t.Fatalf("discover failed: %v", err)
	}
	if len(res.Services) != 1 {
		t.Fatalf("expected one discovered service, got %d: %+v", len(res.Services), res.Services)
	}
	svc := res.Services[0]
	if svc.ServiceType != "qdiscover" || svc.Port != 5000 || svc.IPv4 != "192.168.1.100" || svc.IPv6 != "fe80::265e:beff:fe69:a313" {
		t.Fatalf("unexpected service: %+v", svc)
	}
	if svc.Banner.AccessType != "https" || svc.Banner.AccessPort != 86 || svc.Banner.Model != "TS-X64" || svc.Banner.DisplayModel != "TS-464C" || svc.Banner.FirmwareVersion != "5.2.9" || svc.Banner.FirmwareBuild != "20260214" {
		t.Fatalf("qdiscover banner was not deeply parsed: %+v", svc.Banner)
	}
}

func startFakeMDNSResponder(t *testing.T) (string, func()) {
	t.Helper()
	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen fake responder: %v", err)
	}
	var wg sync.WaitGroup
	stopCh := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 4096)
		for {
			_ = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
			n, client, err := conn.ReadFrom(buf)
			select {
			case <-stopCh:
				return
			default:
			}
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					continue
				}
				return
			}
			qname, qtype, ok := parseQuestionForTest(buf[:n])
			if !ok {
				continue
			}
			packet := fakeResponseForQuestion(qname, qtype)
			if len(packet) == 0 {
				continue
			}
			_, _ = conn.WriteTo(packet, client)
		}
	}()
	return conn.LocalAddr().String(), func() {
		close(stopCh)
		_ = conn.Close()
		wg.Wait()
	}
}

func parseQuestionForTest(pkt []byte) (string, uint16, bool) {
	if len(pkt) < 12 {
		return "", 0, false
	}
	name, off, err := readName(pkt, 12)
	if err != nil || off+4 > len(pkt) {
		return "", 0, false
	}
	return strings.TrimSuffix(name, "."), binary.BigEndian.Uint16(pkt[off : off+2]), true
}

func fakeResponseForQuestion(qname string, qtype uint16) []byte {
	b := newDNSResponseHeader(1)
	switch {
	case qname == "_services._dns-sd._udp.local" && qtype == TypePTR:
		writePTR(b, qname, 10, "_qdiscover._tcp.local")
	case qname == "_qdiscover._tcp.local" && qtype == TypePTR:
		writePTR(b, qname, 10, "slw-nas._qdiscover._tcp.local")
	case qname == "slw-nas._qdiscover._tcp.local" && qtype == TypeSRV:
		writeSRV(b, qname, 10, 5000, "slw-nas.local")
	case qname == "slw-nas._qdiscover._tcp.local" && qtype == TypeTXT:
		writeTXT(b, qname, 10, []string{"Name=slw-nas", "Hostname=slw-nas.local", "accessType=https", "accessPort=86", "model=TS-X64", "displayModel=TS-464C", "fwVer=5.2.9", "fwBuildNum=20260214"})
	case qname == "slw-nas.local" && qtype == TypeA:
		writeA(b, qname, 10, net.IPv4(192, 168, 1, 100))
	case qname == "slw-nas.local" && qtype == TypeAAAA:
		writeAAAA(b, qname, 10, net.ParseIP("fe80::265e:beff:fe69:a313"))
	default:
		return nil
	}
	return b.Bytes()
}

func newDNSResponseHeader(answerCount uint16) *bytes.Buffer {
	var b bytes.Buffer
	binary.Write(&b, binary.BigEndian, uint16(0))      // id
	binary.Write(&b, binary.BigEndian, uint16(0x8400)) // response + authoritative
	binary.Write(&b, binary.BigEndian, uint16(0))      // qd
	binary.Write(&b, binary.BigEndian, answerCount)    // an
	binary.Write(&b, binary.BigEndian, uint16(0))      // ns
	binary.Write(&b, binary.BigEndian, uint16(0))      // ar
	return &b
}

func writeNameForTest(b *bytes.Buffer, name string) {
	for _, label := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		b.WriteByte(byte(len(label)))
		b.WriteString(label)
	}
	b.WriteByte(0)
}

func writeRRHeaderForTest(b *bytes.Buffer, name string, typ uint16, ttl uint32, rdata []byte) {
	writeNameForTest(b, name)
	binary.Write(b, binary.BigEndian, typ)
	binary.Write(b, binary.BigEndian, uint16(1))
	binary.Write(b, binary.BigEndian, ttl)
	binary.Write(b, binary.BigEndian, uint16(len(rdata)))
	b.Write(rdata)
}

func writePTR(b *bytes.Buffer, name string, ttl uint32, value string) {
	var r bytes.Buffer
	writeNameForTest(&r, value)
	writeRRHeaderForTest(b, name, TypePTR, ttl, r.Bytes())
}

func writeSRV(b *bytes.Buffer, name string, ttl uint32, port uint16, target string) {
	var r bytes.Buffer
	binary.Write(&r, binary.BigEndian, uint16(0))
	binary.Write(&r, binary.BigEndian, uint16(0))
	binary.Write(&r, binary.BigEndian, port)
	writeNameForTest(&r, target)
	writeRRHeaderForTest(b, name, TypeSRV, ttl, r.Bytes())
}

func writeTXT(b *bytes.Buffer, name string, ttl uint32, values []string) {
	var r bytes.Buffer
	for _, v := range values {
		if len(v) > 255 {
			v = v[:255]
		}
		r.WriteByte(byte(len(v)))
		r.WriteString(v)
	}
	writeRRHeaderForTest(b, name, TypeTXT, ttl, r.Bytes())
}

func writeA(b *bytes.Buffer, name string, ttl uint32, ip net.IP) {
	writeRRHeaderForTest(b, name, TypeA, ttl, ip.To4())
}

func writeAAAA(b *bytes.Buffer, name string, ttl uint32, ip net.IP) {
	writeRRHeaderForTest(b, name, TypeAAAA, ttl, ip.To16())
}
