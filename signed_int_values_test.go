package evtx

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"testing"
)

// parseArgToJSON runs ParseTemplateInstance on an instance of a known template
// with two arguments: the one under test, and a uint8 that shows whether the
// parser is still aligned after reading the first. It returns the JSON output.
func parseArgToJSON(t *testing.T, argType uint16, argLen uint16, data []byte) string {
	t.Helper()

	var buf bytes.Buffer
	buf.WriteByte(0x01)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(1)) // short_id
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0)) // template_definition_data
	_ = binary.Write(&buf, binary.LittleEndian, uint32(2)) // numArguments
	_ = binary.Write(&buf, binary.LittleEndian, argLen)
	_ = binary.Write(&buf, binary.LittleEndian, argType)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))    // argLen
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0x04)) // argType = uint8
	buf.Write(data)

	template := NewTemplate(1)
	template.SetExpansion("Arg", 0, uint32(argType))
	template.SetExpansion("Next", 1, 0x04)

	ctx := NewParseContext(&Chunk{})
	ctx.knownIDs[1] = template
	ctx.buff = buf.Bytes()
	if !ParseTemplateInstance(ctx) {
		t.Fatal("expected ParseTemplateInstance to return true")
	}

	out, err := json.Marshal(ctx.CurrentTemplate().Expand(nil))
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestParseTemplateInstanceSignedIntegers(t *testing.T) {
	cases := []struct {
		name    string
		argType uint16
		argLen  uint16
		data    []byte
		want    string
	}{
		{"int8 zero", 0x03, 1, []byte{0x00, 7}, `{"Arg":0,"Next":7}`},
		{"int8 positive", 0x03, 1, []byte{0x05, 7}, `{"Arg":5,"Next":7}`},
		{"int8 negative", 0x03, 1, []byte{0xff, 7}, `{"Arg":-1,"Next":7}`},
		{"int8 max", 0x03, 1, []byte{0x7f, 7}, `{"Arg":127,"Next":7}`},
		{"int8 min", 0x03, 1, []byte{0x80, 7}, `{"Arg":-128,"Next":7}`},
		{"int8 truncated", 0x03, 1, nil, `{"Arg":0,"Next":0}`},

		{"int16 zero", 0x05, 2, []byte{0x00, 0x00, 7}, `{"Arg":0,"Next":7}`},
		{"int16 little endian", 0x05, 2, []byte{0x34, 0x12, 7}, `{"Arg":4660,"Next":7}`},
		{"int16 negative", 0x05, 2, []byte{0xfe, 0xff, 7}, `{"Arg":-2,"Next":7}`},
		{"int16 max", 0x05, 2, []byte{0xff, 0x7f, 7}, `{"Arg":32767,"Next":7}`},
		{"int16 min", 0x05, 2, []byte{0x00, 0x80, 7}, `{"Arg":-32768,"Next":7}`},
		{"int16 truncated", 0x05, 2, nil, `{"Arg":0,"Next":0}`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := parseArgToJSON(t, c.argType, c.argLen, c.data)
			if got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}
