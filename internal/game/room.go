package game

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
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
		return r.playCardLocked(player, action.CardID, action.TargetID, action.TreatAs, action.TargetZone, action.TargetCard)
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
	message = localizeLogMessage(message)
	r.Game.Logs = append(r.Game.Logs, message)
	if len(r.Game.Logs) > 100 {
		r.Game.Logs = r.Game.Logs[len(r.Game.Logs)-100:]
	}
	if r.Store != nil {
		_ = r.Store.AppendLog(r.Game.ID, len(r.Game.Logs), message)
	}
}

func localizeLogMessage(message string) string {
	replacements := map[string]string{
		"game started":                  "游戏开始",
		"connected":                     "已连接",
		"disconnected":                  "已断开连接",
		"turn started":                  "回合开始",
		"turn ended":                    "回合结束",
		"is resolving delayed trick":    "正在结算延时锦囊",
		"used peach and recovered 1 HP": "使用了【桃】，回复了1点体力",
		"used wine in dying state and recovered 1 HP":      "在濒死状态下使用了【酒】，回复了1点体力",
		"used wine and the next slash will deal +1 damage": "使用了【酒】，下一张【杀】伤害+1",
		"skipped draw phase":                               "跳过摸牌阶段",
		"drew 2 cards":                                     "摸了2张牌",
		"skipped play phase":                               "跳过出牌阶段",
		"placed indulgence on":                             "对其使用了【乐不思蜀】",
		"placed supply shortage on":                        "对其使用了【兵粮寸断】",
		"placed lightning in judgment area":                "将【闪电】置入了判定区",
		"used slash on":                                    "对其使用了【杀】，正在等待【闪】",
		"used slash,":                                      "使用了【杀】，",
		"triggered qinglong blade for a follow-up slash":   "触发【青龙刀】，继续追加【杀】",
		"made the slash unavoidable":                       "使这张【杀】不可闪避",
		"did not respond in time":                          "超时未响应",
		"chose not to respond":                             "选择了不响应",
		"responded with":                                   "打出了",
		"may answer wuxie with another wuxie":              "可以继续打出【无懈可击】响应",
		"was negated":                                      "被【无懈可击】抵消",
		"used duel on":                                     "对其使用了【决斗】",
		"used barbarian invasion":                          "使用了【南蛮入侵】",
		"used arrow barrage":                               "使用了【万箭齐发】",
		"used ex nihilo and drew 2 cards":                  "使用了【无中生有】，摸了2张牌",
		"used dismantle on":                                "对其使用了【过河拆桥】",
		"used snatch on":                                   "对其使用了【顺手牵羊】",
		"will skip play phase because of indulgence":       "受到【乐不思蜀】影响，将跳过出牌阶段",
		"will skip draw phase because of supply shortage":  "受到【兵粮寸断】影响，将跳过摸牌阶段",
		"was hit by lightning":                             "被【闪电】命中",
		"lightning moved to":                               "【闪电】传给了",
		"lightning was discarded because next player already had one": "【闪电】因下家已有同名判定牌而弃置",
		"failed to answer duel":                              "未能打出【杀】响应【决斗】",
		"used guanxing on top":                               "发动了【观星】，查看并调整了牌堆顶",
		"triggered luoshen and obtained a black judged card": "发动了【洛神】，获得了黑色判定牌",
		"stopped luoshen on a red judged card":               "【洛神】因红色判定牌而结束",
		"triggered jizhi and drew 1 card":                    "发动了【集智】，摸了1张牌",
		"triggered fankui and obtained 1 card from":          "发动了【反馈】，获得了其一张牌",
		"triggered yiji and drew 2 cards":                    "发动了【遗计】，摸了2张牌",
		"used guicai to replace a judgment":                  "发动了【鬼才】，替换了判定牌",
		"judged":                                             "判定牌为",
		"answered":                                           "响应了",
		"failed to answer":                                   "未能响应",
		"equipped":                                           "装备了",
		"took":                                               "受到了",
		"used peach to save":                                 "打出【桃】救回了",
		"used wine to save":                                  "打出【酒】救回了",
		"is dying and is asking for peach":                   "进入濒死状态，正在求桃",
		"is waiting for":                                     "正在等待",
		"to use peach or wine":                               "打出【桃】或【酒】救援",
		"won the game":                                       "获得了胜利",
		"was defeated":                                       "被击败了",
		"ended play phase":                                   "结束了出牌阶段",
		"discarded":                                          "弃置了",
		"surrendered":                                        "投降了",
		"used zhiheng and exchanged":                         "发动了【制衡】，置换了",
		"used rende and recovered 1 HP":                      "发动了【仁德】，回复了1点体力",
		"used rende and gave":                                "发动了【仁德】，交给了对方",
	}
	for old, zh := range replacements {
		if strings.Contains(message, old) {
			message = strings.ReplaceAll(message, old, zh)
		}
	}
	cardReplacements := map[string]string{
		"sha": "杀", "shan": "闪", "tao": "桃", "jiu": "酒", "juedou": "决斗",
		"nanman": "南蛮入侵", "wanjian": "万箭齐发", "wuzhong": "无中生有",
		"guohe": "过河拆桥", "shunshou": "顺手牵羊", "wuxiekeji": "无懈可击",
		"lebusishu": "乐不思蜀", "bingliang": "兵粮寸断", "shandian": "闪电",
		"qinglongdao": "青龙刀", "zhangbashemao": "丈八蛇矛", "renwangdun": "仁王盾", "baguazhen": "八卦阵",
		"spade": "黑桃", "heart": "红桃", "club": "梅花", "diamond": "方片",
	}
	for old, zh := range cardReplacements {
		message = strings.ReplaceAll(message, old, zh)
	}
	return message
}
