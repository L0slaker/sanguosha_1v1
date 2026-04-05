package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/go-sql-driver/mysql"

	"sanguosha/internal/dao"
	"sanguosha/internal/game"
)

type Config struct {
	Server ServerConfig `json:"server"`
	MySQL  MySQLConfig  `json:"mysql"`
}

type ServerConfig struct {
	Addr string `json:"addr"`
}

type MySQLConfig struct {
	Enabled  bool   `json:"enabled"`
	DSN      string `json:"dsn"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

func LoadConfig() (Config, error) {
	path := filepath.Join("config", "config.json")
	content, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config file failed: %w", err)
	}

	cfg := defaultConfig()
	if err := json.Unmarshal(content, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config file failed: %w", err)
	}
	if cfg.Server.Addr == "" {
		cfg.Server.Addr = ":8080"
	}
	if cfg.MySQL.Port == 0 {
		cfg.MySQL.Port = 3306
	}
	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		Server: ServerConfig{Addr: ":8080"},
		MySQL:  MySQLConfig{Enabled: false, Port: 3306},
	}
}

func (c Config) OpenDB() (*sql.DB, error) {
	if !c.MySQL.Enabled {
		return nil, fmt.Errorf("mysql must be enabled because heroes are loaded from database at startup")
	}

	dsn := c.MySQL.DSN
	if dsn == "" && c.MySQL.Host != "" && c.MySQL.User != "" && c.MySQL.Database != "" {
		dsn = dao.BuildMySQLDSN(c.MySQL.Host, c.MySQL.Port, c.MySQL.User, c.MySQL.Password, c.MySQL.Database)
	}
	if dsn == "" {
		return nil, fmt.Errorf("mysql is enabled but no DSN or host/user/database config was provided")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql failed: %w", err)
	}
	return db, nil
}

func LoadHeroesIntoMemory(db *sql.DB) error {
	heroDAO := dao.NewHeroDAO(db)
	profiles, err := heroDAO.ListHeroes()
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		return fmt.Errorf("heroes table is empty")
	}
	game.SetHeroProfiles(profiles)
	return nil
}
