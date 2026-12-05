package powerlog

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseCreateGame(t *testing.T) {
	parser := Parser{}
	ev := parser.ParseLine("D 14:10:49.5889747 GameState.DebugPrintPower() - CREATE_GAME")
	assert.IsType(t, GameCreated{}, ev)
}

func TestParseCreateGameFromPowerTaskListIsIgnored(t *testing.T) {
	parser := Parser{}
	ev := parser.ParseLine("D 14:10:49.5889747 PowerTaskList.DebugPrintPower() -     CREATE_GAME")
	assert.Nil(t, ev)
}
