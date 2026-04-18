package game

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// startGameLocked initializes the room and deals the opening hand.
func startGameLocked(room *Room) {
	game := &Game{
		Deck:        NewDeck(),
		DiscardPile: make([]Card, 0),
		Phase:       PhaseStart,
		Logs:        make([]string, 0, 16),
	}
	Shuffle(game.Deck)
	room.Game = game
	room.Status = RoomPlaying

	for _, player := range room.Players {
		profile := getHeroProfile(player.HeroID)
		player.Faction = profile.Faction
		player.HP = profile.MaxHP
		player.MaxHP = profile.MaxHP
		player.HeroReady = true
		player.HeroPool = nil
		player.Hand = nil
		player.Judgment = nil
		player.Equipment = Equipment{}
		player.Flags = PlayerFlags{}
		player.Skills = buildSkills(player.HeroID)
		drawCardsLocked(room, player, 4)
	}

	if room.Store != nil {
		players := make([]MatchPlayerInfo, 0, 2)
		for _, player := range room.Players {
			if player == nil {
				continue
			}
			players = append(players, MatchPlayerInfo{
				PlayerID: player.ID,
				Name:     player.Name,
				HeroID:   player.HeroID,
				Faction:  player.Faction,
				Seat:     player.Seat,
			})
		}
		matchID, err := room.Store.CreateMatch(room.ID, players)
		if err == nil {
			game.ID = matchID
		}
	}

	game.CurrentTurn = room.Players[0].ID
	room.appendLogLocked("game started")
	room.pushEventLocked("game_start", map[string]string{
		"room_id":        room.ID,
		"current_turn":   game.CurrentTurn,
		"starting_phase": PhaseStart,
	})
	room.startTurnLocked()
}

// startTurnLocked resets turn-scoped flags and advances to the play phase.
func (r *Room) startTurnLocked() {
	current := r.findPlayerLocked(r.Game.CurrentTurn)
	if current == nil {
		return
	}

	current.Flags.ZhihengUsed = false
	current.Flags.SlashUsed = 0
	current.Flags.RendeGiven = 0
	current.Flags.RendeHealed = false
	current.Flags.WineActive = false
	current.Flags.SkipDraw = false
	current.Flags.SkipPlay = false
	r.Game.Phase = PhaseStart
	r.appendLogLocked(fmt.Sprintf("%s turn started", current.Name))
	r.resolveStartPhaseSkillsLocked(current)
	r.Game.Phase = PhaseJudge
	if r.processJudgmentPhaseLocked(current) {
		return
	}
	r.continueAfterJudgeLocked(current)
}

func (r *Room) enterDiscardPhaseLocked(player *Player) {
	r.Game.Phase = PhaseDiscard
	if len(player.Hand) <= player.HP {
		r.endTurnLocked()
	}
}

func (r *Room) endTurnLocked() {
	current := r.findPlayerLocked(r.Game.CurrentTurn)
	next := r.findOpponentLocked(r.Game.CurrentTurn)
	if current != nil {
		current.Flags.WineActive = false
		r.appendLogLocked(fmt.Sprintf("%s turn ended", current.Name))
	}
	if next == nil || r.Game.WinnerID != "" {
		return
	}
	r.Game.CurrentTurn = next.ID
	r.startTurnLocked()
}

func drawCardsLocked(room *Room, player *Player, count int) {
	for i := 0; i < count; i++ {
		card, ok := drawOneLocked(room)
		if !ok {
			return
		}
		player.Hand = append(player.Hand, card)
	}
}

func drawOneLocked(room *Room) (Card, bool) {
	if len(room.Game.Deck) == 0 {
		if len(room.Game.DiscardPile) == 0 {
			return Card{}, false
		}
		room.Game.Deck = append(room.Game.Deck, room.Game.DiscardPile...)
		room.Game.DiscardPile = nil
		Shuffle(room.Game.Deck)
	}

	card := room.Game.Deck[0]
	room.Game.Deck = room.Game.Deck[1:]
	return card, true
}

// continueAfterJudgeLocked 在判定阶段结束后继续摸牌和出牌阶段。
func (r *Room) continueAfterJudgeLocked(player *Player) {
	if player == nil || r.Game == nil || r.Game.WinnerID != "" {
		return
	}
	r.Game.Phase = PhaseDraw
	if player.Flags.SkipDraw {
		player.Flags.SkipDraw = false
		r.appendLogLocked(fmt.Sprintf("%s skipped draw phase", player.Name))
	} else {
		drawCardsLocked(r, player, 2)
		r.appendLogLocked(fmt.Sprintf("%s drew 2 cards", player.Name))
	}
	if r.Game.WinnerID != "" {
		return
	}
	if player.Flags.SkipPlay {
		player.Flags.SkipPlay = false
		r.appendLogLocked(fmt.Sprintf("%s skipped play phase", player.Name))
		r.enterDiscardPhaseLocked(player)
		return
	}
	r.Game.Phase = PhasePlay
}

// processJudgmentPhaseLocked 逆序处理判定区中的延时锦囊；返回 true 表示进入等待响应。
func (r *Room) processJudgmentPhaseLocked(player *Player) bool {
	if player == nil || len(player.Judgment) == 0 {
		return false
	}
	index := len(player.Judgment) - 1
	card := player.Judgment[index]
	r.appendLogLocked(fmt.Sprintf("%s is resolving delayed trick %s", player.Name, card.Name))
	responder := player
	if !hasCardByName(player.Hand, CardNegate) {
		responder = r.findOpponentLocked(player.ID)
	}
	if responder == nil {
		r.resolveDelayedTrickLocked(player, index, false)
		return false
	}
	r.setPendingResponseLocked(&PendingResponse{
		ID:             fmt.Sprintf("pending-%d", time.Now().UnixNano()),
		Kind:           "delayed_trick",
		SourceID:       player.ID,
		TargetID:       responder.ID,
		EffectTargetID: player.ID,
		Card:           card,
		RespondWith:    CardNegate,
		ResumePlayerID: player.ID,
		ResumeIndex:    index,
	})
	return true
}

