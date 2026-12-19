package evtx

import (
	"testing"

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
