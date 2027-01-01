package evtx

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"testing"
	"unicode/utf16"

	"github.com/Velocidex/ordereddict"
	"github.com/alecthomas/assert"
)

type fixedResolver struct {
	NullResolver
	message string
}

func (self fixedResolver) GetMessage(
	provider, channel string, event_id, number_of_expansions int) string {
	return self.message
}

func makeEvent(data interface{}) *ordereddict.Dict {
	return ordereddict.NewDict().
		Set("System", ordereddict.NewDict().
			Set("Provider", ordereddict.NewDict().
				Set("Name", "Microsoft-Windows-Shell-Core")).
			Set("EventID", ordereddict.NewDict().
				Set("Value", 9707))).
		Set("EventData", ordereddict.NewDict().
			Set("Data", data))
}

func namedData(name string, value interface{}) *ordereddict.Dict {
	return ordereddict.NewDict().
		Set("Name", name).
		Set("Value", value)
}

// An EventData with one <Data Name="..."> element is expanded to a
// dict, not a list of one dict.
func TestNormalizeSingleNamedData(t *testing.T) {
	event := makeEvent(namedData("Command", `vgtray.exe"`))
	NormalizeEventData(event)

	value, pres := ordereddict.GetString(event, "EventData.Command")
	assert.True(t, pres)
	assert.Equal(t, `vgtray.exe"`, value)

	_, pres = ordereddict.GetAny(event, "EventData.Data")
	assert.False(t, pres)

	message := ExpandMessage(event, fixedResolver{
		message: "Started execution of command '%1'."})
	assert.Equal(t, `Started execution of command 'vgtray.exe"'.`, message)
}

func TestNormalizeMultipleNamedData(t *testing.T) {
	event := makeEvent([]interface{}{
		namedData("TaskName", `\Test`),
		namedData("UserContext", "admin"),
	})
	NormalizeEventData(event)

	event_data, pres := ordereddict.GetMap(event, "EventData")
	assert.True(t, pres)
	assert.Equal(t, []string{"TaskName", "UserContext"}, event_data.Keys())

	message := ExpandMessage(event, fixedResolver{
		message: "User %2 registered task %1."})
	assert.Equal(t, `User admin registered task \Test.`, message)
}

// Unnamed <Data> elements have nothing to key on and are left alone.
func TestNormalizeUnnamedData(t *testing.T) {
	single := ordereddict.NewDict().Set("Value", "foo")
	event := makeEvent(single)
	NormalizeEventData(event)

	value, pres := ordereddict.GetAny(event, "EventData.Data")
	assert.True(t, pres)
	assert.Equal(t, single, value)

	list := []interface{}{"NTDS", "3392"}
	event = makeEvent(list)
	NormalizeEventData(event)

	value, pres = ordereddict.GetAny(event, "EventData.Data")
	assert.True(t, pres)
	assert.Equal(t, list, value)
}

// A field without a value is expanded to only its name.
func TestNormalizeNamedDataWithoutValue(t *testing.T) {
	template := NewTemplate(0)
	event_data := NewTemplate(0)
	template.SetNested("EventData", event_data)
	for idx, name := range []string{
		"Before", "Null", "Empty", "Zero", "False"} {
		item := NewTemplate(0)
		item.SetLiteral("Name", name)
		item.SetExpansion("", uint32(idx), 0)
		event_data.SetNested("Data", item)
	}

	// There is no value for argument 1.
	event := template.Expand(map[int]interface{}{
		0: "first", 2: "", 3: 0, 4: false,
	}).(*ordereddict.Dict)
	NormalizeEventData(event)

	serialized, err := json.Marshal(event)
	assert.NoError(t, err)
	assert.Equal(t, `{"EventData":{"Before":"first","Null":"",`+
		`"Empty":"","Zero":0,"False":false}}`, string(serialized))

	// The empty field still takes up a position.
	message := ExpandMessage(event, fixedResolver{
		message: "%1|%2|%3|%4|%5"})
	assert.Equal(t, "first|||0|false", message)
}

func TestNormalizeSingleNamedDataWithoutValue(t *testing.T) {
	event := makeEvent(ordereddict.NewDict().Set("Name", "Command"))
	NormalizeEventData(event)

	event_data, pres := ordereddict.GetMap(event, "EventData")
	assert.True(t, pres)
	assert.Equal(t, []string{"Command"}, event_data.Keys())

	message := ExpandMessage(event, fixedResolver{message: "Command '%1'."})
	assert.Equal(t, "Command ''.", message)
}

// An empty field does not replace the value of an earlier element with
// the same name.
func TestNormalizeRepeatedNameWithoutValue(t *testing.T) {
	event := makeEvent([]interface{}{
		namedData("Command", "foo"),
		ordereddict.NewDict().Set("Name", "Command"),
	})
	NormalizeEventData(event)

	value, pres := ordereddict.GetString(event, "EventData.Command")
	assert.True(t, pres)
	assert.Equal(t, "foo", value)
}

