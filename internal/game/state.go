package game

// pushEventLocked 用同一份事件消息广播给所有在线玩家。
func (r *Room) pushEventLocked(messageType string, payload interface{}) {
	for _, player := range r.Players {
		if player == nil || player.Conn == nil {
			continue
		}
		_ = r.Broadcaster.Send(player.Conn, messageType, payload)
	}
}

// pushStateToAllLocked 逐个按玩家视角构建状态，再发送到各自连接。
func (r *Room) pushStateToAllLocked() {
	for _, player := range r.Players {
		if player == nil || player.Conn == nil {
			continue
		}
		payload := r.buildStateLocked(player.ID)
		_ = r.Broadcaster.Send(player.Conn, "state", payload)
	}
}

// buildStateLocked 生成某个玩家视角下的完整状态快照。
func (r *Room) buildStateLocked(playerID string) statePayload {
	self := r.findPlayerLocked(playerID)
	var selfSnapshot playerSnapshot
	var hand []Card
	if self != nil {
		selfSnapshot = toSnapshot(self)
		hand = append(hand, self.Hand...)
	}

	opponent := r.findOpponentLocked(playerID)
	var opponentSnapshot *playerSnapshot
	if opponent != nil {
		snapshot := toSnapshot(opponent)
		snapshot.HeroPool = nil
		opponentSnapshot = &snapshot
	}

	payload := statePayload{
		RoomID:     r.ID,
		RoomStatus: r.Status,
		Self:       selfSnapshot,
		Opponent:   opponentSnapshot,
		Hand:       hand,
	}
	if r.Game != nil {
		payload.CurrentTurn = r.Game.CurrentTurn
		payload.Phase = r.Game.Phase
		payload.DeckCount = len(r.Game.Deck)
		payload.DiscardPile = len(r.Game.DiscardPile)
		payload.Logs = append(payload.Logs, r.Game.Logs...)
		payload.WinnerID = r.Game.WinnerID
		payload.Pending = r.Game.Pending
	}
	return payload
}

// toSnapshot 把运行时玩家对象转换成前端友好的摘要结构。
func toSnapshot(player *Player) playerSnapshot {
	skills := make([]string, 0, len(player.Skills))
	for _, skill := range player.Skills {
		skills = append(skills, skill.Name())
	}

	return playerSnapshot{
		ID:        player.ID,
		Name:      player.Name,
		HeroID:    player.HeroID,
		Faction:   player.Faction,
		HeroPool:  append([]string(nil), player.HeroPool...),
		HeroReady: player.HeroReady,
		Seat:      player.Seat,
		HP:        player.HP,
		MaxHP:     player.MaxHP,
		HandCount: len(player.Hand),
		IsOnline:  player.IsOnline,
		Equipment: player.Equipment,
		Judgment:  append([]Card(nil), player.Judgment...),
		Flags:     player.Flags,
		Skills:    skills,
	}
}
