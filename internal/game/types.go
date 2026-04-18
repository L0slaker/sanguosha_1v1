package game

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	RoomWaiting = "waiting"
	RoomPicking = "picking"
	RoomPlaying = "playing"

	PhaseStart   = "start"
	PhaseJudge   = "judge"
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
	CardWine         = "jiu"
	CardDuel         = "juedou"
	CardBarbarian    = "nanman"
	CardArrowBarrage = "wanjian"
	CardExNihilo     = "wuzhong"
	CardDismantle    = "guohe"
	CardSnatch       = "shunshou"
	CardNegate       = "wuxiekeji"
	CardIndulgence   = "lebusishu"
	CardSupplyShort  = "bingliang"
	CardLightning    = "shandian"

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
	WineActive  bool `json:"wine_active"`
	SkipDraw    bool `json:"skip_draw"`
	SkipPlay    bool `json:"skip_play"`
}

type Player struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	HeroID    string          `json:"hero_id"`
	Faction   string          `json:"faction"`
	HeroPool  []string        `json:"hero_pool"`
	HeroReady bool            `json:"hero_ready"`
	Seat      int             `json:"seat"`
	HP        int             `json:"hp"`
	MaxHP     int             `json:"max_hp"`
	Hand      []Card          `json:"-"`
	Judgment  []Card          `json:"judgment"`
	Equipment Equipment       `json:"equipment"`
	Flags     PlayerFlags     `json:"flags"`
	Skills    []Skill         `json:"-"`
	Conn      *websocket.Conn `json:"-"`
	IsOnline  bool            `json:"is_online"`
}

type Room struct {
	mu           sync.RWMutex
	ID           string
	Players      [2]*Player
	Status       string
	Game         *Game
	Broadcaster  *Broadcaster
	Store        MatchStore
	pendingTimer *time.Timer
}

type Game struct {
	ID          int64
	Deck        []Card
	DiscardPile []Card
	CurrentTurn string
	Phase       string
	WinnerID    string
	Logs        []string
	Pending     *PendingResponse
	ResumeKind  string
	ResumeID    string
}

type MatchStore interface {
	CreateMatch(roomID string, players []MatchPlayerInfo) (int64, error)
	AppendLog(matchID int64, seq int, content string) error
	FinishMatch(matchID int64, winnerID string, winnerHero string) error
}

type MatchPlayerInfo struct {
	PlayerID string
	Name     string
	HeroID   string
	Faction  string
	Seat     int
}

type MatchSummary struct {
	ID          int64     `json:"id"`
	RoomID      string    `json:"room_id"`
	Player1Name string    `json:"player1_name"`
	Player1Hero string    `json:"player1_hero"`
	Player2Name string    `json:"player2_name"`
	Player2Hero string    `json:"player2_hero"`
	WinnerID    string    `json:"winner_id"`
	WinnerHero  string    `json:"winner_hero"`
	CreatedAt   time.Time `json:"created_at"`
	FinishedAt  time.Time `json:"finished_at"`
}

type MatchLog struct {
	Seq     int       `json:"seq"`
	Content string    `json:"content"`
	Created time.Time `json:"created_at"`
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
	Action     string   `json:"action"`
	CardID     string   `json:"card_id"`
	CardIDs    []string `json:"card_ids"`
	TargetID   string   `json:"target_id"`
	TreatAs    string   `json:"treat_as,omitempty"`
	TargetZone string   `json:"target_zone,omitempty"`
	TargetCard string   `json:"target_card,omitempty"`
}

type PendingResponse struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind"`
	SourceID       string    `json:"source_id"`
	TargetID       string    `json:"target_id"`
	EffectTargetID string    `json:"effect_target_id,omitempty"`
	Card           Card      `json:"card"`
	Damage         int       `json:"damage"`
	RespondWith    string    `json:"respond_with"`
	NegateCount    int       `json:"negate_count,omitempty"`
	ResumePlayerID string    `json:"resume_player_id,omitempty"`
	ResumeIndex    int       `json:"resume_index,omitempty"`
	TargetZone     string    `json:"target_zone,omitempty"`
	TargetCard     string    `json:"target_card,omitempty"`
	ExpiresAt      time.Time `json:"expires_at"`
	Undodgeable    bool      `json:"undodgeable,omitempty"`
}

type playerSnapshot struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	HeroID    string      `json:"hero_id"`
	Faction   string      `json:"faction"`
	HeroPool  []string    `json:"hero_pool,omitempty"`
	HeroReady bool        `json:"hero_ready"`
	Seat      int         `json:"seat"`
	HP        int         `json:"hp"`
	MaxHP     int         `json:"max_hp"`
	HandCount int         `json:"hand_count"`
	IsOnline  bool        `json:"is_online"`
	Equipment Equipment   `json:"equipment"`
	Judgment  []Card      `json:"judgment"`
	Flags     PlayerFlags `json:"flags"`
	Skills    []string    `json:"skills"`
}

type statePayload struct {
	RoomID      string           `json:"room_id"`
	RoomStatus  string           `json:"room_status"`
	Self        playerSnapshot   `json:"self"`
	Opponent    *playerSnapshot  `json:"opponent,omitempty"`
	Hand        []Card           `json:"hand"`
	CurrentTurn string           `json:"current_turn"`
	Phase       string           `json:"phase"`
	DeckCount   int              `json:"deck_count"`
	DiscardPile int              `json:"discard_pile"`
	Logs        []string         `json:"logs"`
	WinnerID    string           `json:"winner_id,omitempty"`
	Pending     *PendingResponse `json:"pending_response,omitempty"`
}
