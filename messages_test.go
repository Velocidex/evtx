package evtx

import (
	"testing"

	"github.com/Velocidex/ordereddict"
	"github.com/stretchr/testify/assert"
)

func TestExpandMessageSeparatesNumericAndControlSpecifiers(t *testing.T) {
	event := ordereddict.NewDict().
		Set("EventData", ordereddict.NewDict().
			Set("User", "alice").
			Set("Action", "login"))

	msg := ExpandMessage(event, fixedResolver{
		message: "User %1not found%n1%t%2result",
	})
	assert.Equal(t, "User alicenot found\n1\tloginresult", msg)
}
