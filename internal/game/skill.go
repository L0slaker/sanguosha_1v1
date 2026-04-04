package game

import "fmt"

type emptySkill struct{ skillName string }

// Name 返回一个只依赖主流程判断的技能标识。
func (s emptySkill) Name() string { return s.skillName }

// CanTrigger 返回 false，因为这些技能由房间主流程直接判定。
func (s emptySkill) CanTrigger(*EventContext) bool { return false }

// Trigger 留空，因为这些技能不走事件触发。
func (s emptySkill) Trigger(*Room, *EventContext) {}

type wushengSkill struct{}

// Name 返回武圣技能标识。
func (s wushengSkill) Name() string { return SkillWusheng }

// CanTrigger 始终返回 false，因为武圣在出牌转换逻辑里直接判断。
func (s wushengSkill) CanTrigger(*EventContext) bool { return false }

// Trigger 留空，因为武圣不走事件触发流程。
func (s wushengSkill) Trigger(*Room, *EventContext) {}

type longdanSkill struct{}

// Name 返回龙胆技能标识。
func (s longdanSkill) Name() string { return SkillLongdan }

// CanTrigger 始终返回 false，因为龙胆在打出/响应牌时直接转换。
func (s longdanSkill) CanTrigger(*EventContext) bool { return false }

// Trigger 留空，因为龙胆不走事件触发流程。
func (s longdanSkill) Trigger(*Room, *EventContext) {}

type zhihengSkill struct{}

// Name 返回制衡技能标识。
func (s zhihengSkill) Name() string { return SkillZhiheng }

// CanTrigger 始终返回 false，因为制衡通过客户端显式发送指令发动。
func (s zhihengSkill) CanTrigger(*EventContext) bool { return false }

// Trigger 留空，因为制衡在房间 action 中直接处理。
func (s zhihengSkill) Trigger(*Room, *EventContext) {}

type jianxiongSkill struct{}

// Name 返回奸雄技能标识。
func (s jianxiongSkill) Name() string { return SkillJianxiong }

// CanTrigger 判断当前事件是否满足“受到伤害后获得伤害牌”的条件。
func (s jianxiongSkill) CanTrigger(ctx *EventContext) bool {
	return ctx != nil && ctx.Name == "after_damage" && ctx.Target != nil && hasSkill(ctx.Target, SkillJianxiong) && ctx.Card != nil
}

// Trigger 在伤害结算结束后，把伤害牌从弃牌堆拿回目标手里。
func (s jianxiongSkill) Trigger(room *Room, ctx *EventContext) {
	if ctx == nil || ctx.Target == nil || ctx.Card == nil {
		return
	}

	// Jianxiong pulls the damage card back out of the discard pile after damage resolves.
	if takeDiscardByIDLocked(room, ctx.Card.ID) {
		ctx.Target.Hand = append(ctx.Target.Hand, *ctx.Card)
		room.appendLogLocked(fmt.Sprintf("%s triggered jianxiong and obtained %s", ctx.Target.Name, ctx.Card.Name))
	}
}

// buildSkills 按武将 ID 组装技能列表。
func buildSkills(heroID string) []Skill {
	profile := getHeroProfile(heroID)
	skills := make([]Skill, 0, len(profile.Skills))
	for _, skillName := range profile.Skills {
		switch skillName {
		case SkillWusheng:
			skills = append(skills, wushengSkill{})
		case SkillLongdan:
			skills = append(skills, longdanSkill{})
		case SkillZhiheng:
			skills = append(skills, zhihengSkill{})
		case SkillJianxiong:
			skills = append(skills, jianxiongSkill{})
		default:
			skills = append(skills, emptySkill{skillName: skillName})
		}
	}
	return skills
}

// hasSkill 判断一个玩家是否拥有某个技能。
func hasSkill(player *Player, skillName string) bool {
	if player == nil {
		return false
	}
	for _, skill := range player.Skills {
		if skill.Name() == skillName {
			return true
		}
	}
	return false
}

// emitEventLocked 把事件分发给相关玩家的技能逐个检测并执行。
func (r *Room) emitEventLocked(ctx *EventContext) {
	if ctx == nil {
		return
	}

	players := []*Player{}
	if ctx.Player != nil {
		players = append(players, ctx.Player)
	}
	if ctx.Target != nil && ctx.Target != ctx.Player {
		players = append(players, ctx.Target)
	}
	if ctx.Source != nil && ctx.Source != ctx.Player && ctx.Source != ctx.Target {
		players = append(players, ctx.Source)
	}

	for _, player := range players {
		for _, skill := range player.Skills {
			if skill.CanTrigger(ctx) {
				skill.Trigger(r, ctx)
			}
		}
	}
}
