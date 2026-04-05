package game

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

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
	if r.Game != nil {
		r.appendLogLocked(fmt.Sprintf("%s connected", player.Name))
	}
	return player, nil
}

// readLoop keeps the room authoritative: every action comes through here.
func (r *Room) readLoop(player *Player) {
	defer func() {
		r.mu.Lock()
		if player.Conn != nil {
			_ = player.Conn.Close()
		}
		player.Conn = nil
		player.IsOnline = false
		if r.Game != nil {
			r.appendLogLocked(fmt.Sprintf("%s disconnected", player.Name))
		}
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
	switch action.Action {
	case "choose_hero":
		return r.chooseHeroLocked(player, action.CardID)
	case "restart_game":
		return r.restartLocked(player)
	}

	if r.Status == RoomPicking {
		return errors.New("waiting for hero selection")
	}
	if r.Game == nil {
		return errors.New("game not started")
	}
	if r.Game.WinnerID != "" {
		return errors.New("game already finished")
	}
	if action.Action == "surrender" {
		return r.surrenderLocked(player)
	}
	if r.Game.Pending != nil {
		if player.ID != r.Game.Pending.TargetID {
			return errors.New("waiting for opponent response")
		}
		switch action.Action {
		case "respond_card":
			return r.respondCardLocked(player, action.CardID, action.TreatAs)
		case "skip_response":
			return r.skipResponseLocked(player)
		default:
			return errors.New("you must resolve the current response window first")
		}
	}
	if player.ID != r.Game.CurrentTurn {
		return errors.New("not your turn")
	}

	switch action.Action {
	case "play_card":
		return r.playCardLocked(player, action.CardID, action.TargetID, action.TreatAs)
	case "skill_zhiheng":
		return r.zhihengLocked(player, action.CardIDs)
	case "skill_rende":
		return r.rendeLocked(player, action.CardIDs)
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
		cardIDs := action.CardIDs
		if len(cardIDs) == 0 && action.CardID != "" {
			cardIDs = []string{action.CardID}
		}
		if len(cardIDs) == 0 {
			return errors.New("please select at least one card to discard")
		}
		need := len(player.Hand) - player.HP
		if len(cardIDs) > need {
			return errors.New("discard count exceeds required amount")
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
		r.appendLogLocked(fmt.Sprintf("%s discarded %d card(s)", player.Name, len(discarded)))
		if len(player.Hand) <= player.HP {
			r.endTurnLocked()
		}
		return nil
	case "respond_card", "skip_response":
		return errors.New("there is no pending response")
	default:
		return errors.New("unsupported action")
	}
}

// surrenderLocked 允许玩家主动认输，并立即结束当前对局。
func (r *Room) surrenderLocked(player *Player) error {
	if r.Game == nil || r.Game.WinnerID != "" {
		return errors.New("game already finished")
	}
	opponent := r.findOpponentLocked(player.ID)
	if opponent == nil {
		return errors.New("no opponent available")
	}
	if r.pendingTimer != nil {
		r.pendingTimer.Stop()
		r.pendingTimer = nil
	}
	r.Game.Pending = nil
	r.Game.WinnerID = opponent.ID
	r.Game.Phase = PhaseOver
	r.appendLogLocked(fmt.Sprintf("%s surrendered, %s won the game", player.Name, opponent.Name))
	if r.Store != nil {
		_ = r.Store.FinishMatch(r.Game.ID, opponent.ID, opponent.HeroID)
	}
	r.pushEventLocked("game_over", map[string]string{
		"winner_id": opponent.ID,
	})
	return nil
}

func prepareHeroSelectionLocked(room *Room) {
	room.Status = RoomPicking
	if room.pendingTimer != nil {
		room.pendingTimer.Stop()
		room.pendingTimer = nil
	}
	room.Game = nil
	for _, player := range room.Players {
		if player == nil {
			continue
		}
		player.HeroID = ""
		player.Faction = ""
		player.HeroReady = false
		player.Hand = nil
		player.Equipment = Equipment{}
		player.Flags = PlayerFlags{}
		player.Skills = nil
	}
	assignHeroPoolsLocked(room, 3)
}

func randomHeroOptions(count int) []string {
	ids := allHeroIDs()
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	if count > len(ids) {
		count = len(ids)
	}
	return append([]string(nil), ids[:count]...)
}

// assignHeroPoolsLocked 为房间内玩家分配尽量互不重复的随机选将池。
func assignHeroPoolsLocked(room *Room, count int) {
	players := make([]*Player, 0, len(room.Players))
	for _, player := range room.Players {
		if player != nil {
			players = append(players, player)
		}
	}
	if len(players) == 0 {
		return
	}

	ids := allHeroIDs()
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })

	totalNeeded := len(players) * count
	if len(ids) >= totalNeeded {
		offset := 0
		for _, player := range players {
			player.HeroPool = append([]string(nil), ids[offset:offset+count]...)
			offset += count
		}
		return
	}

	for _, player := range players {
		pool := make([]string, 0, count)
		for _, id := range ids {
			if containsString(pool, id) {
				continue
			}
			alreadyTaken := false
			for _, other := range players {
				if other == player {
					continue
				}
				if containsString(other.HeroPool, id) {
					alreadyTaken = true
					break
				}
			}
			if alreadyTaken {
				continue
			}
			pool = append(pool, id)
			if len(pool) == count {
				break
			}
		}
		if len(pool) < count {
			extra := randomHeroOptions(count - len(pool))
			for _, id := range extra {
				if containsString(pool, id) {
					continue
				}
				pool = append(pool, id)
				if len(pool) == count {
					break
				}
			}
		}
		player.HeroPool = pool
	}
}

