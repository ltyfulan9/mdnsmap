package mdns

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

func BuildQuery(name string, qtype uint16) ([]byte, error) {
	var b bytes.Buffer
	// Header: id=0, flags=0, qdcount=1
	binary.Write(&b, binary.BigEndian, uint16(0))
	binary.Write(&b, binary.BigEndian, uint16(0))
	binary.Write(&b, binary.BigEndian, uint16(1))
	binary.Write(&b, binary.BigEndian, uint16(0))
	binary.Write(&b, binary.BigEndian, uint16(0))
	binary.Write(&b, binary.BigEndian, uint16(0))
	for _, label := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		if len(label) > 63 {
			return nil, fmt.Errorf("dns label too long")
		}
		b.WriteByte(byte(len(label)))
		b.WriteString(label)
	}
	b.WriteByte(0)
	binary.Write(&b, binary.BigEndian, qtype)
	binary.Write(&b, binary.BigEndian, uint16(1)) // IN
	return b.Bytes(), nil
}
