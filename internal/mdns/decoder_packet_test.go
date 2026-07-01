package mdns

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
)

func TestDecodePacketGoldenMDNSRecords(t *testing.T) {
	pkt := buildGoldenPacket(t)
	recs, err := DecodePacket(pkt)
	if err != nil {
		t.Fatalf("DecodePacket returned error: %v", err)
	}
	wantTypes := map[string]bool{"PTR": false, "SRV": false, "TXT": false, "A": false, "AAAA": false}
	for _, r := range recs {
		wantTypes[r.Type] = true
		if r.Type == "SRV" {
			if r.Port != 5000 || r.Target != "slw-nas.local" || r.TTL != 10 {
				t.Fatalf("bad SRV record: %+v", r)
			}
		}
		if r.Type == "TXT" {
			if r.TXT["accessType"] != "https" || r.TXT["accessPort"] != "86" || r.TXT["model"] != "TS-X64" {
				t.Fatalf("bad TXT record: %+v", r.TXT)
			}
		}
	}
	for typ, ok := range wantTypes {
		if !ok {
			t.Fatalf("missing %s in decoded records: %+v", typ, recs)
		}
	}
}

func TestDecodePacketMalformedDoesNotPanic(t *testing.T) {
	cases := [][]byte{
		{},
		{0, 1, 2},
		buildCompressionLoopPacket(),
	}
	for _, tc := range cases {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("DecodePacket panicked on malformed input: %v", r)
				}
			}()
			_, _ = DecodePacket(tc)
		}()
	}
}

func buildGoldenPacket(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	writeU16 := func(v uint16) { _ = binary.Write(&b, binary.BigEndian, v) }
	writeU32 := func(v uint32) { _ = binary.Write(&b, binary.BigEndian, v) }
	writeHeader := func(answerCount uint16) {
		writeU16(0)
		writeU16(0x8400)
		writeU16(0)
		writeU16(answerCount)
		writeU16(0)
		writeU16(0)
	}
	writeName := func(name string) int {
		off := b.Len()
		for _, label := range bytes.Split([]byte(name), []byte(".")) {
			if len(label) == 0 {
				continue
			}
			b.WriteByte(byte(len(label)))
			b.Write(label)
		}
		b.WriteByte(0)
		return off
	}
	writePtr := func(name, value string, ttl uint32) {
		writeName(name)
		writeU16(TypePTR)
		writeU16(1)
		writeU32(ttl)
		var r bytes.Buffer
		for _, label := range bytes.Split([]byte(value), []byte(".")) {
			if len(label) == 0 {
				continue
			}
			r.WriteByte(byte(len(label)))
			r.Write(label)
		}
		r.WriteByte(0)
		writeU16(uint16(r.Len()))
		b.Write(r.Bytes())
	}
	writeSrv := func(name string, namePtr int, target string, ttl uint32, port uint16) {
		writePtrName(&b, name, namePtr)
		writeU16(TypeSRV)
		writeU16(1)
		writeU32(ttl)
		var r bytes.Buffer
		_ = binary.Write(&r, binary.BigEndian, uint16(0))
		_ = binary.Write(&r, binary.BigEndian, uint16(0))
		_ = binary.Write(&r, binary.BigEndian, port)
		for _, label := range bytes.Split([]byte(target), []byte(".")) {
			if len(label) == 0 {
				continue
			}
			r.WriteByte(byte(len(label)))
			r.Write(label)
		}
		r.WriteByte(0)
		writeU16(uint16(r.Len()))
		b.Write(r.Bytes())
	}
	writeTXT := func(namePtr int, ttl uint32, vals ...string) {
		b.WriteByte(0xC0)
		b.WriteByte(byte(namePtr))
		writeU16(TypeTXT)
		writeU16(1)
		writeU32(ttl)
		var r bytes.Buffer
		for _, v := range vals {
			r.WriteByte(byte(len(v)))
			r.WriteString(v)
		}
		writeU16(uint16(r.Len()))
		b.Write(r.Bytes())
	}
	writeA := func(name string, ttl uint32, ip string) {
		writeName(name)
		writeU16(TypeA)
		writeU16(1)
		writeU32(ttl)
		writeU16(4)
		b.Write(net.ParseIP(ip).To4())
	}
	writeAAAA := func(name string, ttl uint32, ip string) {
		writeName(name)
		writeU16(TypeAAAA)
		writeU16(1)
		writeU32(ttl)
		writeU16(16)
		b.Write(net.ParseIP(ip).To16())
	}

	writeHeader(5)
	writePtr("_qdiscover._tcp.local", "slw-nas._qdiscover._tcp.local", 10)
	instOff := b.Len()
	writeSrv("slw-nas._qdiscover._tcp.local", 0, "slw-nas.local", 10, 5000)
	writeTXT(instOff, 10, "accessType=https", "accessPort=86", "model=TS-X64")
	writeA("slw-nas.local", 10, "192.168.1.20")
	writeAAAA("slw-nas.local", 10, "fe80::265e:beff:fe69:a313")
	return b.Bytes()
}

func writePtrName(b *bytes.Buffer, name string, ptr int) {
	if ptr > 0 && ptr < 0x4000 {
		b.WriteByte(0xC0 | byte(ptr>>8))
		b.WriteByte(byte(ptr))
		return
	}
	for _, label := range bytes.Split([]byte(name), []byte(".")) {
		if len(label) == 0 {
			continue
		}
		b.WriteByte(byte(len(label)))
		b.Write(label)
	}
	b.WriteByte(0)
}

func buildCompressionLoopPacket() []byte {
	pkt := make([]byte, 14)
	binary.BigEndian.PutUint16(pkt[6:8], 1)
	pkt[12] = 0xC0
	pkt[13] = 12
	return pkt
}