// playCardLocked 是出牌阶段的主入口，负责检查牌的可用性并推进结算。
func (r *Room) playCardLocked(player *Player, cardID, targetID, treatAs string, targetZone string, targetCard string) error {
	if r.Game.Phase != PhasePlay {
		return errors.New("current phase is not play")
	}

	card, err := r.removeCardFromHandLocked(player, cardID)
	if err != nil {
		return err
	}

	target := r.findOpponentLocked(player.ID)
	if targetID != "" {
		target = r.findPlayerLocked(targetID)
	}

	if err := r.applyActiveCardConversionLocked(player, &card, treatAs); err != nil {
		player.Hand = append(player.Hand, card)
		return err
	}

	switch card.Name {
	case CardSlash:
		if target == nil || target.ID == player.ID {
			player.Hand = append(player.Hand, card)
			return errors.New("slash requires a valid opponent target")
		}
		if hasSkill(target, SkillKongcheng) && len(target.Hand) == 0 {
			player.Hand = append(player.Hand, card)
			return errors.New("target cannot be selected because of kongcheng")
		}
		if !r.canUseSlashLocked(player) {
			player.Hand = append(player.Hand, card)
			return errors.New("you can only use one slash in a turn")
		}
		if !r.canAttackLocked(player, target) {
			player.Hand = append(player.Hand, card)
			return errors.New("target out of attack range")
		}
		player.Flags.SlashUsed++
		damage := r.consumeSlashDamageBonusLocked(player)
		r.launchSlashLocked(player, target, card, damage, 0)
		return nil
	case CardPeach:
		if !r.canUsePeachLocked(player) {
			player.Hand = append(player.Hand, card)
			return errors.New("peach can only be used when wounded or in dying")
		}
		player.HP++
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s used peach and recovered 1 HP", player.Name))
	case CardWine:
		if player.HP <= 0 {
			player.HP++
			r.discardCardLocked(card)
			r.appendLogLocked(fmt.Sprintf("%s used wine in dying state and recovered 1 HP", player.Name))
			return nil
		}
		if player.Flags.WineActive {
			player.Hand = append(player.Hand, card)
			return errors.New("wine effect is already active")
		}
		player.Flags.WineActive = true
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s used wine and the next slash will deal +1 damage", player.Name))
		return nil
	case CardDuel:
		if target == nil || target.ID == player.ID {
			player.Hand = append(player.Hand, card)
			return errors.New("duel requires a valid opponent target")
		}
		if hasSkill(target, SkillKongcheng) && len(target.Hand) == 0 {
			player.Hand = append(player.Hand, card)
			return errors.New("target cannot be selected because of kongcheng")
		}
		r.beginTrickResponseLocked(player, target, card)
		return nil
	case CardBarbarian:
		r.beginTrickResponseLocked(player, target, card)
		return nil
	case CardArrowBarrage:
		r.beginTrickResponseLocked(player, target, card)
		return nil
	case CardExNihilo:
		r.beginTrickResponseLocked(player, player, card)
		return nil
	case CardDismantle:
		if target == nil || !r.hasRemovableTargetLocked(target, targetZone, targetCard) {
			player.Hand = append(player.Hand, card)
			return errors.New("target has no removable card for dismantle")
		}
		r.beginTargetedTrickResponseLocked(player, target, card, targetZone, targetCard)
		return nil
	case CardSnatch:
		if target == nil || !r.hasRemovableTargetLocked(target, targetZone, targetCard) {
			player.Hand = append(player.Hand, card)
			return errors.New("target has no removable card for snatch")
		}
		if !hasSkill(player, SkillQicai) && r.distanceBetweenLocked(player, target) != 1 {
			player.Hand = append(player.Hand, card)
			return errors.New("snatch can only target distance 1")
		}
		r.beginTargetedTrickResponseLocked(player, target, card, targetZone, targetCard)
		return nil
	case CardIndulgence:
		if target == nil || target.ID == player.ID {
			player.Hand = append(player.Hand, card)
			return errors.New("indulgence requires another target")
		}
		if r.hasJudgmentCardLocked(target, CardIndulgence) {
			player.Hand = append(player.Hand, card)
			return errors.New("target already has indulgence")
		}
		target.Judgment = append(target.Judgment, card)
		r.appendLogLocked(fmt.Sprintf("%s placed indulgence on %s", player.Name, target.Name))
		return nil
	case CardSupplyShort:
		if target == nil || target.ID == player.ID {
			player.Hand = append(player.Hand, card)
			return errors.New("supply shortage requires another target")
		}
		if r.distanceBetweenLocked(player, target) != 1 {
			player.Hand = append(player.Hand, card)
			return errors.New("supply shortage can only target distance 1")
		}
		if r.hasJudgmentCardLocked(target, CardSupplyShort) {
			player.Hand = append(player.Hand, card)
			return errors.New("target already has supply shortage")
		}
		target.Judgment = append(target.Judgment, card)
		r.appendLogLocked(fmt.Sprintf("%s placed supply shortage on %s", player.Name, target.Name))
		return nil
	case CardLightning:
		if r.hasJudgmentCardLocked(player, CardLightning) {
			player.Hand = append(player.Hand, card)
			return errors.New("you already have lightning in judgment area")
		}
		player.Judgment = append(player.Judgment, card)
		r.appendLogLocked(fmt.Sprintf("%s placed lightning in judgment area", player.Name))
		return nil
	default:
		if card.Type == CardTypeEquip {
			r.equipCardLocked(player, card)
			return nil
		}
		player.Hand = append(player.Hand, card)
		return errors.New("unknown card")
	}

	return nil
}

// canUsePeachLocked 鍒ゆ柇涓诲姩鎵撳嚭妗冩槸鍚︽弧瓒宠鍒欍€?
func (r *Room) canUsePeachLocked(player *Player) bool {
	return player != nil && player.HP < player.MaxHP
}

// canUseSlashLocked 鍒ゆ柇褰撳墠鍑虹墝闃舵杩樿兘鍚﹀啀涓诲姩浣跨敤鏉€銆?
func (r *Room) canUseSlashLocked(player *Player) bool {
	if player == nil {
		return false
	}
	if hasSkill(player, SkillPaoxiao) {
		return true
	}
	return player.Flags.SlashUsed < 1
}

// resolveSlashLocked 处理【杀】的完整结算，包括防具、生效与追击。
// launchSlashLocked 统一处理一次【杀】的发起流程，确保追击也会走完整判定和响应逻辑。
func (r *Room) launchSlashLocked(attacker, target *Player, slash Card, damage int, depth int) {
	undodgeable := r.resolveTieqiLocked(attacker, target)
	if undodgeable {
		r.resolveSlashLocked(attacker, target, slash, damage, depth, true)
		return
	}
	r.beginSlashResponseLocked(attacker, target, slash, damage, depth)
}

func (r *Room) resolveSlashLocked(attacker, target *Player, slash Card, damage int, depth int, undodgeable bool) {
	r.discardCardLocked(slash)
	if target.Equipment.Armor != nil && target.Equipment.Armor.Name == CardRenwang && slash.Color == ColorBlack {
		r.appendLogLocked(fmt.Sprintf("%s's renwang shield nullified a black slash", target.Name))
		return
	}
	if damage <= 0 {
		damage = 1
	}

	if !undodgeable {
		if dodgeCard, ok := r.consumeDodgeLocked(target, &slash); ok {
			r.appendLogLocked(fmt.Sprintf("%s used slash, %s responded with %s", attacker.Name, target.Name, dodgeCard.Name))
			if attacker.Equipment.Weapon != nil && attacker.Equipment.Weapon.Name == CardQinglong && depth < 6 {
				if followUp, ok := r.consumeSlashLocked(attacker, true); ok {
					r.appendLogLocked(fmt.Sprintf("%s triggered qinglong blade for a follow-up slash", attacker.Name))
					r.launchSlashLocked(attacker, target, followUp, 1, depth+1)
				}
			}
			return
		}
	} else {
		r.appendLogLocked(fmt.Sprintf("%s's tieqi made the slash unavoidable", attacker.Name))
	}

	r.damageLocked(attacker, target, damage, &slash)
}

// beginSlashResponseLocked 创建【杀】的响应窗口，让目标决定是否出【闪】。
func (r *Room) beginSlashResponseLocked(attacker, target *Player, slash Card, damage int, depth int) {
	r.discardCardLocked(slash)
	r.appendLogLocked(fmt.Sprintf("%s used slash on %s and is waiting for shan", attacker.Name, target.Name))
	r.setPendingResponseLocked(&PendingResponse{
		ID:             fmt.Sprintf("pending-%d", time.Now().UnixNano()),
		Kind:           "slash",
		SourceID:       attacker.ID,
		TargetID:       target.ID,
		EffectTargetID: target.ID,
		Card:           slash,
		Damage:         damage,
		RespondWith:    CardDodge,
		NegateCount:    depth,
	})
}

