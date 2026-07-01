package mdns

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"

	"mdnsmap/internal/model"
	"mdnsmap/internal/parser"
)

func DecodePacket(pkt []byte) ([]model.MDNSRecord, error) {
	if len(pkt) < 12 {
		return nil, fmt.Errorf("dns packet too short")
	}
	qd := int(binary.BigEndian.Uint16(pkt[4:6]))
	an := int(binary.BigEndian.Uint16(pkt[6:8]))
	ns := int(binary.BigEndian.Uint16(pkt[8:10]))
	ar := int(binary.BigEndian.Uint16(pkt[10:12]))
	off := 12
	for i := 0; i < qd; i++ {
		_, n, err := readName(pkt, off)
		if err != nil {
			return nil, err
		}
		off = n + 4
		if off > len(pkt) {
			return nil, fmt.Errorf("question overflows packet")
		}
	}
	count := an + ns + ar
	records := make([]model.MDNSRecord, 0, count)
	for i := 0; i < count && off < len(pkt); i++ {
		name, n, err := readName(pkt, off)
		if err != nil {
			return records, err
		}
		off = n
		if off+10 > len(pkt) {
			return records, fmt.Errorf("record header overflows packet")
		}
		typ := int(binary.BigEndian.Uint16(pkt[off : off+2]))
		// class := binary.BigEndian.Uint16(pkt[off+2 : off+4])
		ttl := int(binary.BigEndian.Uint32(pkt[off+4 : off+8]))
		rdlen := int(binary.BigEndian.Uint16(pkt[off+8 : off+10]))
		off += 10
		if off+rdlen > len(pkt) {
			return records, fmt.Errorf("rdata overflows packet")
		}
		rdata := pkt[off : off+rdlen]
		r := model.MDNSRecord{Name: strings.TrimSuffix(name, "."), TTL: ttl, Raw: name}
		switch typ {
		case TypePTR:
			v, _, err := readName(pkt, off)
			if err != nil {
				return records, err
			}
			r.Type = "PTR"
			r.Value = strings.TrimSuffix(v, ".")
		case TypeSRV:
			if len(rdata) >= 6 {
				r.Type = "SRV"
				r.Port = int(binary.BigEndian.Uint16(rdata[4:6]))
				target, _, err := readName(pkt, off+6)
				if err == nil {
					r.Target = strings.TrimSuffix(target, ".")
				}
			}
		case TypeTXT:
			r.Type = "TXT"
			txt := decodeTXTRData(rdata)
			r.TXT = txt
			r.Value = joinTXT(txt)
		case TypeA:
			if len(rdata) == 4 {
				r.Type = "A"
				r.IP = net.IP(rdata).String()
				r.Value = r.IP
			}
		case TypeAAAA:
			if len(rdata) == 16 {
				r.Type = "AAAA"
				r.IP = net.IP(rdata).String()
				r.Value = r.IP
			}
		}
		if r.Type != "" {
			records = append(records, r)
		}
		off += rdlen
	}
	return records, nil
}

func readName(pkt []byte, off int) (string, int, error) {
	if off < 0 || off >= len(pkt) {
		return "", off, fmt.Errorf("dns name offset out of range")
	}
	labels := []string{}
	start := off
	jumped := false
	seen := map[int]bool{}
	consumedLabels := 0
	for {
		if off >= len(pkt) {
			return "", off, fmt.Errorf("dns name overflow")
		}
		if consumedLabels > 128 {
			return "", off, fmt.Errorf("dns name too deep")
		}
		consumedLabels++
		l := int(pkt[off])
		switch {
		case l&0xC0 == 0xC0:
			if off+1 >= len(pkt) {
				return "", off, fmt.Errorf("bad compression pointer")
			}
			ptr := int(binary.BigEndian.Uint16(pkt[off:off+2]) & 0x3FFF)
			if ptr >= len(pkt) {
				return "", off, fmt.Errorf("compression pointer out of range")
			}
			if seen[ptr] {
				return "", off, fmt.Errorf("compression loop")
			}
			seen[ptr] = true
			if !jumped {
				start = off + 2
				jumped = true
			}
			off = ptr
			continue
		case l&0xC0 != 0:
			return "", off, fmt.Errorf("unsupported dns label type")
		case l == 0:
			off++
			if jumped {
				return strings.Join(labels, ".") + ".", start, nil
			}
			return strings.Join(labels, ".") + ".", off, nil
		case l > 63:
			return "", off, fmt.Errorf("dns label too long")
		}
		off++
		if off+l > len(pkt) {
			return "", off, fmt.Errorf("label overflow")
		}
		labels = append(labels, string(pkt[off:off+l]))
		off += l
	}
}

func decodeTXTRData(data []byte) map[string]string {
	parts := []string{}
	for off := 0; off < len(data); {
		l := int(data[off])
		off++
		if off+l > len(data) {
			break
		}
		parts = append(parts, string(data[off:off+l]))
		off += l
	}
	return parser.ParseTXT(strings.Join(parts, ","))
}

func joinTXT(m map[string]string) string {
	parts := []string{}
	for k, v := range m {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, ",")
}
