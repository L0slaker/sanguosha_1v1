package game

import (
	"sync"

	"github.com/gorilla/websocket"
)

const (
	RoomWaiting = "waiting"
	RoomPlaying = "playing"

	PhaseStart   = "start"
	PhaseDraw    = "draw"
	PhasePlay    = "play"
	PhaseDiscard = "discard"
	PhaseOver    = "over"

	SuitSpade   = "spade"
	SuitHeart   = "heart"
	SuitClub    = "club"
	SuitDiamond = "diamond"

	ColorRed   = "red"
	ColorBlack = "black"

	CardTypeBasic = "basic"
	CardTypeTrick = "trick"
	CardTypeEquip = "equip"

	EquipSlotWeapon     = "weapon"
	EquipSlotArmor      = "armor"
	EquipSlotHorsePlus  = "horse_plus"
	EquipSlotHorseMinus = "horse_minus"

	CardSlash        = "sha"
	CardDodge        = "shan"
	CardPeach        = "tao"
	CardDuel         = "juedou"
	CardBarbarian    = "nanman"
	CardArrowBarrage = "wanjian"
	CardExNihilo     = "wuzhong"
	CardDismantle    = "guohe"
	CardSnatch       = "shunshou"
	CardNegate       = "wuxiekeji"

	CardQinglong  = "qinglongdao"
	CardZhangba   = "zhangbashemao"
	CardRenwang   = "renwangdun"
	CardBagua     = "baguazhen"
	CardHorseRed  = "chituma"
	CardHorseBlue = "dilu"

	SkillWusheng   = "wusheng"
	SkillLongdan   = "longdan"
	SkillZhiheng   = "zhiheng"
	SkillJianxiong = "jianxiong"
	SkillRende     = "rende"
	SkillPaoxiao   = "paoxiao"
	SkillGuanxing  = "guanxing"
	SkillKongcheng = "kongcheng"
	SkillTieqi     = "tieqi"
	SkillJizhi     = "jizhi"
	SkillQicai     = "qicai"
	SkillHujia     = "hujia"
	SkillFankui    = "fankui"
	SkillGuicai    = "guicai"
	SkillYiji      = "yiji"
	SkillQingguo   = "qingguo"
	SkillLuoshen   = "luoshen"
)

type Card struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Suit      string `json:"suit"`
	Rank      int    `json:"rank"`
	Color     string `json:"color"`
	Type      string `json:"type"`
	EquipSlot string `json:"equip_slot,omitempty"`
	Range     int    `json:"range,omitempty"`
}

type Equipment struct {
	Weapon     *Card `json:"weapon,omitempty"`
	Armor      *Card `json:"armor,omitempty"`
	HorsePlus  *Card `json:"horse_plus,omitempty"`
	HorseMinus *Card `json:"horse_minus,omitempty"`
}

type PlayerFlags struct {
	ZhihengUsed bool `json:"zhiheng_used"`
	SlashUsed   int  `json:"slash_used"`
	RendeGiven  int  `json:"rende_given"`
	RendeHealed bool `json:"rende_healed"`
}

type Player struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	HeroID    string          `json:"hero_id"`
	Faction   string          `json:"faction"`
	Seat      int             `json:"seat"`
	HP        int             `json:"hp"`
	MaxHP     int             `json:"max_hp"`
	Hand      []Card          `json:"-"`
	Equipment Equipment       `json:"equipment"`
	Flags     PlayerFlags     `json:"flags"`
	Skills    []Skill         `json:"-"`
	Conn      *websocket.Conn `json:"-"`
	IsOnline  bool            `json:"is_online"`
}

type Room struct {
	mu          sync.RWMutex
	ID          string
	Players     [2]*Player
	Status      string
	Game        *Game
	Broadcaster *Broadcaster
}

type Game struct {
	Deck        []Card
	DiscardPile []Card
	CurrentTurn string
	Phase       string
	WinnerID    string
	Logs        []string
}

type EventContext struct {
	Name      string
	Player    *Player
	Source    *Player
	Target    *Player
	Card      *Card
	Amount    int
	Cancelled bool
	Data      map[string]interface{}
}

type Skill interface {
	Name() string
	CanTrigger(*EventContext) bool
	Trigger(*Room, *EventContext)
}

type wsEnvelope struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type wsAction struct {
	Action   string   `json:"action"`
	CardID   string   `json:"card_id"`
	CardIDs  []string `json:"card_ids"`
	TargetID string   `json:"target_id"`
}

type playerSnapshot struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	HeroID    string      `json:"hero_id"`
	Faction   string      `json:"faction"`
	Seat      int         `json:"seat"`
	HP        int         `json:"hp"`
	MaxHP     int         `json:"max_hp"`
	HandCount int         `json:"hand_count"`
	IsOnline  bool        `json:"is_online"`
	Equipment Equipment   `json:"equipment"`
	Flags     PlayerFlags `json:"flags"`
	Skills    []string    `json:"skills"`
}

type statePayload struct {
	RoomID      string          `json:"room_id"`
	RoomStatus  string          `json:"room_status"`
	Self        playerSnapshot  `json:"self"`
	Opponent    *playerSnapshot `json:"opponent,omitempty"`
	Hand        []Card          `json:"hand"`
	CurrentTurn string          `json:"current_turn"`
	Phase       string          `json:"phase"`
	DeckCount   int             `json:"deck_count"`
	DiscardPile int             `json:"discard_pile"`
	Logs        []string        `json:"logs"`
	WinnerID    string          `json:"winner_id,omitempty"`
}