func (r *Room) beginTrickResponseLocked(source, target *Player, card Card) {
	responder := r.findOpponentLocked(source.ID)
	if responder == nil {
		r.discardCardLocked(card)
		r.resolveTrickEffectLocked(source, target, card, false)
		return
	}

	r.discardCardLocked(card)
	r.appendLogLocked(fmt.Sprintf("%s used %s and is waiting for wuxie from %s", source.Name, card.Name, responder.Name))
	r.setPendingResponseLocked(&PendingResponse{
		ID:             fmt.Sprintf("pending-%d", time.Now().UnixNano()),
		Kind:           "trick",
		SourceID:       source.ID,
		TargetID:       responder.ID,
		EffectTargetID: targetIDOrEmpty(target),
		Card:           card,
		RespondWith:    CardNegate,
		NegateCount:    0,
	})
}

// beginTargetedTrickResponseLocked 为需要指定拆取区域的锦囊保留目标信息。
func (r *Room) beginTargetedTrickResponseLocked(source, target *Player, card Card, targetZone string, targetCard string) {
	responder := r.findOpponentLocked(source.ID)
	if responder == nil {
		r.discardCardLocked(card)
		r.resolveTargetedTrickEffectLocked(source, target, card, false, targetZone, targetCard)
		return
	}

	r.discardCardLocked(card)
	r.appendLogLocked(fmt.Sprintf("%s used %s and is waiting for wuxie from %s", source.Name, card.Name, responder.Name))
	r.setPendingResponseLocked(&PendingResponse{
		ID:             fmt.Sprintf("pending-%d", time.Now().UnixNano()),
		Kind:           "targeted_trick",
		SourceID:       source.ID,
		TargetID:       responder.ID,
		EffectTargetID: targetIDOrEmpty(target),
		Card:           card,
		RespondWith:    CardNegate,
		TargetZone:     targetZone,
		TargetCard:     targetCard,
	})
}

// setPendingResponseLocked 保存当前响应窗口，并启动 10 秒超时结算。
func (r *Room) setPendingResponseLocked(pending *PendingResponse) {
	if r.Game == nil {
		return
	}
	if r.pendingTimer != nil {
		r.pendingTimer.Stop()
		r.pendingTimer = nil
	}
	r.Game.Pending = pending
	if pending == nil {
		return
	}

	pendingID := pending.ID
	timeout := r.pendingTimeoutLocked(pending)
	pending.ExpiresAt = time.Now().Add(timeout)
	r.pendingTimer = time.AfterFunc(timeout, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.Game == nil || r.Game.Pending == nil || r.Game.Pending.ID != pendingID {
			return
		}
		if responder := r.findPlayerLocked(r.Game.Pending.TargetID); responder != nil {
			r.appendLogLocked(fmt.Sprintf("%s did not respond in time", responder.Name))
		}
		r.resolvePendingResponseLocked(false)
		r.pushStateToAllLocked()
	})
}

func (r *Room) skipResponseLocked(player *Player) error {
	if r.Game == nil || r.Game.Pending == nil {
		return errors.New("there is no pending response")
	}
	if player.ID != r.Game.Pending.TargetID {
		return errors.New("you are not the responder")
	}
	r.appendLogLocked(fmt.Sprintf("%s chose not to respond", player.Name))
	r.resolvePendingResponseLocked(false)
	return nil
}

func (r *Room) respondCardLocked(player *Player, cardID, treatAs string) error {
	if r.Game == nil || r.Game.Pending == nil {
		return errors.New("there is no pending response")
	}
	pending := r.Game.Pending
	if player.ID != pending.TargetID {
		return errors.New("you are not the responder")
	}

	card, err := r.removeCardFromHandLocked(player, cardID)
	if err != nil {
		return err
	}
	if pending.Kind == "rescue" {
		if card.Name != CardPeach && card.Name != CardWine {
			player.Hand = append(player.Hand, card)
			return errors.New("only peach or wine can be used to rescue a dying player")
		}
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s responded with %s", player.Name, card.Name))
		r.resolvePendingResponseLocked(true)
		return nil
	}
	if err := r.applyResponseCardConversionLocked(player, &card, pending.RespondWith, treatAs); err != nil {
		player.Hand = append(player.Hand, card)
		return err
	}
	if card.Name != pending.RespondWith {
		player.Hand = append(player.Hand, card)
		return errors.New("selected card cannot be used for this response")
	}

	r.discardCardLocked(card)
	r.appendLogLocked(fmt.Sprintf("%s responded with %s", player.Name, card.Name))
	if pending.RespondWith == CardNegate {
		nextResponder := r.findOpponentLocked(player.ID)
		if nextResponder != nil && pending.NegateCount < 8 {
			pending.TargetID = nextResponder.ID
			pending.NegateCount++
			pending.ExpiresAt = time.Now().Add(10 * time.Second)
			r.appendLogLocked(fmt.Sprintf("%s may answer wuxie with another wuxie", nextResponder.Name))
			r.setPendingResponseLocked(pending)
			return nil
		}
	}
	r.resolvePendingResponseLocked(true)
	return nil
}

// resolvePendingResponseLocked 在响应结束后继续推进【杀】、锦囊或 AOE 的后续结算。
func (r *Room) resolvePendingResponseLocked(responded bool) {
	if r.Game == nil || r.Game.Pending == nil {
		return
	}
	pending := r.Game.Pending
	if r.pendingTimer != nil {
		r.pendingTimer.Stop()
		r.pendingTimer = nil
	}
	r.Game.Pending = nil

	source := r.findPlayerLocked(pending.SourceID)
	target := r.findPlayerLocked(pending.EffectTargetID)
	responder := r.findPlayerLocked(pending.TargetID)
	switch pending.Kind {
	case "slash":
		if responded {
			if source != nil && source.Equipment.Weapon != nil && source.Equipment.Weapon.Name == CardQinglong {
				if followUp, ok := r.consumeSlashLocked(source, true); ok {
					r.appendLogLocked(fmt.Sprintf("%s triggered qinglong blade for a follow-up slash", source.Name))
					if pending.Undodgeable {
						r.resolveSlashLocked(source, target, followUp, 1, 1, true)
					} else {
						r.launchSlashLocked(source, target, followUp, 1, maxInt(pending.NegateCount, 0)+1)
					}
				}
			}
			return
		}
		r.damageLocked(source, target, maxInt(pending.Damage, 1), &pending.Card)
	case "trick":
		negated := responded || pending.NegateCount%2 == 1
		r.resolveTrickEffectLocked(source, target, pending.Card, negated)
	case "targeted_trick":
		negated := responded || pending.NegateCount%2 == 1
		r.resolveTargetedTrickEffectLocked(source, target, pending.Card, negated, pending.TargetZone, pending.TargetCard)
	case "aoe":
		if responded {
			return
		}
		r.damageLocked(source, target, maxInt(pending.Damage, 1), &pending.Card)
	case "rescue":
		if responded && target != nil && responder != nil {
			target.HP++
			r.appendLogLocked(fmt.Sprintf("%s used a rescue card on %s", responder.Name, target.Name))
			if target.HP > 0 {
				r.appendLogLocked(fmt.Sprintf("%s was rescued from dying", target.Name))
				r.resumeAfterRescueLocked()
				return
			}
			r.continueDyingRescueLocked(target, source, pending.NegateCount)
			return
		}
		if target != nil {
			r.continueDyingRescueLocked(target, source, pending.NegateCount+1)
		}
	case "delayed_trick":
		negated := responded || pending.NegateCount%2 == 1
		player := r.findPlayerLocked(pending.ResumePlayerID)
		r.resolveDelayedTrickLocked(player, pending.ResumeIndex, negated)
	}
}

