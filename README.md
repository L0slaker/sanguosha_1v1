# Sanguosha 1v1 Demo

## Project Structure

```text
.
├── cmd/server/main.go          # entrypoint
├── internal/game              # room, player, card, trick, skill, equipment, turn flow
├── internal/server            # Gin router and HTTP/WebSocket handlers
├── web/static                 # static demo page
├── go.mod
├── go.sum
└── README.md
```

## Modules

- `internal/server`
  - `server.go`: Gin initialization, static file service, route registration
  - `handlers.go`: `POST /room/create`, `POST /room/join`
  - `ws.go`: `GET /ws`
- `internal/game`
  - `manager.go`: in-memory room manager, WebSocket upgrade
  - `room.go`: room lifecycle, action dispatch, connection read loop
  - `game.go`: game start, trick resolution, skills, equipment, distance, damage flow
  - `deck.go`: simplified 52-card deck and shuffle
  - `skill.go`: skill interface and hero skill registration
  - `state.go`: state payload assembly and broadcast
  - `types.go`: room/player/game/card data structures

## Run

```bash
go run ./cmd/server
```

Open `http://localhost:8080`.

## Config

The server now reads database and listen settings from `config/config.json`.

Example:

```json
{
  "server": {
    "addr": ":8080"
  },
  "mysql": {
    "enabled": false,
    "dsn": "",
    "host": "127.0.0.1",
    "port": 3306,
    "user": "root",
    "password": "",
    "database": "sanguosha"
  }
}
```

Set `mysql.enabled` to `true` and fill either `dsn` or `host/user/password/database`.

## Supported Features

- Room create / join / WebSocket reconnect
- Turn flow: start -> draw -> play -> discard
- Basic cards: sha / shan / tao
- Trick cards: duel, barbarian, arrow barrage, ex nihilo, dismantle, snatch
- Hero skills: guanyu, zhaoyun, sunquan, caocao
- Equipment: qinglong blade, zhangba spear, renwang shield, bagua, horses
