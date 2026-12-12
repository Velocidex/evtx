package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Velocidex/ordereddict"
)

func TestWriteEventJSONLines(t *testing.T) {
	for _, prettyNewline := range []bool{false, true} {
		var output bytes.Buffer
		messages := []string{"first line\nnext line", "another event"}
		for _, message := range messages {
			event := ordereddict.NewDict().Set("message", message)
			if err := writeEvent(&output, event, "jsonl", prettyNewline); err != nil {
				t.Fatal(err)
			}
		}
		lines := strings.Split(output.String(), "\n")
		if len(lines) != 3 || lines[2] != "" {
			t.Fatalf("expected two newline-terminated records, got %q", output.String())
		}
		for i, message := range messages {
			var decoded map[string]string
			if err := json.Unmarshal([]byte(lines[i]), &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded["message"] != message {
				t.Errorf("record %d: got %q, want %q", i, decoded["message"], message)
			}
		}
	}
}

func TestWriteEventIndentedJSON(t *testing.T) {
	event := ordereddict.NewDict().Set("message", "hello")
	original, err := json.MarshalIndent(event, " ", " ")
	if err != nil {
		t.Fatal(err)
	}
	for _, newline := range []bool{false, true} {
		var output bytes.Buffer
		if err := writeEvent(&output, event, "json", newline); err != nil {
			t.Fatal(err)
		}
		want := string(original)
		if newline {
			want += "\n"
		}
		if output.String() != want {
			t.Errorf("got %q, want %q", output.String(), want)
		}
	}
}

func TestWriteEventReturnsOutputError(t *testing.T) {
	want := errors.New("write failed")
	reader, writer := io.Pipe()
	reader.CloseWithError(want)
	defer writer.Close()
	for _, format := range []string{"json", "jsonl"} {
		if err := writeEvent(writer, ordereddict.NewDict(), format, false); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", format, err, want)
		}
	}
}