func (r *Room) resumeAfterRescueLocked() {
	if r.Game == nil || r.Game.ResumeKind == "" {
		return
	}
	resumeKind := r.Game.ResumeKind
	resumeID := r.Game.ResumeID
	r.Game.ResumeKind = ""
	r.Game.ResumeID = ""
	switch resumeKind {
	case "judgment":
		player := r.findPlayerLocked(resumeID)
		if player == nil || r.Game.WinnerID != "" {
			return
		}
		if r.processJudgmentPhaseLocked(player) {
			return
		}
		r.continueAfterJudgeLocked(player)
	}
}

func targetIDOrEmpty(player *Player) string {
	if player == nil {
		return ""
	}
	return player.ID
}

func (r *Room) resolveTrickEffectLocked(source, target *Player, card Card, negated bool) {
	if source == nil {
		return
	}
	if negated {
		r.appendLogLocked(fmt.Sprintf("%s's %s was negated", source.Name, card.Name))
		return
	}

	r.resolveJizhiLocked(source)
	switch card.Name {
	case CardDuel:
		if target == nil {
			return
		}
		r.appendLogLocked(fmt.Sprintf("%s used duel on %s", source.Name, target.Name))
		r.resolveDuelRecursiveLocked(target, source, card, 1)
	case CardBarbarian:
		r.appendLogLocked(fmt.Sprintf("%s used barbarian invasion", source.Name))
		if target != nil {
			r.beginAOEResponseLocked(source, target, card, CardSlash)
		}
	case CardArrowBarrage:
		r.appendLogLocked(fmt.Sprintf("%s used arrow barrage", source.Name))
		if target != nil {
			r.beginAOEResponseLocked(source, target, card, CardDodge)
		}
	case CardExNihilo:
		drawCardsLocked(r, source, 2)
		r.appendLogLocked(fmt.Sprintf("%s used ex nihilo and drew 2 cards", source.Name))
	case CardDismantle:
		if target == nil || len(target.Hand) == 0 {
			return
		}
		removed := r.discardRandomHandCardLocked(target)
		r.appendLogLocked(fmt.Sprintf("%s used dismantle on %s and removed %s", source.Name, target.Name, removed.Name))
	case CardSnatch:
		if target == nil || len(target.Hand) == 0 {
			return
		}
		stolen := r.takeRandomHandCardLocked(target)
		source.Hand = append(source.Hand, stolen)
		r.appendLogLocked(fmt.Sprintf("%s used snatch on %s and took 1 card", source.Name, target.Name))
	}
}

// resolveTargetedTrickEffectLocked 结算可指定手牌/装备区的顺手牵羊与过河拆桥。
func (r *Room) resolveTargetedTrickEffectLocked(source, target *Player, card Card, negated bool, targetZone string, targetCard string) {
	if source == nil {
		return
	}
	if negated {
		r.appendLogLocked(fmt.Sprintf("%s's %s was negated", source.Name, card.Name))
		return
	}
	r.resolveJizhiLocked(source)
	switch card.Name {
	case CardDismantle:
		removed, ok := r.removeTargetCardLocked(target, targetZone, targetCard, false)
		if !ok {
			return
		}
		r.appendLogLocked(fmt.Sprintf("%s used dismantle on %s and removed %s", source.Name, target.Name, removed.Name))
	case CardSnatch:
		stolen, ok := r.removeTargetCardLocked(target, targetZone, targetCard, true)
		if !ok {
			return
		}
		source.Hand = append(source.Hand, stolen)
		r.appendLogLocked(fmt.Sprintf("%s used snatch on %s and took %s", source.Name, target.Name, stolen.Name))
	default:
		r.resolveTrickEffectLocked(source, target, card, false)
	}
}

// resolveDelayedTrickLocked 处理判定区延时锦囊的判定与后续效果。
func (r *Room) resolveDelayedTrickLocked(player *Player, index int, negated bool) {
	if player == nil || index < 0 || index >= len(player.Judgment) {
		r.continueAfterJudgeLocked(player)
		return
	}
	card := player.Judgment[index]
	player.Judgment = append(player.Judgment[:index], player.Judgment[index+1:]...)
	if negated {
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s's delayed trick %s was negated", player.Name, card.Name))
		if r.processJudgmentPhaseLocked(player) {
			return
		}
		r.continueAfterJudgeLocked(player)
		return
	}

	judged, ok := drawOneLocked(r)
	if !ok {
		if r.processJudgmentPhaseLocked(player) {
			return
		}
		r.continueAfterJudgeLocked(player)
		return
	}
	r.discardCardLocked(judged)
	r.appendLogLocked(fmt.Sprintf("%s的【%s】判定牌为%s%d", player.Name, card.Name, judged.Suit, judged.Rank))

	switch card.Name {
	case CardIndulgence:
		r.discardCardLocked(card)
		if judged.Suit != SuitHeart {
			player.Flags.SkipPlay = true
			r.appendLogLocked(fmt.Sprintf("%s will skip play phase because of indulgence", player.Name))
		}
	case CardSupplyShort:
		r.discardCardLocked(card)
		if judged.Suit != SuitClub {
			player.Flags.SkipDraw = true
			r.appendLogLocked(fmt.Sprintf("%s will skip draw phase because of supply shortage", player.Name))
		}
	case CardLightning:
		if judged.Suit == SuitSpade && judged.Rank >= 2 && judged.Rank <= 9 {
			r.discardCardLocked(card)
			r.appendLogLocked(fmt.Sprintf("%s was hit by lightning", player.Name))
			r.Game.ResumeKind = "judgment"
			r.Game.ResumeID = player.ID
			r.damageLocked(nil, player, 3, &card)
		} else {
			next := r.findOpponentLocked(player.ID)
			if next != nil && !r.hasJudgmentCardLocked(next, CardLightning) {
				next.Judgment = append(next.Judgment, card)
				r.appendLogLocked(fmt.Sprintf("lightning moved to %s", next.Name))
			} else {
				r.discardCardLocked(card)
				r.appendLogLocked("lightning was discarded because next player already had one")
			}
		}
	}

	if r.Game.Pending != nil || r.Game.WinnerID != "" {
		return
	}
	if r.processJudgmentPhaseLocked(player) {
		return
	}
	r.continueAfterJudgeLocked(player)
}

func (r *Room) applyResponseCardConversionLocked(player *Player, card *Card, requiredName, treatAs string) error {
	if card == nil {
		return errors.New("response card is nil")
	}
	if treatAs == "" {
		return nil
	}
	if treatAs != requiredName {
		return errors.New("response conversion does not match required card")
	}

	switch requiredName {
	case CardSlash:
		if hasSkill(player, SkillLongdan) && card.Name == CardDodge {
			card.Name = CardSlash
			card.Type = CardTypeBasic
			return nil
		}
		if hasSkill(player, SkillWusheng) && card.Color == ColorRed && card.Type != CardTypeEquip {
			card.Name = CardSlash
			card.Type = CardTypeBasic
			return nil
		}
	case CardDodge:
		if hasSkill(player, SkillLongdan) && card.Name == CardSlash {
			card.Name = CardDodge
			return nil
		}
		if hasSkill(player, SkillQingguo) && card.Color == ColorBlack {
			card.Name = CardDodge
			return nil
		}
	}

	return errors.New("selected card cannot be converted for response")
}

