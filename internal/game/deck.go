package game

import (
	"fmt"
	"math/rand"
	"time"
)

// NewDeck builds a fixed 52-card simplified Sanguosha deck.
// We keep the deck size standard, but distribute it across basic,
// trick, and equipment cards so later systems can share one pile.
func NewDeck() []Card {
	suits := []string{SuitSpade, SuitHeart, SuitClub, SuitDiamond}
	deck := make([]Card, 0, 52)
	index := 1
	for _, suit := range suits {
		for rank := 1; rank <= 13; rank++ {
			card := buildCardForRank(index, suit, rank)
			deck = append(deck, Card{
				ID:        fmt.Sprintf("card-%02d", index),
				Name:      card.Name,
				Suit:      suit,
				Rank:      rank,
				Color:     cardColor(suit),
				Type:      card.Type,
				EquipSlot: card.EquipSlot,
				Range:     card.Range,
			})
			index++
		}
	}
	return deck
}

// Shuffle uses Fisher-Yates to randomize the deck in place.
func Shuffle(deck []Card) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := len(deck) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
}

func buildCardForRank(index int, suit string, rank int) Card {
	// The mapping is deterministic so bugs are easy to reproduce during testing.
	if suit == SuitSpade && rank == 6 {
		return Card{Name: CardIndulgence, Type: CardTypeTrick}
	}
	if suit == SuitHeart && rank == 6 {
		return Card{Name: CardIndulgence, Type: CardTypeTrick}
	}
	if suit == SuitClub && rank == 6 {
		return Card{Name: CardIndulgence, Type: CardTypeTrick}
	}
	if suit == SuitSpade && rank == 10 {
		return Card{Name: CardSupplyShort, Type: CardTypeTrick}
	}
	if suit == SuitClub && rank == 4 {
		return Card{Name: CardSupplyShort, Type: CardTypeTrick}
	}
	if suit == SuitSpade && rank == 1 {
		return Card{Name: CardLightning, Type: CardTypeTrick}
	}
	if suit == SuitHeart && rank == 12 {
		return Card{Name: CardLightning, Type: CardTypeTrick}
	}
	switch {
	case rank <= 3:
		return Card{Name: CardSlash, Type: CardTypeBasic}
	case rank == 4:
		return Card{Name: CardDodge, Type: CardTypeBasic}
	case rank == 5:
		return Card{Name: CardPeach, Type: CardTypeBasic}
	case rank == 6:
		return Card{Name: CardWine, Type: CardTypeBasic}
	case rank == 7:
		return Card{Name: CardDuel, Type: CardTypeTrick}
	case rank == 8:
		return Card{Name: CardBarbarian, Type: CardTypeTrick}
	case rank == 9:
		return Card{Name: CardArrowBarrage, Type: CardTypeTrick}
	case rank == 10:
		return Card{Name: CardExNihilo, Type: CardTypeTrick}
	case rank == 11:
		return Card{Name: CardDismantle, Type: CardTypeTrick}
	case rank == 12:
		if suit == SuitHeart || suit == SuitDiamond {
			return Card{Name: CardNegate, Type: CardTypeTrick}
		}
		return Card{Name: CardSnatch, Type: CardTypeTrick}
	case rank == 13:
		return buildEquipCard(index, suit, rank)
	default:
		return buildEquipCard(index, suit, rank)
	}
}

// buildEquipCard 把高点数区间映射为装备牌，便于快速覆盖装备逻辑。
func buildEquipCard(index int, suit string, rank int) Card {
	equips := []Card{
		{Name: CardQinglong, Type: CardTypeEquip, EquipSlot: EquipSlotWeapon, Range: 2},
		{Name: CardZhangba, Type: CardTypeEquip, EquipSlot: EquipSlotWeapon, Range: 3},
		{Name: CardRenwang, Type: CardTypeEquip, EquipSlot: EquipSlotArmor},
		{Name: CardBagua, Type: CardTypeEquip, EquipSlot: EquipSlotArmor},
		{Name: CardHorseRed, Type: CardTypeEquip, EquipSlot: EquipSlotHorseMinus},
		{Name: CardHorseBlue, Type: CardTypeEquip, EquipSlot: EquipSlotHorsePlus},
	}
	return equips[(index+rank+len(suit))%len(equips)]
}

// cardColor 根据花色判断红黑色，供技能和装备效果复用。
func cardColor(suit string) string {
	switch suit {
	case SuitHeart, SuitDiamond:
		return ColorRed
	default:
		return ColorBlack
	}
}
