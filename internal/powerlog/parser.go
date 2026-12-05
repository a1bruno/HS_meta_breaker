// Package powerlog parses Hearthstone's Power.log into game events.
package powerlog

import "strings"

// Event is a fact the parser recognized in a Power.log line.
type Event interface {
	isEvent()
}

// GameCreated marks the start of a new match (a GameState CREATE_GAME line).
// A single Power.log holds every match of a session, so consumers reset their
// match state when they receive it.
type GameCreated struct{}

func (GameCreated) isEvent() {}

// Parser turns Power.log lines into events. It keeps the context it needs
// between lines, so use one Parser for the whole log.
type Parser struct {
}

// ParseLine reads one Power.log line and returns the event it describes,
// or nil when the line describes no event. Only GameState lines are used:
// PowerTaskList lines repeat the same facts.
func (p *Parser) ParseLine(line string) Event {
	if strings.Contains(line, "GameState.DebugPrintPower") && strings.Contains(line, "CREATE_GAME") {
		return GameCreated{}
	}
	return nil
}