func (r *Room) beginAOEResponseLocked(source, target *Player, card Card, responseName string) {
	r.appendLogLocked(fmt.Sprintf("%s is waiting for %s to answer %s with %s", source.Name, target.Name, card.Name, responseName))
	r.setPendingResponseLocked(&PendingResponse{
		ID:             fmt.Sprintf("pending-%d", time.Now().UnixNano()),
		Kind:           "aoe",
		SourceID:       source.ID,
		TargetID:       target.ID,
		EffectTargetID: target.ID,
		Card:           card,
		Damage:         1,
		RespondWith:    responseName,
	})
}

// resolveAOELocked processes targets in seat order, which keeps broadcast logs deterministic.
func (r *Room) resolveAOELocked(source *Player, card Card, responseName string) {
	for _, target := range r.otherPlayersInOrderLocked(source.ID) {
		if r.Game.WinnerID != "" {
			return
		}

		var responded bool
		switch responseName {
		case CardSlash:
			_, responded = r.consumeSlashLocked(target, false)
		case CardDodge:
			_, responded = r.consumeDodgeLocked(target, &card)
		}

		if responded {
			r.appendLogLocked(fmt.Sprintf("%s answered %s with %s", target.Name, card.Name, responseName))
			continue
		}
		r.damageLocked(source, target, 1, &card)
	}
}

// resolveDuelRecursiveLocked alternates slash responses until one side fails.
func (r *Room) resolveDuelRecursiveLocked(responder, challenger *Player, duel Card, depth int) {
	if responder == nil || challenger == nil || r.Game.WinnerID != "" || depth > 32 {
		return
	}

	slashCard, ok := r.consumeSlashLocked(responder, false)
	if !ok {
		r.appendLogLocked(fmt.Sprintf("%s failed to answer duel", responder.Name))
		r.damageLocked(challenger, responder, 1, &duel)
		return
	}

	r.appendLogLocked(fmt.Sprintf("%s answered duel with %s", responder.Name, slashCard.Name))
	r.resolveDuelRecursiveLocked(challenger, responder, duel, depth+1)
}

// resolveStartPhaseSkillsLocked 澶勭悊鍑嗗闃舵鑷姩鍙戝姩鐨勬妧鑳姐€?
func (r *Room) resolveStartPhaseSkillsLocked(player *Player) {
	if player == nil {
		return
	}
	if hasSkill(player, SkillGuanxing) {
		r.resolveGuanxingLocked(player)
	}
	if hasSkill(player, SkillLuoshen) {
		r.resolveLuoshenLocked(player)
	}
}

// resolveGuanxingLocked 绠€鍖栦负鑷姩鎶婇珮鏀剁泭鐗屾帓鍒扮墝鍫嗛《銆?
func (r *Room) resolveGuanxingLocked(player *Player) {
	count := len(r.alivePlayersLocked())
	if count > 5 {
		count = 5
	}
	if count <= 0 || len(r.Game.Deck) == 0 {
		return
	}
	if count > len(r.Game.Deck) {
		count = len(r.Game.Deck)
	}
	top := append([]Card(nil), r.Game.Deck[:count]...)
	sortCardsForGuanxing(top)
	copy(r.Game.Deck[:count], top)
	r.appendLogLocked(fmt.Sprintf("%s used guanxing on top %d cards", player.Name, count))
}

// resolveLuoshenLocked 鎸佺画鍒ゅ畾榛戣壊鐗屽苟鏀跺叆鎵嬩腑锛岀洿鍒板嚭鐜扮孩鑹插垽瀹氥€?
func (r *Room) resolveLuoshenLocked(player *Player) {
	for i := 0; i < 5; i++ {
		judged, ok := drawOneLocked(r)
		if !ok {
			return
		}
		judged = r.applyGuicaiLocked(player, judged, ColorBlack)
		if judged.Color == ColorBlack {
			player.Hand = append(player.Hand, judged)
			r.appendLogLocked(fmt.Sprintf("%s triggered luoshen and obtained a black judged card", player.Name))
			continue
		}
		r.discardCardLocked(judged)
		r.appendLogLocked(fmt.Sprintf("%s stopped luoshen on a red judged card", player.Name))
		return
	}
}

// resolveTieqiLocked 杩涜閾侀獞鍒ゅ畾锛岀孩鑹插垯鏈鏉€涓嶅彲闂伩銆?
func (r *Room) resolveTieqiLocked(attacker, target *Player) bool {
	if attacker == nil || target == nil || !hasSkill(attacker, SkillTieqi) {
		return false
	}
	judged, ok := drawOneLocked(r)
	if !ok {
		return false
	}
	judged = r.applyGuicaiLocked(attacker, judged, ColorRed)
	r.discardCardLocked(judged)
	if judged.Color == ColorRed {
		r.appendLogLocked(fmt.Sprintf("%s发动【铁骑】，判定牌为%s%d，结果为红色", attacker.Name, judged.Suit, judged.Rank))
		return true
	}
	r.appendLogLocked(fmt.Sprintf("%s发动【铁骑】，判定牌为%s%d，结果为黑色", attacker.Name, judged.Suit, judged.Rank))
	return false
}

// resolveJizhiLocked 璁╅粍鏈堣嫳鍦ㄤ娇鐢ㄩ敠鍥婂悗棰濆鎽镐竴寮犵墝銆?
func (r *Room) resolveJizhiLocked(player *Player) {
	if player == nil || !hasSkill(player, SkillJizhi) {
		return
	}
	drawCardsLocked(r, player, 1)
	r.appendLogLocked(fmt.Sprintf("%s triggered jizhi and drew 1 card", player.Name))
}

// resolveFankuiLocked 璁╁徃椹嚳鍦ㄥ彈浼ゅ悗鑾峰緱浼ゅ鏉ユ簮鐨勪竴寮犻殢鏈烘墜鐗屻€?
func (r *Room) resolveFankuiLocked(target, source *Player) {
	if target == nil || source == nil || !hasSkill(target, SkillFankui) || len(source.Hand) == 0 {
		return
	}
	stolen := r.takeRandomHandCardLocked(source)
	target.Hand = append(target.Hand, stolen)
	r.appendLogLocked(fmt.Sprintf("%s triggered fankui and obtained 1 card from %s", target.Name, source.Name))
}

// resolveYijiLocked 璁╅儹鍢夊彈浼ゅ悗鎽镐袱寮犵墝銆?
func (r *Room) resolveYijiLocked(target *Player) {
	if target == nil || !hasSkill(target, SkillYiji) {
		return
	}
	drawCardsLocked(r, target, 2)
	r.appendLogLocked(fmt.Sprintf("%s triggered yiji and drew 2 cards", target.Name))
}

// applyGuicaiLocked 鍏佽鍙搁┈鎳垮湪鍒ゅ畾鍓嶆浛鎹㈠垽瀹氱墝銆?
func (r *Room) applyGuicaiLocked(beneficiary *Player, judged Card, desiredColor string) Card {
	for _, candidate := range r.alivePlayersLocked() {
		if !hasSkill(candidate, SkillGuicai) || len(candidate.Hand) == 0 {
			continue
		}
		replacement, idx := chooseGuicaiCard(candidate.Hand, candidate, beneficiary, desiredColor)
		if idx < 0 {
			continue
		}
		candidate.Hand = append(candidate.Hand[:idx], candidate.Hand[idx+1:]...)
		r.discardCardLocked(judged)
		r.appendLogLocked(fmt.Sprintf("%s used guicai to replace a judgment", candidate.Name))
		return replacement
	}
	return judged
}

