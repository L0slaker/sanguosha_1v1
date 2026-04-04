package game

import (
	"errors"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Manager struct {
	mu       sync.RWMutex
	rooms    map[string]*Room
	upgrader websocket.Upgrader
}

// NewManager 初始化房间容器和 WebSocket 升级器。
func NewManager() *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// CreateRoom 分配房间 ID，并注册到全局房间表中。
func (m *Manager) CreateRoom() *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	room := &Room{
		ID:          uuid.NewString(),
		Status:      RoomWaiting,
		Broadcaster: NewBroadcaster(),
	}
	m.rooms[room.ID] = room
	return room
}

// JoinRoom 把玩家加入房间；如果两人到齐则立即自动开局。
func (m *Manager) JoinRoom(roomID, name, heroID string) (*Player, *Room, error) {
	m.mu.RLock()
	room, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return nil, nil, errors.New("room not found")
	}

	room.mu.Lock()
	defer room.mu.Unlock()

	for _, existing := range room.Players {
		if existing != nil && existing.Name == name {
			return nil, nil, errors.New("player name already exists in room")
		}
	}

	for idx, slot := range room.Players {
		if slot == nil {
			profile := getHeroProfile(heroID)
			player := &Player{
				ID:       uuid.NewString(),
				Name:     name,
				HeroID:   heroID,
				Faction:  profile.Faction,
				Seat:     idx + 1,
				HP:       profile.MaxHP,
				MaxHP:    profile.MaxHP,
				IsOnline: false,
			}
			room.Players[idx] = player
			if room.Players[0] != nil && room.Players[1] != nil && room.Status == RoomWaiting {
				startGameLocked(room)
			}
			return player, room, nil
		}
	}

	return nil, nil, errors.New("room is full")
}

// Connect 执行 WebSocket 升级，并启动玩家的消息读取循环。
func (m *Manager) Connect(w http.ResponseWriter, r *http.Request, roomID, playerID string) error {
	m.mu.RLock()
	room, ok := m.rooms[roomID]
	m.mu.RUnlock()
	if !ok {
		return errors.New("room not found")
	}

	conn, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}

	player, err := room.attachConnection(playerID, conn)
	if err != nil {
		_ = conn.Close()
		return err
	}

	room.pushStateToAllLocked()
	go room.readLoop(player)
	return nil
}
