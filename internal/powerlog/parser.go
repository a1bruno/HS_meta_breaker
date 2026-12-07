// Package powerlog parses Hearthstone's Power.log into game events.
package powerlog

import (
	"strconv"
	"strings"
)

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
	if !strings.Contains(line, "GameState.DebugPrintPower") {
		return nil
	}
	if strings.Contains(line, "CREATE_GAME") {
		return GameCreated{}
	}
	if strings.Contains(line, "Player EntityID=") {
		entityID, ok := intValue(line, "EntityID")
		if !ok {
			return nil
		}
		playerID, ok := intValue(line, "PlayerID")
		if !ok {
			return nil
		}
		ev := PlayerDeclared{EntityID: entityID, PlayerID: playerID}
		return ev
	}
	return nil
}

// PlayerDeclared announces a player of the match (a CREATE_GAME Player line).
// EntityID is how the log refers to the player as an entity (Entity=2);
// PlayerID is how it marks ownership of cards (CONTROLLER, player=).
type PlayerDeclared struct {
	EntityID int
	PlayerID int
}

func (PlayerDeclared) isEvent() {}

// intValue finds the space-separated key=value pair for key in line and
// returns its value as an int. ok is false when the key is missing or its
// value is not a number.
func intValue(line, key string) (int, bool) {
	for _, field := range strings.Fields(line) {
		k, value, _ := strings.Cut(field, "=")
		if k != key {
			continue
		}
		n, err := strconv.Atoi(value)
		return n, err == nil
	}
	return 0, false
}