func chooseGuicaiCard(cards []Card, owner, beneficiary *Player, desiredColor string) (Card, int) {
	wantDesired := owner == beneficiary
	for idx, card := range cards {
		if wantDesired && card.Color == desiredColor {
			return card, idx
		}
		if !wantDesired && card.Color != desiredColor {
			return card, idx
		}
	}
	return Card{}, -1
}

func sortCardsForGuanxing(cards []Card) {
	score := func(card Card) int {
		switch card.Name {
		case CardPeach:
			return 100
		case CardExNihilo:
			return 90
		case CardNegate:
			return 80
		case CardSlash:
			return 70
		default:
			return 10
		}
	}
	for i := 0; i < len(cards); i++ {
		for j := i + 1; j < len(cards); j++ {
			if score(cards[j]) > score(cards[i]) {
				cards[i], cards[j] = cards[j], cards[i]
			}
		}
	}
}

func (r *Room) equipCardLocked(player *Player, card Card) {
	// Equipping follows the regular Sanguosha rule: replace the current card and move old equipment to discard.
	switch card.EquipSlot {
	case EquipSlotWeapon:
		if player.Equipment.Weapon != nil {
			r.discardCardLocked(*player.Equipment.Weapon)
		}
		player.Equipment.Weapon = &card
	case EquipSlotArmor:
		if player.Equipment.Armor != nil {
			r.discardCardLocked(*player.Equipment.Armor)
		}
		player.Equipment.Armor = &card
	case EquipSlotHorsePlus:
		if player.Equipment.HorsePlus != nil {
			r.discardCardLocked(*player.Equipment.HorsePlus)
		}
		player.Equipment.HorsePlus = &card
	case EquipSlotHorseMinus:
		if player.Equipment.HorseMinus != nil {
			r.discardCardLocked(*player.Equipment.HorseMinus)
		}
		player.Equipment.HorseMinus = &card
	}
	r.appendLogLocked(fmt.Sprintf("%s equipped %s", player.Name, card.Name))
}

func (r *Room) damageLocked(source, target *Player, amount int, sourceCard *Card) {
	if target == nil || amount <= 0 || r.Game.WinnerID != "" {
		return
	}

	target.HP -= amount
	cardName := "effect"
	if sourceCard != nil {
		cardName = sourceCard.Name
	}
	r.appendLogLocked(fmt.Sprintf("%s took %d damage from %s", target.Name, amount, cardName))

	r.emitEventLocked(&EventContext{
		Name:   "after_damage",
		Source: source,
		Target: target,
		Card:   sourceCard,
		Amount: amount,
	})
	r.resolveFankuiLocked(target, source)
	r.resolveYijiLocked(target)

	if target.HP <= 0 {
		r.beginDyingRescueLocked(target, source)
	}
}

// tryRescueDyingLocked 鍦ㄦ繏姝绘椂鎸夊骇浣嶉『搴忚嚜鍔ㄥ鎵炬鏉ユ晳鎻淬€?
// tryRescueDyingLocked 在濒死时依次尝试使用【桃】或【酒】救人。
func (r *Room) tryRescueDyingLocked(target *Player) bool {
	if target == nil {
		return false
	}

	for target.HP <= 0 {
		rescued := false
		candidates := append([]*Player{target}, r.otherPlayersInOrderLocked(target.ID)...)
		for _, candidate := range candidates {
			if candidate == nil {
				continue
			}
			if peach, ok := r.consumePeachForDyingLocked(candidate); ok {
				target.HP++
				r.discardCardLocked(peach)
				r.appendLogLocked(fmt.Sprintf("%s used peach to save %s", candidate.Name, target.Name))
				rescued = true
				break
			}
			if wine, ok := r.consumeWineForDyingLocked(candidate); ok {
				target.HP++
				r.discardCardLocked(wine)
				r.appendLogLocked(fmt.Sprintf("%s used wine to save %s", candidate.Name, target.Name))
				rescued = true
				break
			}
		}
		if !rescued {
			return false
		}
	}
	return true
}

// alivePlayersLocked 杩斿洖褰撳墠浠嶅瓨娲荤殑瑙掕壊鍒楄〃銆?
// beginDyingRescueLocked 在角色濒死时发起逐个求桃响应。
func (r *Room) beginDyingRescueLocked(target, source *Player) {
	if target == nil {
		return
	}
	r.appendLogLocked(fmt.Sprintf("%s is dying and is asking for peach", target.Name))
	r.continueDyingRescueLocked(target, source, 0)
}

// continueDyingRescueLocked 按顺序向可救援角色发起响应窗口。
func (r *Room) continueDyingRescueLocked(target, source *Player, responderIndex int) {
	if target == nil || target.HP > 0 {
		return
	}
	responders := append([]*Player{target}, r.otherPlayersInOrderLocked(target.ID)...)
	if responderIndex < 0 {
		responderIndex = 0
	}
	if responderIndex >= len(responders) {
		r.finishDefeatLocked(source, target)
		return
	}
	responder := responders[responderIndex]
	if responder == nil {
		r.continueDyingRescueLocked(target, source, responderIndex+1)
		return
	}
	r.appendLogLocked(fmt.Sprintf("%s is waiting for %s to use peach or wine", target.Name, responder.Name))
	r.setPendingResponseLocked(&PendingResponse{
		ID:             fmt.Sprintf("pending-%d", time.Now().UnixNano()),
		Kind:           "rescue",
		SourceID:       targetIDOrEmpty(source),
		TargetID:       responder.ID,
		EffectTargetID: target.ID,
		RespondWith:    "rescue",
		NegateCount:    responderIndex,
	})
}

// finishDefeatLocked 统一处理角色未被救回时的死亡结算。
func (r *Room) finishDefeatLocked(source, target *Player) {
	if r.Game == nil || target == nil || r.Game.WinnerID != "" {
		return
	}
	if source != nil {
		r.Game.WinnerID = source.ID
		r.appendLogLocked(fmt.Sprintf("%s won the game", source.Name))
		if r.Store != nil {
			_ = r.Store.FinishMatch(r.Game.ID, source.ID, source.HeroID)
		}
	} else {
		r.appendLogLocked(fmt.Sprintf("%s was defeated", target.Name))
	}
	r.Game.Phase = PhaseOver
	r.pushEventLocked("game_over", map[string]string{
		"winner_id": r.Game.WinnerID,
	})
}

func (r *Room) alivePlayersLocked() []*Player {
	players := make([]*Player, 0, len(r.Players))
	for _, player := range r.Players {
		if player != nil && player.HP > 0 {
			players = append(players, player)
		}
	}
	return players
}

func (r *Room) hasJudgmentCardLocked(player *Player, name string) bool {
	if player == nil {
		return false
	}
	for _, card := range player.Judgment {
		if card.Name == name {
			return true
		}
	}
	return false
}

func (r *Room) discardCardLocked(card Card) {
	r.Game.DiscardPile = append(r.Game.DiscardPile, card)
}

func takeDiscardByIDLocked(room *Room, cardID string) bool {
	for idx, card := range room.Game.DiscardPile {
		if card.ID == cardID {
			room.Game.DiscardPile = append(room.Game.DiscardPile[:idx], room.Game.DiscardPile[idx+1:]...)
			return true
		}
	}
	return false
}

