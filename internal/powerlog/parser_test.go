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

func TestParsePlayer(t *testing.T) {
	parser := Parser{}
	ev := parser.ParseLine("D 14:10:49.5889747 GameState.DebugPrintPower() -     Player EntityID=2 PlayerID=1 GameAccountId=[hi=0 lo=1]")
	assert.Equal(t, PlayerDeclared{EntityID: 2, PlayerID: 1}, ev)
}

func TestParseSecondPlayer(t *testing.T) {
	parser := Parser{}
	ev := parser.ParseLine("D 14:10:49.5889747 GameState.DebugPrintPower() -     Player EntityID=3 PlayerID=2 GameAccountId=[hi=0 lo=2]")
	assert.Equal(t, PlayerDeclared{EntityID: 3, PlayerID: 2}, ev)
}

func TestParsePlayerWithoutPlayerIDIsIgnored(t *testing.T) {
	parser := Parser{}
	ev := parser.ParseLine("D 14:10:49.5889747 GameState.DebugPrintPower() -     Player EntityID=2 GameAccountId=[hi=0 lo=1]")
	assert.Nil(t, ev)
}

func TestIntValueIgnoresTrailingComma(t *testing.T) {
	n, ok := intValue("D 14:10:49.5889747 GameState.DebugPrintGame() - PlayerID=1, PlayerName=LocalPlayer#0001", "PlayerID")
	assert.Equal(t, 1, n)
	assert.True(t, ok)
}

func TestParsePlayerName(t *testing.T) {
	parser := Parser{}
	ev := parser.ParseLine("D 14:10:49.5889747 GameState.DebugPrintGame() - PlayerID=1, PlayerName=LocalPlayer#0001")
	assert.Equal(t, PlayerNamed{PlayerID: 1, Name: "LocalPlayer#0001"}, ev)
}

func TestParsePlayerNameWithSpaces(t *testing.T) {
	parser := Parser{}
	ev := parser.ParseLine("D 14:10:49.5889747 GameState.DebugPrintGame() - PlayerID=2, PlayerName=UNKNOWN HUMAN PLAYER")
	assert.Equal(t, PlayerNamed{PlayerID: 2, Name: "UNKNOWN HUMAN PLAYER"}, ev)
}

func TestIntValueIgnoresClosingBracket(t *testing.T) {
	line := "D 14:11:42.2054741 GameState.DebugPrintPower() - BLOCK_START BlockType=PLAY Entity=[entityName=UNKNOWN ENTITY [cardType=INVALID] id=54 zone=HAND zonePos=5 cardId= player=2] EffectCardId=System.Collections.Generic.List`1[System.String] EffectIndex=0 Target=0 SubOption=-1 "
	n, ok := intValue(line, "player")
	assert.Equal(t, 2, n)
	assert.True(t, ok)
}

func TestParseOpponentCardPlayed(t *testing.T) {
	parser := Parser{}
	start := parser.ParseLine("D 14:11:42.2054741 GameState.DebugPrintPower() - BLOCK_START BlockType=PLAY Entity=[entityName=UNKNOWN ENTITY [cardType=INVALID] id=54 zone=HAND zonePos=5 cardId= player=2] EffectCardId=System.Collections.Generic.List`1[System.String] EffectIndex=0 Target=0 SubOption=-1 ")
	assert.Nil(t, start)
	ev := parser.ParseLine("D 14:11:42.2054741 GameState.DebugPrintPower() -     SHOW_ENTITY - Updating Entity=[entityName=UNKNOWN ENTITY [cardType=INVALID] id=54 zone=HAND zonePos=5 cardId= player=2] CardID=MEND_506")
	assert.Equal(t, CardPlayed{EntityID: 54, PlayerID: 2, CardID: "MEND_506"}, ev)
}
