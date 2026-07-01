package mdns

import "testing"

func FuzzDecodePacketDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0})
	f.Add(buildCompressionLoopPacket())
	f.Fuzz(func(t *testing.T, data []byte) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("DecodePacket panicked: %v", r)
			}
		}()
		_, _ = DecodePacket(data)
	})
}