func (r *Room) removeCardFromHandLocked(player *Player, cardID string) (Card, error) {
	for idx, card := range player.Hand {
		if card.ID == cardID {
			player.Hand = append(player.Hand[:idx], player.Hand[idx+1:]...)
			return card, nil
		}
	}
	return Card{}, errors.New("card not found in hand")
}

func (r *Room) removeCardByIndexLocked(player *Player, idx int) Card {
	card := player.Hand[idx]
	player.Hand = append(player.Hand[:idx], player.Hand[idx+1:]...)
	return card
}

func (r *Room) hasRemovableTargetLocked(target *Player, targetZone string, targetCard string) bool {
	if target == nil {
		return false
	}
	if targetZone == "" || targetZone == "hand" {
		if len(target.Hand) > 0 {
			return true
		}
		if targetZone == "" {
			return target.Equipment.Weapon != nil || target.Equipment.Armor != nil || target.Equipment.HorsePlus != nil || target.Equipment.HorseMinus != nil
		}
		return false
	}
	return r.findEquipmentBySlotLocked(target, targetZone) != nil
}

func (r *Room) removeTargetCardLocked(target *Player, targetZone string, targetCard string, keep bool) (Card, bool) {
	if target == nil {
		return Card{}, false
	}
	if targetZone == "" || targetZone == "hand" {
		if len(target.Hand) == 0 {
			return Card{}, false
		}
		var card Card
		if targetCard != "" {
			var err error
			card, err = r.removeCardFromHandLocked(target, targetCard)
			if err != nil {
				return Card{}, false
			}
		} else {
			card = r.takeRandomHandCardLocked(target)
		}
		if !keep {
			r.discardCardLocked(card)
		}
		return card, true
	}
	cardPtr := r.findEquipmentBySlotLocked(target, targetZone)
	if cardPtr == nil {
		return Card{}, false
	}
	card := *cardPtr
	r.clearEquipmentSlotLocked(target, targetZone)
	if !keep {
		r.discardCardLocked(card)
	}
	return card, true
}

func (r *Room) findEquipmentBySlotLocked(player *Player, slot string) *Card {
	if player == nil {
		return nil
	}
	switch slot {
	case EquipSlotWeapon:
		return player.Equipment.Weapon
	case EquipSlotArmor:
		return player.Equipment.Armor
	case EquipSlotHorsePlus:
		return player.Equipment.HorsePlus
	case EquipSlotHorseMinus:
		return player.Equipment.HorseMinus
	default:
		return nil
	}
}

func (r *Room) clearEquipmentSlotLocked(player *Player, slot string) {
	if player == nil {
		return
	}
	switch slot {
	case EquipSlotWeapon:
		player.Equipment.Weapon = nil
	case EquipSlotArmor:
		player.Equipment.Armor = nil
	case EquipSlotHorsePlus:
		player.Equipment.HorsePlus = nil
	case EquipSlotHorseMinus:
		player.Equipment.HorseMinus = nil
	}
}

func (r *Room) discardRandomHandCardLocked(player *Player) Card {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	idx := rng.Intn(len(player.Hand))
	card := r.removeCardByIndexLocked(player, idx)
	r.discardCardLocked(card)
	return card
}

func (r *Room) takeRandomHandCardLocked(player *Player) Card {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	idx := rng.Intn(len(player.Hand))
	return r.removeCardByIndexLocked(player, idx)
}

func (r *Room) otherPlayersInOrderLocked(sourceID string) []*Player {
	source := r.findPlayerLocked(sourceID)
	ordered := make([]*Player, 0, len(r.Players)-1)
	if source == nil {
		return ordered
	}

	for offset := 1; offset < len(r.Players); offset++ {
		seat := ((source.Seat - 1 + offset) % len(r.Players)) + 1
		for _, player := range r.Players {
			if player != nil && player.Seat == seat && player.ID != sourceID {
				ordered = append(ordered, player)
			}
		}
	}
	return ordered
}

func (r *Room) canAttackLocked(attacker, target *Player) bool {
	return r.distanceBetweenLocked(attacker, target) <= r.attackRangeLocked(attacker)
}

func (r *Room) attackRangeLocked(attacker *Player) int {
	attackRange := 1
	if attacker != nil && attacker.Equipment.Weapon != nil {
		attackRange += attacker.Equipment.Weapon.Range
	}
	return attackRange
}

func (r *Room) distanceBetweenLocked(attacker, target *Player) int {
	distance := 1
	if attacker != nil && attacker.Equipment.HorseMinus != nil {
		distance--
	}
	if target != nil && target.Equipment.HorsePlus != nil {
		distance++
	}
	if distance < 1 {
		distance = 1
	}
	return distance
}

func (r *Room) consumeSlashLocked(player *Player, allowWeaponTransform bool) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardSlash); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}

	if hasSkill(player, SkillLongdan) {
		if _, idx := findCardByName(player.Hand, CardDodge); idx >= 0 {
			converted := r.removeCardByIndexLocked(player, idx)
			converted.Name = CardSlash
			return converted, true
		}
	}

	if allowWeaponTransform && player.Equipment.Weapon != nil && player.Equipment.Weapon.Name == CardZhangba && len(player.Hand) >= 2 {
		first := r.removeCardByIndexLocked(player, 0)
		second := r.removeCardByIndexLocked(player, 0)
		r.discardCardLocked(first)
		r.discardCardLocked(second)
		return Card{
			ID:    fmt.Sprintf("virtual-zhangba-%d", time.Now().UnixNano()),
			Name:  CardSlash,
			Type:  CardTypeBasic,
			Suit:  SuitSpade,
			Color: ColorBlack,
		}, true
	}

	return Card{}, false
}

// consumePeachForDyingLocked 鍙湪婵掓鏁戞彺娴佺▼閲屾秷鑰楁銆?
func (r *Room) consumePeachForDyingLocked(player *Player) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardPeach); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}
	return Card{}, false
}

// consumeNegateLocked 浠庢墜鐗岄噷鍙栧嚭涓€寮犳棤鎳堝彲鍑汇€?
func (r *Room) consumeNegateLocked(player *Player) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardNegate); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}
	return Card{}, false
}

// resolveNegateChainLocked 瀹炵幇鏃犳噲鍙嚮杩為攣锛涜繑鍥?true 琛ㄧず鍘熼敠鍥婅鎶垫秷銆?// resolveNegateChainLocked 按锦囊的实际受影响角色确定首个响应者，再依次轮流连锁无懈。
func (r *Room) resolveNegateChainLocked(source, target *Player, trick Card) bool {
	if trick.Type != CardTypeTrick || source == nil {
		return false
	}

	current := target
	if current == nil || current.ID == source.ID {
		current = r.findOpponentLocked(source.ID)
	}
	negated := false

	for depth := 0; depth < 8 && current != nil; depth++ {
		negate, ok := r.consumeNegateLocked(current)
		if !ok {
			break
		}
		r.discardCardLocked(negate)
		negated = !negated
		r.appendLogLocked(fmt.Sprintf("%s used wuxie to respond to %s", current.Name, trick.Name))
		current = r.findOpponentLocked(current.ID)
	}

	return negated
}

