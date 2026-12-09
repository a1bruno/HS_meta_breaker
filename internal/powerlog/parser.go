// Package powerlog interpreta o Power.log do Hearthstone e o transforma em eventos da partida.
package powerlog

import (
	"strconv"
	"strings"
)

// Event é um fato que o parser reconheceu numa linha do Power.log.
type Event interface {
	isEvent()
}

// GameCreated marca o início de uma nova partida (linha CREATE_GAME do GameState).
// Um mesmo Power.log guarda todas as partidas da sessão, então quem recebe este
// evento deve zerar o estado da partida.
type GameCreated struct{}

func (GameCreated) isEvent() {}

// Parser transforma linhas do Power.log em eventos. Ele guarda o contexto de
// que precisa entre uma linha e outra, então use um único Parser para o log inteiro.
type Parser struct {
	playing  bool
	entityID int
	playerID int
}

// ParseLine lê uma linha do Power.log e devolve o evento que ela descreve,
// ou nil quando a linha não descreve nenhum evento. Só as linhas do GameState
// são usadas: as do PowerTaskList repetem os mesmos fatos.
func (p *Parser) ParseLine(line string) Event {
	if !strings.Contains(line, "GameState.DebugPrintPower()") && !strings.Contains(line, "GameState.DebugPrintGame()") {
		return nil
	}
	if strings.Contains(line, "BLOCK_START BlockType=PLAY") {
		entityID, ok := intValue(line, "id")
		if !ok {
			return nil
		}
		playerID, ok := intValue(line, "player")
		if !ok {
			return nil
		}
		p.playing = true
		p.entityID = entityID
		p.playerID = playerID
		return nil
	}
	if p.playing && strings.Contains(line, "SHOW_ENTITY - Updating") {
		entityID, ok := intValue(line, "id")
		if !ok || entityID != p.entityID {
			return nil
		}
		_, cardID, found := strings.Cut(line, "CardID=")
		if !found {
			return nil
		}
		p.playing = false
		return CardPlayed{EntityID: entityID, PlayerID: p.playerID, CardID: cardID}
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
	if strings.Contains(line, "PlayerName=") {
		playerID, ok := intValue(line, "PlayerID")
		if !ok {
			return nil
		}
		_, name, found := strings.Cut(line, "PlayerName=")
		if !found {
			return nil
		}
		return PlayerNamed{PlayerID: playerID, Name: name}
	}
	return nil
}

// PlayerDeclared anuncia um jogador da partida (linha Player do CREATE_GAME).
// EntityID é como o log se refere ao jogador enquanto entidade (Entity=2);
// PlayerID é como ele indica de quem é cada carta (CONTROLLER, player=).
type PlayerDeclared struct {
	EntityID int
	PlayerID int
}

func (PlayerDeclared) isEvent() {}

// intValue procura em line o par chave=valor (separado por espaços) da chave
// key e devolve o valor como int. Vírgulas e colchetes de fechamento no fim do
// valor são ignorados, como em "PlayerID=1, PlayerName=..." (linhas
// DebugPrintGame) e "player=2]" (entidades entre colchetes). O bool vem false
// quando a chave não existe ou quando o valor não é um número.
func intValue(line, key string) (int, bool) {
	for _, field := range strings.Fields(line) {
		k, value, _ := strings.Cut(field, "=")
		if k != key {
			continue
		}
		finalValue := strings.TrimRight(value, ",]")
		n, err := strconv.Atoi(finalValue)
		return n, err == nil
	}
	return 0, false
}

// PlayerNamed informa o nome de um jogador (linha DebugPrintGame com PlayerName=).
// O nome vem exatamente como está no log: o do oponente costuma ser
// "UNKNOWN HUMAN PLAYER", e cabe ao estado da partida interpretar isso.
type PlayerNamed struct {
	PlayerID int
	Name     string
}

func (PlayerNamed) isEvent() {}

type CardPlayed struct {
	EntityID int
	PlayerID int
	CardID   string
}

func (CardPlayed) isEvent() {}
