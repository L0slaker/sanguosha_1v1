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
		player.HP = 4
		player.MaxHP = 4
		player.Hand = nil
		player.Equipment = Equipment{}
		player.Flags = PlayerFlags{}
		player.Skills = buildSkills(player.HeroID)
		drawCardsLocked(room, player, 4)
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
	r.Game.Phase = PhaseStart
	r.appendLogLocked(fmt.Sprintf("%s turn started", current.Name))
	r.Game.Phase = PhaseDraw
	drawCardsLocked(r, current, 2)
	r.appendLogLocked(fmt.Sprintf("%s drew 2 cards", current.Name))
	r.Game.Phase = PhasePlay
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

// playCardLocked is the main action entry for the current player's play phase.
func (r *Room) playCardLocked(player *Player, cardID, targetID string) error {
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

	if r.applyWushengOrLongdanLocked(player, &card) {
		card.Type = CardTypeBasic
		card.Name = CardSlash
	}

	switch card.Name {
	case CardSlash:
		if target == nil || target.ID == player.ID {
			player.Hand = append(player.Hand, card)
			return errors.New("slash requires a valid opponent target")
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
		r.resolveSlashLocked(player, target, card, 0)
	case CardPeach:
		if !r.canUsePeachLocked(player) {
			player.Hand = append(player.Hand, card)
			return errors.New("peach can only be used when wounded or in dying")
		}
		player.HP++
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s used peach and recovered 1 HP", player.Name))
	case CardDuel:
		if target == nil || target.ID == player.ID {
			player.Hand = append(player.Hand, card)
			return errors.New("duel requires a valid opponent target")
		}
		if r.resolveNegateChainLocked(player, target, card) {
			r.discardCardLocked(card)
			r.appendLogLocked(fmt.Sprintf("%s's duel was negated", player.Name))
			return nil
		}
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s used duel on %s", player.Name, target.Name))
		r.resolveDuelRecursiveLocked(target, player, card, 1)
	case CardBarbarian:
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s used barbarian invasion", player.Name))
		r.resolveAOELocked(player, card, CardSlash)
	case CardArrowBarrage:
		r.discardCardLocked(card)
		r.appendLogLocked(fmt.Sprintf("%s used arrow barrage", player.Name))
		r.resolveAOELocked(player, card, CardDodge)
	case CardExNihilo:
		if r.resolveNegateChainLocked(player, player, card) {
			r.discardCardLocked(card)
			r.appendLogLocked(fmt.Sprintf("%s's ex nihilo was negated", player.Name))
			return nil
		}
		r.discardCardLocked(card)
		drawCardsLocked(r, player, 2)
		r.appendLogLocked(fmt.Sprintf("%s used ex nihilo and drew 2 cards", player.Name))
	case CardDismantle:
		if target == nil || len(target.Hand) == 0 {
			player.Hand = append(player.Hand, card)
			return errors.New("target has no hand cards to dismantle")
		}
		if r.resolveNegateChainLocked(player, target, card) {
			r.discardCardLocked(card)
			r.appendLogLocked(fmt.Sprintf("%s's dismantle was negated", player.Name))
			return nil
		}
		r.discardCardLocked(card)
		removed := r.discardRandomHandCardLocked(target)
		r.appendLogLocked(fmt.Sprintf("%s used dismantle on %s and removed %s", player.Name, target.Name, removed.Name))
	case CardSnatch:
		if target == nil || len(target.Hand) == 0 {
			player.Hand = append(player.Hand, card)
			return errors.New("target has no hand cards to snatch")
		}
		if r.distanceBetweenLocked(player, target) != 1 {
			player.Hand = append(player.Hand, card)
			return errors.New("snatch can only target distance 1")
		}
		if r.resolveNegateChainLocked(player, target, card) {
			r.discardCardLocked(card)
			r.appendLogLocked(fmt.Sprintf("%s's snatch was negated", player.Name))
			return nil
		}
		r.discardCardLocked(card)
		stolen := r.takeRandomHandCardLocked(target)
		player.Hand = append(player.Hand, stolen)
		r.appendLogLocked(fmt.Sprintf("%s used snatch on %s and took 1 card", player.Name, target.Name))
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

// canUsePeachLocked 判断主动打出桃是否满足规则。
func (r *Room) canUsePeachLocked(player *Player) bool {
	return player != nil && player.HP < player.MaxHP
}

// canUseSlashLocked 判断当前出牌阶段还能否再主动使用杀。
func (r *Room) canUseSlashLocked(player *Player) bool {
	if player == nil {
		return false
	}
	return player.Flags.SlashUsed < 1
}

// resolveSlashLocked handles dodge, armor checks, follow-up weapon effects, and damage.
func (r *Room) resolveSlashLocked(attacker, target *Player, slash Card, depth int) {
	r.discardCardLocked(slash)
	if target.Equipment.Armor != nil && target.Equipment.Armor.Name == CardRenwang && slash.Color == ColorBlack {
		r.appendLogLocked(fmt.Sprintf("%s's renwang shield nullified a black slash", target.Name))
		return
	}

	if dodgeCard, ok := r.consumeDodgeLocked(target, &slash); ok {
		r.appendLogLocked(fmt.Sprintf("%s used slash, %s responded with %s", attacker.Name, target.Name, dodgeCard.Name))
		if attacker.Equipment.Weapon != nil && attacker.Equipment.Weapon.Name == CardQinglong && depth < 6 {
			if followUp, ok := r.consumeSlashLocked(attacker, true); ok {
				r.appendLogLocked(fmt.Sprintf("%s triggered qinglong blade for a follow-up slash", attacker.Name))
				r.resolveSlashLocked(attacker, target, followUp, depth+1)
			}
		}
		return
	}

	r.damageLocked(attacker, target, 1, &slash)
}

// resolveAOELocked processes targets in seat order, which keeps broadcast logs deterministic.
func (r *Room) resolveAOELocked(source *Player, card Card, responseName string) {
	for _, target := range r.otherPlayersInOrderLocked(source.ID) {
		if r.Game.WinnerID != "" {
			return
		}
		if r.resolveNegateChainLocked(source, target, card) {
			r.appendLogLocked(fmt.Sprintf("%s negated %s for %s", target.Name, card.Name, target.Name))
			continue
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

	if target.HP <= 0 {
		if r.tryRescueDyingLocked(target) {
			return
		}
		if source != nil {
			r.Game.WinnerID = source.ID
			r.appendLogLocked(fmt.Sprintf("%s won the game", source.Name))
		} else {
			r.appendLogLocked(fmt.Sprintf("%s was defeated", target.Name))
		}
		r.Game.Phase = PhaseOver
		r.pushEventLocked("game_over", map[string]string{
			"winner_id": r.Game.WinnerID,
		})
	}
}

// tryRescueDyingLocked 在濒死时按座位顺序自动寻找桃来救援。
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
		}
		if !rescued {
			return false
		}
	}
	return true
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

// consumePeachForDyingLocked 只在濒死救援流程里消耗桃。
func (r *Room) consumePeachForDyingLocked(player *Player) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardPeach); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}
	return Card{}, false
}

