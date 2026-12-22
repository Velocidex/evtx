package evtx

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestConsumeBytesNegativeAndOverflow(t *testing.T) {
	ctx := NewParseContext(&Chunk{})
	ctx.buff = []byte{1, 2, 3, 4}
	ctx.offset = 2

	if got := ctx.ConsumeBytes(-1); got != nil {
		t.Fatalf("ConsumeBytes(-1) = %v, want nil", got)
	}
	if ctx.offset != 2 {
		t.Fatalf("offset changed to %d after failed negative read", ctx.offset)
	}

	maxInt := int(^uint(0) >> 1)
	if got := ctx.ConsumeBytes(maxInt); got != nil {
		t.Fatalf("ConsumeBytes(maxInt) = %v, want nil", got)
	}
	if ctx.offset != 2 {
		t.Fatalf("offset changed to %d after failed overflow read", ctx.offset)
	}
}

func TestConsumeUint16ArrayRespectsSizeAndBoundary(t *testing.T) {
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint16(buf[0:], 0x1111)
	binary.LittleEndian.PutUint16(buf[2:], 0x2222)
	binary.LittleEndian.PutUint16(buf[4:], 0x3333)
	binary.LittleEndian.PutUint16(buf[6:], 0x4444)

	// Strictly bounded to 4 bytes (must not read 0x3333 or 0x4444)
	ctx := NewParseContext(&Chunk{})
	ctx.buff = buf
	got := ctx.ConsumeUnit16Array(4)
	want := []uint16{0x1111, 0x2222}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ConsumeUnit16Array(4) = %#x, want %#x", got, want)
	}
	if ctx.offset != 4 {
		t.Fatalf("offset = %d, want 4", ctx.offset)
	}

	// Exact end of buffer (must include the final element 0x4444)
	ctx2 := NewParseContext(&Chunk{})
	ctx2.buff = buf
	got2 := ctx2.ConsumeUnit16Array(8)
	want2 := []uint16{0x1111, 0x2222, 0x3333, 0x4444}
	if !reflect.DeepEqual(got2, want2) {
		t.Fatalf("ConsumeUnit16Array(8) = %#x, want %#x", got2, want2)
	}
}

func TestConsumeUint64ArrayRespectsSizeAndBoundary(t *testing.T) {
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint64(buf[0:], 0x0102030405060708)
	binary.LittleEndian.PutUint64(buf[8:], 0x1112131415161718)

	ctx := NewParseContext(&Chunk{})
	ctx.buff = buf
	got := ctx.ConsumeUnit64Array(8)
	want := []uint64{0x0102030405060708}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ConsumeUnit64Array(8) = %#x, want %#x", got, want)
	}

	ctx2 := NewParseContext(&Chunk{})
	ctx2.buff = buf
	got2 := ctx2.ConsumeUnit64Array(16)
	want2 := []uint64{0x0102030405060708, 0x1112131415161718}
	if !reflect.DeepEqual(got2, want2) {
		t.Fatalf("ConsumeUnit64Array(16) = %#x, want %#x", got2, want2)
	}
}

func TestConsumeInt64hexArrayRespectsSizeAndBoundary(t *testing.T) {
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint64(buf[0:], 0xdeadbeef)
	binary.LittleEndian.PutUint64(buf[8:], 0xcafebabe)

	ctx := NewParseContext(&Chunk{})
	ctx.buff = buf
	got := ctx.ConsumeInt64hexArray(8)
	want := []HexInt{0xdeadbeef}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ConsumeInt64hexArray(8) = %v, want %v", got, want)
	}

	ctx2 := NewParseContext(&Chunk{})
	ctx2.buff = buf
	got2 := ctx2.ConsumeInt64hexArray(16)
	want2 := []HexInt{0xdeadbeef, 0xcafebabe}
	if !reflect.DeepEqual(got2, want2) {
		t.Fatalf("ConsumeInt64hexArray(16) = %v, want %v", got2, want2)
	}
}