func (r *Room) consumeDodgeLocked(player *Player, sourceCard *Card) (Card, bool) {
	_ = sourceCard
	if _, idx := findCardByName(player.Hand, CardDodge); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}

	if hasSkill(player, SkillQingguo) {
		for idx, card := range player.Hand {
			if card.Color == ColorBlack {
				converted := r.removeCardByIndexLocked(player, idx)
				converted.Name = CardDodge
				r.appendLogLocked(fmt.Sprintf("%s used qingguo to treat a black card as shan", player.Name))
				return converted, true
			}
		}
	}

	if hasSkill(player, SkillLongdan) {
		if _, idx := findCardByName(player.Hand, CardSlash); idx >= 0 {
			converted := r.removeCardByIndexLocked(player, idx)
			converted.Name = CardDodge
			return converted, true
		}
	}

	if hasSkill(player, SkillHujia) {
		if dodge, ok := r.consumeHujiaAssistLocked(player); ok {
			return dodge, true
		}
	}

	// Bagua performs a judge by revealing the top card. A red result counts as dodge.
	if player.Equipment.Armor != nil && player.Equipment.Armor.Name == CardBagua {
		judge, ok := drawOneLocked(r)
		if ok {
			r.discardCardLocked(judge)
			if judge.Color == ColorRed {
				r.appendLogLocked(fmt.Sprintf("%s triggered bagua and judged red", player.Name))
				return Card{
					ID:    fmt.Sprintf("virtual-bagua-%d", time.Now().UnixNano()),
					Name:  CardDodge,
					Type:  CardTypeBasic,
					Suit:  judge.Suit,
					Rank:  judge.Rank,
					Color: judge.Color,
				}, true
			}
			r.appendLogLocked(fmt.Sprintf("%s triggered bagua but judged black", player.Name))
		}
	}

	return Card{}, false
}

// consumeHujiaAssistLocked 鍏佽鍏朵粬榄忓娍鍔涜鑹叉浛鏇规搷鎵撳嚭闂€?
func (r *Room) consumeHujiaAssistLocked(caocao *Player) (Card, bool) {
	for _, player := range r.Players {
		if player == nil || player.ID == caocao.ID || player.Faction != FactionWei {
			continue
		}
		if dodge, ok := r.consumeDodgeLockedWithoutHujiaLocked(player); ok {
			r.appendLogLocked(fmt.Sprintf("%s responded with hujia for %s", player.Name, caocao.Name))
			return dodge, true
		}
	}
	return Card{}, false
}

func (r *Room) consumeDodgeLockedWithoutHujiaLocked(player *Player) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardDodge); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}
	if hasSkill(player, SkillQingguo) {
		for idx, card := range player.Hand {
			if card.Color == ColorBlack {
				converted := r.removeCardByIndexLocked(player, idx)
				converted.Name = CardDodge
				return converted, true
			}
		}
	}
	if hasSkill(player, SkillLongdan) {
		if _, idx := findCardByName(player.Hand, CardSlash); idx >= 0 {
			converted := r.removeCardByIndexLocked(player, idx)
			converted.Name = CardDodge
			return converted, true
		}
	}
	return Card{}, false
}

func (r *Room) applyActiveCardConversionLocked(player *Player, card *Card, treatAs string) error {
	if card == nil || treatAs == "" {
		return nil
	}

	switch treatAs {
	case CardSlash:
		if card.Name == CardSlash {
			return nil
		}
		if hasSkill(player, SkillLongdan) && card.Name == CardDodge {
			card.Name = CardSlash
			card.Type = CardTypeBasic
			r.appendLogLocked(fmt.Sprintf("%s used longdan to treat shan as sha", player.Name))
			return nil
		}
		if hasSkill(player, SkillWusheng) && card.Color == ColorRed && card.Type != CardTypeEquip {
			card.Name = CardSlash
			card.Type = CardTypeBasic
			r.appendLogLocked(fmt.Sprintf("%s used wusheng to treat a red card as sha", player.Name))
			return nil
		}
		return errors.New("selected card cannot be treated as slash")
	default:
		return errors.New("unsupported active card conversion")
	}
}

// consumeWineForDyingLocked 会在濒死救援时消耗一张【酒】。
func (r *Room) consumeWineForDyingLocked(player *Player) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardWine); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}
	return Card{}, false
}

// consumeSlashDamageBonusLocked 会在下一张【杀】结算前结清【酒】带来的伤害加成。
func (r *Room) consumeSlashDamageBonusLocked(player *Player) int {
	if player != nil && player.Flags.WineActive {
		player.Flags.WineActive = false
		return 2
	}
	return 1
}

// pendingTimeoutLocked 根据当前响应者是否真的有可用牌，决定等待 10 秒还是快速跳过 2 秒。
func (r *Room) pendingTimeoutLocked(pending *PendingResponse) time.Duration {
	if pending == nil {
		return 10 * time.Second
	}
	if r.canRespondToPendingLocked(pending) {
		return 10 * time.Second
	}
	return 2 * time.Second
}

// canRespondToPendingLocked 判断当前响应者是否具备可打出的响应牌或可触发的防具效果。
func (r *Room) canRespondToPendingLocked(pending *PendingResponse) bool {
	if pending == nil {
		return false
	}
	player := r.findPlayerLocked(pending.TargetID)
	if player == nil {
		return false
	}

	switch pending.Kind {
	case "rescue":
		return hasCardByName(player.Hand, CardPeach) || hasCardByName(player.Hand, CardWine)
	}

	switch pending.RespondWith {
	case CardNegate:
		return hasCardByName(player.Hand, CardNegate)
	case CardSlash:
		if hasCardByName(player.Hand, CardSlash) {
			return true
		}
		if hasSkill(player, SkillLongdan) && hasCardByName(player.Hand, CardDodge) {
			return true
		}
		if hasSkill(player, SkillWusheng) {
			for _, card := range player.Hand {
				if card.Color == ColorRed && card.Type != CardTypeEquip {
					return true
				}
			}
		}
	case CardDodge:
		if hasCardByName(player.Hand, CardDodge) {
			return true
		}
		if hasSkill(player, SkillQingguo) {
			for _, card := range player.Hand {
				if card.Color == ColorBlack {
					return true
				}
			}
		}
		if hasSkill(player, SkillLongdan) && hasCardByName(player.Hand, CardSlash) {
			return true
		}
		if hasSkill(player, SkillHujia) && r.canHujiaAssistLocked(player) {
			return true
		}
		if player.Equipment.Armor != nil && player.Equipment.Armor.Name == CardBagua {
			return true
		}
	}
	return false
}

func hasCardByName(cards []Card, name string) bool {
	_, idx := findCardByName(cards, name)
	return idx >= 0
}

func (r *Room) canHujiaAssistLocked(caocao *Player) bool {
	for _, player := range r.Players {
		if player == nil || player.ID == caocao.ID || player.Faction != FactionWei {
			continue
		}
		if _, ok := r.consumeDodgeLockedWithoutHujiaProbe(player); ok {
			return true
		}
	}
	return false
}

func (r *Room) consumeDodgeLockedWithoutHujiaProbe(player *Player) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardDodge); idx >= 0 {
		return player.Hand[idx], true
	}
	if hasSkill(player, SkillQingguo) {
		for _, card := range player.Hand {
			if card.Color == ColorBlack {
				return card, true
			}
		}
	}
	if hasSkill(player, SkillLongdan) {
		if _, idx := findCardByName(player.Hand, CardSlash); idx >= 0 {
			return player.Hand[idx], true
		}
	}
	return Card{}, false
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func findCardByName(cards []Card, name string) (Card, int) {
	for idx, card := range cards {
		if card.Name == name {
			return card, idx
		}
	}
	return Card{}, -1
}
