package evtx

import (
	"math"
	"testing"
)

func TestParseContextRejectsNegativeAndOverflowOffsets(t *testing.T) {
	buf := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	for _, off := range []int{-1, math.MaxInt - 1} {
		ctx := &ParseContext{buff: buf, offset: off}
		if got := ctx.ConsumeUint8(); got != 0 {
			t.Fatalf("offset=%d ConsumeUint8=%d, want 0", off, got)
		}
		if got := ctx.ConsumeUint16(); got != 0 {
			t.Fatalf("offset=%d ConsumeUint16=%d, want 0", off, got)
		}
		if got := ctx.ConsumeUint32(); got != 0 {
			t.Fatalf("offset=%d ConsumeUint32=%d, want 0", off, got)
		}
		if got := ctx.ConsumeUint64(); got != 0 {
			t.Fatalf("offset=%d ConsumeUint64=%d, want 0", off, got)
		}
		if got := ctx.ConsumeInt32(); got != 0 {
			t.Fatalf("offset=%d ConsumeInt32=%d, want 0", off, got)
		}
		if got := ctx.ConsumeInt64(); got != 0 {
			t.Fatalf("offset=%d ConsumeInt64=%d, want 0", off, got)
		}
		if got := ctx.ConsumeReal32(); got != 0 {
			t.Fatalf("offset=%d ConsumeReal32=%f, want 0", off, got)
		}
		if got := ctx.ConsumeReal64(); got != 0 {
			t.Fatalf("offset=%d ConsumeReal64=%f, want 0", off, got)
		}
		if got := ctx.ConsumeSysTime(16); got != "SysTimeParsingError" {
			t.Fatalf("offset=%d ConsumeSysTime=%q, want SysTimeParsingError", off, got)
		}
	}

	// SkipBytes must clamp to len(buff) rather than overflowing offset or going negative.
	ctx := &ParseContext{buff: buf, offset: 4}
	ctx.SkipBytes(math.MaxInt)
	if ctx.offset != len(buf) {
		t.Fatalf("SkipBytes(MaxInt) offset=%d, want %d", ctx.offset, len(buf))
	}
	ctx.offset = 4
	ctx.SkipBytes(-5)
	if ctx.offset != 4 {
		t.Fatalf("SkipBytes(-5) mutated offset to %d, want 4", ctx.offset)
	}
}