func (r *Room) chooseHeroLocked(player *Player, heroID string) error {
	if r.Status != RoomPicking {
		return errors.New("room is not in hero selection")
	}
	if !containsString(player.HeroPool, heroID) {
		return errors.New("hero is not in your options")
	}

	profile := getHeroProfile(heroID)
	player.HeroID = heroID
	player.Faction = profile.Faction
	player.MaxHP = profile.MaxHP
	player.HP = profile.MaxHP
	player.HeroReady = true
	player.Skills = buildSkills(heroID)

	if r.allPlayersHeroReadyLocked() {
		startGameLocked(r)
	}
	return nil
}

func (r *Room) restartLocked(player *Player) error {
	_ = player
	if r.Players[0] == nil || r.Players[1] == nil {
		return errors.New("restart requires two players in room")
	}
	prepareHeroSelectionLocked(r)
	return nil
}

func (r *Room) allPlayersHeroReadyLocked() bool {
	for _, player := range r.Players {
		if player == nil || !player.HeroReady || player.HeroID == "" {
			return false
		}
	}
	return true
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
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

func (r *Room) rendeLocked(player *Player, cardIDs []string) error {
	if !hasSkill(player, SkillRende) {
		return errors.New("current hero does not have rende")
	}
	if r.Game.Phase != PhasePlay {
		return errors.New("rende can only be used in play phase")
	}
	if len(cardIDs) == 0 {
		return errors.New("rende requires at least one card")
	}

	target := r.findOpponentLocked(player.ID)
	if target == nil {
		return errors.New("no opponent available")
	}

	moved := 0
	for _, cardID := range cardIDs {
		card, err := r.removeCardFromHandLocked(player, cardID)
		if err != nil {
			return err
		}
		target.Hand = append(target.Hand, card)
		moved++
	}

	player.Flags.RendeGiven += moved
	if !player.Flags.RendeHealed && player.Flags.RendeGiven >= 2 && player.HP < player.MaxHP {
		player.HP++
		player.Flags.RendeHealed = true
		r.appendLogLocked(fmt.Sprintf("%s used rende and recovered 1 HP", player.Name))
	}
	r.appendLogLocked(fmt.Sprintf("%s used rende and gave %d card(s) to %s", player.Name, moved, target.Name))
	return nil
}

func (r *Room) appendLogLocked(message string) {
	if r.Game == nil {
		return
	}
	r.Game.Logs = append(r.Game.Logs, message)
	if len(r.Game.Logs) > 100 {
		r.Game.Logs = r.Game.Logs[len(r.Game.Logs)-100:]
	}
	if r.Store != nil {
		_ = r.Store.AppendLog(r.Game.ID, len(r.Game.Logs), message)
	}
}
