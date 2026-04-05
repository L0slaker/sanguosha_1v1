package dao

import (
	"database/sql"
	"fmt"

	"sanguosha/internal/game"
)

type HeroDAO struct {
	db *sql.DB
}

func NewHeroDAO(db *sql.DB) *HeroDAO {
	return &HeroDAO{db: db}
}

func (d *HeroDAO) ListHeroes() ([]game.HeroProfile, error) {
	rows, err := d.db.Query(`SELECT id, name, faction, max_hp, skills, description FROM heroes`)
	if err != nil {
		return nil, fmt.Errorf("query heroes failed: %w", err)
	}
	defer rows.Close()

	profiles := make([]game.HeroProfile, 0)
	for rows.Next() {
		var profile game.HeroProfile
		var skillsText string
		if err := rows.Scan(&profile.ID, &profile.Name, &profile.Faction, &profile.MaxHP, &skillsText, &profile.Description); err != nil {
			return nil, fmt.Errorf("scan hero row failed: %w", err)
		}
		profile.SkillNames = game.SplitSkillNames(skillsText)
		profile.Skills, err = game.SkillCodesFromNames(profile.SkillNames)
		if err != nil {
			return nil, fmt.Errorf("load hero %s failed: %w", profile.ID, err)
		}
		profiles = append(profiles, profile)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hero rows failed: %w", err)
	}
	return profiles, nil
}
