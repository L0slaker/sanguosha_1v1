package game

// HeroProfile 描述一个武将的基础资料和默认技能。
type HeroProfile struct {
	ID      string
	Name    string
	Faction string
	MaxHP   int
	Skills  []string
}

const (
	FactionShu = "shu"
	FactionWei = "wei"
	FactionWu  = "wu"
)

var heroProfiles = map[string]HeroProfile{
	"liubei":       {ID: "liubei", Name: "刘备", Faction: FactionShu, MaxHP: 4, Skills: []string{SkillRende}},
	"zhangfei":     {ID: "zhangfei", Name: "张飞", Faction: FactionShu, MaxHP: 4, Skills: []string{SkillPaoxiao}},
	"zhugeliang":   {ID: "zhugeliang", Name: "诸葛亮", Faction: FactionShu, MaxHP: 3, Skills: []string{SkillGuanxing, SkillKongcheng}},
	"guanyu":       {ID: "guanyu", Name: "关羽", Faction: FactionShu, MaxHP: 4, Skills: []string{SkillWusheng}},
	"zhaoyun":      {ID: "zhaoyun", Name: "赵云", Faction: FactionShu, MaxHP: 4, Skills: []string{SkillLongdan}},
	"machao":       {ID: "machao", Name: "马超", Faction: FactionShu, MaxHP: 4, Skills: []string{SkillTieqi}},
	"huangyueying": {ID: "huangyueying", Name: "黄月英", Faction: FactionShu, MaxHP: 3, Skills: []string{SkillJizhi, SkillQicai}},
	"caocao":       {ID: "caocao", Name: "曹操", Faction: FactionWei, MaxHP: 4, Skills: []string{SkillJianxiong, SkillHujia}},
	"simayi":       {ID: "simayi", Name: "司马懿", Faction: FactionWei, MaxHP: 3, Skills: []string{SkillFankui, SkillGuicai}},
	"guojia":       {ID: "guojia", Name: "郭嘉", Faction: FactionWei, MaxHP: 3, Skills: []string{SkillYiji}},
	"zhenji":       {ID: "zhenji", Name: "甄姬", Faction: FactionWei, MaxHP: 3, Skills: []string{SkillQingguo, SkillLuoshen}},
	"sunquan":      {ID: "sunquan", Name: "孙权", Faction: FactionWu, MaxHP: 4, Skills: []string{SkillZhiheng}},
}

// getHeroProfile 按武将 ID 获取配置；未知武将时回退为 4 血白板。
func getHeroProfile(heroID string) HeroProfile {
	if profile, ok := heroProfiles[heroID]; ok {
		return profile
	}
	return HeroProfile{
		ID:      heroID,
		Name:    heroID,
		Faction: "",
		MaxHP:   4,
		Skills:  nil,
	}
}
