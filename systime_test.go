package evtx

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestConsumeSysTimeMilliseconds(t *testing.T) {
	// Windows SYSTEMTIME: 2026-12-28 10:20:30.456 UTC
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint16(buf[0:2], 2026)  // year
	binary.LittleEndian.PutUint16(buf[2:4], 12)    // month
	binary.LittleEndian.PutUint16(buf[4:6], 1)     // day of week
	binary.LittleEndian.PutUint16(buf[6:8], 28)    // day
	binary.LittleEndian.PutUint16(buf[8:10], 10)   // hour
	binary.LittleEndian.PutUint16(buf[10:12], 20)  // minute
	binary.LittleEndian.PutUint16(buf[12:14], 30)  // second
	binary.LittleEndian.PutUint16(buf[14:16], 456) // milliseconds

	ctx := &ParseContext{buff: buf}
	got := ctx.ConsumeSysTime(16)
	if !strings.HasPrefix(got, "2026-12-28 10:20:30.456 ") {
		t.Fatalf("expected 456ms fraction, got %q", got)
	}
}
