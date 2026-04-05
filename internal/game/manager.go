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
	store    MatchStore
}

// NewManager 初始化房间容器、持久化存储和 WebSocket 升级器。
func NewManager(store MatchStore) *Manager {
	if store == nil {
		store = NewNoopMatchStore()
	}
	return &Manager{
		rooms: make(map[string]*Room),
		store: store,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// CreateRoom 创建新房间，初始状态为 waiting。
func (m *Manager) CreateRoom() *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	room := &Room{
		ID:          uuid.NewString(),
		Status:      RoomWaiting,
		Broadcaster: NewBroadcaster(),
		Store:       m.store,
	}
	m.rooms[room.ID] = room
	return room
}

// JoinRoom 把玩家加入房间；当两人都加入后进入选将阶段。
func (m *Manager) JoinRoom(roomID, name string) (*Player, *Room, error) {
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
			player := &Player{
				ID:       uuid.NewString(),
				Name:     name,
				Seat:     idx + 1,
				HP:       4,
				MaxHP:    4,
				IsOnline: false,
			}
			room.Players[idx] = player
			if room.Players[0] != nil && room.Players[1] != nil && room.Status == RoomWaiting {
				prepareHeroSelectionLocked(room)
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
