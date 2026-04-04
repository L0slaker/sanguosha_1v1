package game

import (
	"errors"
	"fmt"

	"github.com/gorilla/websocket"
)

// attachConnection binds a websocket to an existing player slot.
func (r *Room) attachConnection(playerID string, conn *websocket.Conn) (*Player, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	player := r.findPlayerLocked(playerID)
	if player == nil {
		return nil, errors.New("player not found in room")
	}

	if player.Conn != nil {
		_ = player.Conn.Close()
	}
	player.Conn = conn
	player.IsOnline = true
	r.appendLogLocked(fmt.Sprintf("%s connected", player.Name))
	return player, nil
}

// readLoop keeps the room authoritative: every action comes through here,
// is validated under the room lock, then broadcasts the resulting state.
func (r *Room) readLoop(player *Player) {
	defer func() {
		r.mu.Lock()
		if player.Conn != nil {
			_ = player.Conn.Close()
		}
		player.Conn = nil
		player.IsOnline = false
		r.appendLogLocked(fmt.Sprintf("%s disconnected", player.Name))
		r.pushStateToAllLocked()
		r.mu.Unlock()
	}()

	for {
		var action wsAction
		if err := player.Conn.ReadJSON(&action); err != nil {
			return
		}

		r.mu.Lock()
		err := r.handleActionLocked(player, action)
		if err != nil {
			_ = r.Broadcaster.Send(player.Conn, "error", map[string]string{"message": err.Error()})
		}
		r.pushStateToAllLocked()
		r.mu.Unlock()
	}
}

func (r *Room) handleActionLocked(player *Player, action wsAction) error {
	if r.Game == nil {
		return errors.New("game not started")
	}
	if r.Game.WinnerID != "" {
		return errors.New("game already finished")
	}
	if player.ID != r.Game.CurrentTurn {
		return errors.New("not your turn")
	}

	switch action.Action {
	case "play_card":
		return r.playCardLocked(player, action.CardID, action.TargetID)
	case "skill_zhiheng":
		return r.zhihengLocked(player, action.CardIDs)
	case "end_play":
		if r.Game.Phase != PhasePlay {
			return errors.New("current phase is not play")
		}
		r.appendLogLocked(fmt.Sprintf("%s ended play phase", player.Name))
		r.enterDiscardPhaseLocked(player)
		return nil
	case "discard_card":
		if r.Game.Phase != PhaseDiscard {
			return errors.New("current phase is not discard")
		}
		if len(player.Hand) <= player.HP {
			return errors.New("no need to discard")
		}
		card, err := r.removeCardFromHandLocked(player, action.CardID)
		if err != nil {
			return err
		}
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s discarded a card", player.Name))
		if len(player.Hand) <= player.HP {
			r.endTurnLocked()
		}
		return nil
	default:
		return errors.New("unsupported action")
	}
}

func (r *Room) findPlayerLocked(playerID string) *Player {
	for _, player := range r.Players {
		if player != nil && player.ID == playerID {
			return player
		}
	}
	return nil
}

func (r *Room) findOpponentLocked(playerID string) *Player {
	for _, player := range r.Players {
		if player != nil && player.ID != playerID {
			return player
		}
	}
	return nil
}

func (r *Room) zhihengLocked(player *Player, cardIDs []string) error {
	if !hasSkill(player, SkillZhiheng) {
		return errors.New("current hero does not have zhiheng")
	}
	if r.Game.Phase != PhasePlay {
		return errors.New("zhiheng can only be used in play phase")
	}
	if player.Flags.ZhihengUsed {
		return errors.New("zhiheng already used this turn")
	}
	if len(cardIDs) == 0 {
		return errors.New("zhiheng requires at least one card")
	}

	discarded := make([]Card, 0, len(cardIDs))
	for _, cardID := range cardIDs {
		card, err := r.removeCardFromHandLocked(player, cardID)
		if err != nil {
			for _, restored := range discarded {
				player.Hand = append(player.Hand, restored)
			}
			return err
		}
		discarded = append(discarded, card)
	}

	for _, card := range discarded {
		r.discardCardLocked(card)
	}
	drawCardsLocked(r, player, len(discarded))
	player.Flags.ZhihengUsed = true
	r.appendLogLocked(fmt.Sprintf("%s used zhiheng and exchanged %d cards", player.Name, len(discarded)))
	return nil
}

func (r *Room) appendLogLocked(message string) {
	if r.Game == nil {
		return
	}
	r.Game.Logs = append(r.Game.Logs, message)
	if len(r.Game.Logs) > 30 {
		r.Game.Logs = r.Game.Logs[len(r.Game.Logs)-30:]
	}
}