// The Binary is not dropped because of a field without a value.
func TestNormalizeNamedDataWithoutValueKeepsBinary(t *testing.T) {
	list := []interface{}{
		namedData("Command", "foo"),
		ordereddict.NewDict().Set("Name", "Empty"),
	}
	event := makeEvent(list)
	event_data, _ := ordereddict.GetMap(event, "EventData")
	event_data.Set("Binary", "bar")
	NormalizeEventData(event)

	event_data, pres := ordereddict.GetMap(event, "EventData")
	assert.True(t, pres)
	assert.Equal(t, []string{"Data", "Binary"}, event_data.Keys())
}

// These lists can not be converted without losing data, so they are
// left alone.
func TestNormalizeUnsupportedData(t *testing.T) {
	for _, item := range []interface{}{
		// No name.
		ordereddict.NewDict().Set("Value", "foo"),

		// Not an element with attributes.
		"foo",
		nil,

		// Nested XML is merged into the element, without a "Value".
		ordereddict.NewDict().Set("Name", "Nested").Set("Child", "foo"),
	} {
		list := []interface{}{namedData("Command", "foo"), item}
		event := makeEvent(list)
		NormalizeEventData(event)

		value, pres := ordereddict.GetAny(event, "EventData.Data")
		assert.True(t, pres)
		assert.Equal(t, list, value)
	}
}

// inlineRecord writes the BinXML of a record without a template.
type inlineRecord struct {
	bytes.Buffer
}

func (self *inlineRecord) write(items ...interface{}) {
	for _, item := range items {
		_ = binary.Write(self, binary.LittleEndian, item)
	}
}

func (self *inlineRecord) text(value string) {
	encoded := utf16.Encode([]rune(value))
	self.write(uint8(0x05), uint8(0x01), uint16(len(encoded)), encoded)
}

// Names are preceded by their own offset.
func (self *inlineRecord) name(value string) {
	encoded := utf16.Encode([]rune(value))
	self.write(uint32(self.Len()+4), uint32(0), uint16(0),
		uint16(len(encoded)), encoded, uint16(0))
}

func (self *inlineRecord) element(tag, name string, body func()) {
	if name == "" {
		self.write(uint8(0x01), uint32(0))
		self.name(tag)
	} else {
		self.write(uint8(0x41), uint32(0))
		self.name(tag)
		self.write(uint32(0), uint8(0x06))
		self.name("Name")
		self.text(name)
	}
	self.write(uint8(0x02))
	body()
	self.write(uint8(0x04))
}

func (self *inlineRecord) data(name, value string) {
	self.element("Data", name, func() {
		if value != "" {
			self.text(value)
		}
	})
}

// parseInlineEventData parses a record without a template and returns
// its event.
func parseInlineEventData(
	t *testing.T, event_data func(record *inlineRecord)) *ordereddict.Dict {
	record := &inlineRecord{}
	record.write([]uint8{0x0f, 0x01, 0x01, 0x00})
	record.element("Event", "", func() {
		record.element("EventData", "", func() {
			event_data(record)
		})
	})
	record.write(uint8(0x00))

	ctx := NewParseContext(&Chunk{})
	ctx.buff = record.Bytes()

	event_record := &EventRecord{}
	event_record.Parse(ctx)

	event, pres := ordereddict.GetMap(
		event_record.Event.(*ordereddict.Dict), "Event")
	assert.True(t, pres)
	return event
}

func TestNormalizeRecordWithoutTemplate(t *testing.T) {
	for _, c := range []struct {
		name     string
		data     func(record *inlineRecord)
		expected string
		message  string
	}{
		{"fields", func(record *inlineRecord) {
			record.data("Product", "Defender")
			record.data("Unused", "")
			record.data("ID", "5")
		}, `{"EventData":{"Product":"Defender","Unused":"","ID":"5"}}`,
			"Defender||5"},

		{"single field", func(record *inlineRecord) {
			record.data("Product", "Defender")
		}, `{"EventData":{"Product":"Defender"}}`, "Defender|%2|%3"},

		{"no names", func(record *inlineRecord) {
			record.data("", "foo")
			record.data("", "bar")
		}, `{"EventData":{"Data":["foo","bar"]}}`, "[foo bar]|%2|%3"},

		{"binary", func(record *inlineRecord) {
			record.data("Product", "Defender")
			record.element("Binary", "", func() { record.text("00") })
		}, `{"EventData":{"Data":{"Name":"Product","Value":"Defender"},` +
			`"Binary":"00"}}`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			event := parseInlineEventData(t, c.data)
			serialized, err := json.Marshal(event)
			assert.NoError(t, err)
			assert.Equal(t, c.expected, string(serialized))
			if c.message != "" {
				assert.Equal(t, c.message, ExpandMessage(event,
					fixedResolver{message: "%1|%2|%3"}))
			}
		})
	}
}

func TestNormalizeKeepsOrder(t *testing.T) {
	event := makeEvent(namedData("Command", "foo")).
		Set("RenderingInfo", "bar")
	NormalizeEventData(event)

	assert.Equal(t, []string{"System", "EventData", "RenderingInfo"},
		event.Keys())
}
