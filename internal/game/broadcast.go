package game

import "github.com/gorilla/websocket"

type Broadcaster struct{}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{}
}

func (b *Broadcaster) Send(conn *websocket.Conn, messageType string, payload interface{}) error {
	if conn == nil {
		return nil
	}
	return conn.WriteJSON(wsEnvelope{
		Type: messageType,
		Data: payload,
	})
}
