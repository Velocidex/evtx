package evtx

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func buildMinimalChunkWithRecordSize(size uint32, lastRecNum uint64) []byte {
	buf := make([]byte, EVTX_CHUNK_SIZE)
	copy(buf[0:8], "ElfChnk\x00")
	binary.LittleEndian.PutUint64(buf[8:16], 1)          // FirstEventRecNumber
	binary.LittleEndian.PutUint64(buf[16:24], lastRecNum) // LastEventRecNumber
	binary.LittleEndian.PutUint32(buf[40:44], EVTX_CHUNK_HEADER_SIZE)

	off := EVTX_CHUNK_HEADER_SIZE
	copy(buf[off:off+4], EVTX_EVENT_RECORD_MAGIC)
	binary.LittleEndian.PutUint32(buf[off+4:off+8], size)
	binary.LittleEndian.PutUint64(buf[off+8:off+16], 1) // RecordID
	return buf
}

func TestNewEventRecordRejectsSmallSize(t *testing.T) {
	chunk := &Chunk{}
	for _, sz := range []uint32{0, 4, EVTX_EVENT_RECORD_SIZE - 1} {
		raw := buildMinimalChunkWithRecordSize(sz, 1)
		ctx := NewParseContext(chunk)
		ctx.buff = raw
		ctx.offset = EVTX_CHUNK_HEADER_SIZE
		if _, err := NewEventRecord(ctx, chunk); err == nil {
			t.Fatalf("size=%d: expected error, got nil", sz)
		}
	}
}

func TestChunkParseStopsOnZeroRecordSize(t *testing.T) {
	raw := buildMinimalChunkWithRecordSize(0, math.MaxUint64)
	chunk, err := NewChunk(bytes.NewReader(raw), 0)
	if err != nil {
		t.Fatal(err)
	}
	// With start_record_id=2 (> RecordID=1), Size=0 previously spun at offset 512 forever.
	recs, err := chunk.Parse(2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(recs) != 0 {
		t.Fatalf("expected 0 records, got %d", len(recs))
	}
}