// consumeNegateLocked 从手牌里取出一张无懈可击。
func (r *Room) consumeNegateLocked(player *Player) (Card, bool) {
	if _, idx := findCardByName(player.Hand, CardNegate); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}
	return Card{}, false
}

// resolveNegateChainLocked 实现无懈可击连锁；返回 true 表示原锦囊被抵消。
func (r *Room) resolveNegateChainLocked(source, target *Player, trick Card) bool {
	if trick.Type != CardTypeTrick {
		return false
	}

	current := target
	if current == nil {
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
		r.appendLogLocked(fmt.Sprintf("%s used wuxie on %s", current.Name, trick.Name))
		current = r.findOpponentLocked(current.ID)
	}

	return negated
}

func (r *Room) consumeDodgeLocked(player *Player, sourceCard *Card) (Card, bool) {
	_ = sourceCard
	if _, idx := findCardByName(player.Hand, CardDodge); idx >= 0 {
		return r.removeCardByIndexLocked(player, idx), true
	}

	if hasSkill(player, SkillLongdan) {
		if _, idx := findCardByName(player.Hand, CardSlash); idx >= 0 {
			converted := r.removeCardByIndexLocked(player, idx)
			converted.Name = CardDodge
			return converted, true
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

func (r *Room) applyWushengOrLongdanLocked(player *Player, card *Card) bool {
	if card == nil {
		return false
	}
	if hasSkill(player, SkillLongdan) && card.Name == CardDodge {
		r.appendLogLocked(fmt.Sprintf("%s used longdan to treat shan as sha", player.Name))
		return true
	}
	if hasSkill(player, SkillWusheng) && card.Color == ColorRed && card.Type != CardTypeEquip {
		r.appendLogLocked(fmt.Sprintf("%s used wusheng to treat a red card as sha", player.Name))
		return true
	}
	return false
}

func findCardByName(cards []Card, name string) (Card, int) {
	for idx, card := range cards {
		if card.Name == name {
			return card, idx
		}
	}
	return Card{}, -1
}
