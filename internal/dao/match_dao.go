package dao

import (
	"database/sql"
	"errors"
	"fmt"

	"sanguosha/internal/game"
)

type MatchDAO struct {
	db *sql.DB
}

func NewMatchDAO(db *sql.DB) (*MatchDAO, error) {
	dao := &MatchDAO{db: db}
	if err := dao.ensureSchema(); err != nil {
		return nil, err
	}
	return dao, nil
}

func (d *MatchDAO) ensureSchema() error {
	if d.db == nil {
		return errors.New("mysql db is nil")
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS matches (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			room_id VARCHAR(64) NOT NULL,
			player1_id VARCHAR(64) NOT NULL,
			player1_name VARCHAR(64) NOT NULL,
			player1_hero VARCHAR(64) NOT NULL,
			player2_id VARCHAR(64) NOT NULL,
			player2_name VARCHAR(64) NOT NULL,
			player2_hero VARCHAR(64) NOT NULL,
			winner_id VARCHAR(64) DEFAULT '',
			winner_hero VARCHAR(64) DEFAULT '',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			finished_at TIMESTAMP NULL DEFAULT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS match_logs (
			id BIGINT PRIMARY KEY AUTO_INCREMENT,
			match_id BIGINT NOT NULL,
			seq INT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_match_logs_match_seq (match_id, seq)
		)`,
		`CREATE TABLE IF NOT EXISTS heroes (
			id VARCHAR(64) PRIMARY KEY,
			name VARCHAR(64) NOT NULL,
			faction VARCHAR(16) NOT NULL,
			max_hp INT NOT NULL,
			skills VARCHAR(255) NOT NULL,
			description TEXT NOT NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`,
	}
	for _, stmt := range stmts {
		if _, err := d.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (d *MatchDAO) CreateMatch(roomID string, players []game.MatchPlayerInfo) (int64, error) {
	if len(players) != 2 {
		return 0, errors.New("match requires exactly 2 players")
	}
	result, err := d.db.Exec(
		`INSERT INTO matches (room_id, player1_id, player1_name, player1_hero, player2_id, player2_name, player2_hero)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		roomID,
		players[0].PlayerID, players[0].Name, players[0].HeroID,
		players[1].PlayerID, players[1].Name, players[1].HeroID,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (d *MatchDAO) AppendLog(matchID int64, seq int, content string) error {
	if matchID == 0 {
		return nil
	}
	_, err := d.db.Exec(`INSERT INTO match_logs (match_id, seq, content) VALUES (?, ?, ?)`, matchID, seq, content)
	return err
}

func (d *MatchDAO) FinishMatch(matchID int64, winnerID string, winnerHero string) error {
	if matchID == 0 {
		return nil
	}
	_, err := d.db.Exec(
		`UPDATE matches SET winner_id = ?, winner_hero = ?, finished_at = CURRENT_TIMESTAMP WHERE id = ?`,
		winnerID, winnerHero, matchID,
	)
	return err
}

func BuildMySQLDSN(host string, port int, user, password, database string) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, database)
}

func (d *MatchDAO) ListMatches(limit int) ([]game.MatchSummary, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := d.db.Query(`SELECT id, room_id, player1_name, player1_hero, player2_name, player2_hero, winner_id, winner_hero, created_at, COALESCE(finished_at, created_at) FROM matches ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]game.MatchSummary, 0, limit)
	for rows.Next() {
		var item game.MatchSummary
		if err := rows.Scan(&item.ID, &item.RoomID, &item.Player1Name, &item.Player1Hero, &item.Player2Name, &item.Player2Hero, &item.WinnerID, &item.WinnerHero, &item.CreatedAt, &item.FinishedAt); err != nil {
			return nil, err
		}
		matches = append(matches, item)
	}
	return matches, rows.Err()
}

func (d *MatchDAO) ListMatchLogs(matchID int64) ([]game.MatchLog, error) {
	rows, err := d.db.Query(`SELECT seq, content, created_at FROM match_logs WHERE match_id = ? ORDER BY seq ASC`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]game.MatchLog, 0, 32)
	for rows.Next() {
		var item game.MatchLog
		if err := rows.Scan(&item.Seq, &item.Content, &item.Created); err != nil {
			return nil, err
		}
		logs = append(logs, item)
	}
	return logs, rows.Err()
}
