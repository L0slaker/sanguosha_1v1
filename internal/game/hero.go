package game

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// HeroProfile stores hero base stats and display metadata loaded from persistence.
type HeroProfile struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Faction     string   `json:"faction"`
	MaxHP       int      `json:"max_hp"`
	Skills      []string `json:"skills,omitempty"`
	SkillNames  []string `json:"skill_names"`
	Description string   `json:"description"`
}

const (
	FactionShu = "shu"
	FactionWei = "wei"
	FactionWu  = "wu"
)

var (
	heroProfilesMu sync.RWMutex
	heroProfiles   = map[string]HeroProfile{}
)

var SkillNameToCode = map[string]string{
	"\u4ec1\u5fb7": SkillRende,
	"\u5486\u54ee": SkillPaoxiao,
	"\u89c2\u661f": SkillGuanxing,
	"\u7a7a\u57ce": SkillKongcheng,
	"\u6b66\u5723": SkillWusheng,
	"\u9f99\u80c6": SkillLongdan,
	"\u94c1\u9a91": SkillTieqi,
	"\u96c6\u667a": SkillJizhi,
	"\u5947\u624d": SkillQicai,
	"\u5978\u96c4": SkillJianxiong,
	"\u62a4\u9a7e": SkillHujia,
	"\u53cd\u9988": SkillFankui,
	"\u9b3c\u624d": SkillGuicai,
	"\u9057\u8ba1": SkillYiji,
	"\u503e\u56fd": SkillQingguo,
	"\u6d1b\u795e": SkillLuoshen,
	"\u5236\u8861": SkillZhiheng,
}

func SplitSkillNames(raw string) []string {
	replacer := strings.NewReplacer("/", "\u3001", ",", "\u3001", "\uff0c", "\u3001", " ", "")
	normalized := replacer.Replace(strings.TrimSpace(raw))
	parts := strings.Split(normalized, "\u3001")
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		names = append(names, part)
	}
	return names
}

func SkillCodesFromNames(skillNames []string) ([]string, error) {
	codes := make([]string, 0, len(skillNames))
	for _, skillName := range skillNames {
		code, ok := SkillNameToCode[skillName]
		if !ok {
			return nil, fmt.Errorf("unsupported skill name %q", skillName)
		}
		codes = append(codes, code)
	}
	return codes, nil
}

func SetHeroProfiles(profiles []HeroProfile) {
	loaded := make(map[string]HeroProfile, len(profiles))
	for _, profile := range profiles {
		loaded[profile.ID] = profile
	}
	heroProfilesMu.Lock()
	heroProfiles = loaded
	heroProfilesMu.Unlock()
}

func allHeroIDs() []string {
	heroProfilesMu.RLock()
	defer heroProfilesMu.RUnlock()

	ids := make([]string, 0, len(heroProfiles))
	for id := range heroProfiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func AllHeroProfiles() []HeroProfile {
	heroProfilesMu.RLock()
	defer heroProfilesMu.RUnlock()

	ids := make([]string, 0, len(heroProfiles))
	for id := range heroProfiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	profiles := make([]HeroProfile, 0, len(ids))
	for _, id := range ids {
		profiles = append(profiles, heroProfiles[id])
	}
	return profiles
}

func (h HeroProfile) SkillSummary() string {
	return strings.Join(h.SkillNames, "\u3001")
}

func getHeroProfile(heroID string) HeroProfile {
	heroProfilesMu.RLock()
	defer heroProfilesMu.RUnlock()

	if profile, ok := heroProfiles[heroID]; ok {
		return profile
	}
	return HeroProfile{
		ID:          heroID,
		Name:        heroID,
		Faction:     "",
		MaxHP:       4,
		Skills:      nil,
		SkillNames:  nil,
		Description: "",
	}
}
