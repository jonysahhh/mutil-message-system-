package repository

import (
	"context"
	"fmt"
	"reflect"

	"multi-message-system/internal/model"

	"gorm.io/gorm"
)

// PreloadHelper 预加载助手
type PreloadHelper struct {
	db *gorm.DB
}

// NewPreloadHelper 创建预加载助手
func NewPreloadHelper(db *gorm.DB) *PreloadHelper {
	return &PreloadHelper{db: db}
}

// LoadUserRoles 加载用户角色
func (p *PreloadHelper) LoadUserRoles(ctx context.Context, user *model.User) error {
	if user == nil {
		return nil
	}

	var roles []model.Role
	err := p.db.WithContext(ctx).
		Table("roles").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND roles.deleted_at IS NULL", user.ID).
		Find(&roles).Error

	if err != nil {
		return err
	}

	user.Roles = roles
	return nil
}

// LoadUsersRoles 批量加载用户角色
func (p *PreloadHelper) LoadUsersRoles(ctx context.Context, users []model.User) error {
	if len(users) == 0 {
		return nil
	}

	// 收集所有用户ID
	userIDs := make([]string, len(users))
	userMap := make(map[string]*model.User)
	for i, user := range users {
		userIDs[i] = user.ID
		userMap[user.ID] = &users[i]
	}

	// 批量查询用户角色关系
	var userRoles []struct {
		UserID string `gorm:"column:user_id"`
		model.Role
	}

	err := p.db.WithContext(ctx).
		Table("roles").
		Select("user_roles.user_id, roles.*").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id IN ? AND roles.deleted_at IS NULL", userIDs).
		Scan(&userRoles).Error

	if err != nil {
		return err
	}

	// 组织角色数据
	roleMap := make(map[string][]model.Role)
	for _, ur := range userRoles {
		roleMap[ur.UserID] = append(roleMap[ur.UserID], ur.Role)
	}

	// 分配角色给用户
	for userID, user := range userMap {
		user.Roles = roleMap[userID]
	}

	return nil
}

// LoadUserCreator 加载创建者信息
func (p *PreloadHelper) LoadUserCreator(ctx context.Context, createdBy *uint, creator **model.User) error {
	if createdBy == nil {
		return nil
	}

	var user model.User
	err := p.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", *createdBy).
		First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil // 创建者不存在，不报错
		}
		return err
	}

	*creator = &user
	return nil
}

// LoadBatchCreators 批量加载创建者信息
func (p *PreloadHelper) LoadBatchCreators(ctx context.Context, list interface{}) error {
	v := reflect.ValueOf(list)
	if v.Kind() != reflect.Slice {
		return fmt.Errorf("list must be a slice")
	}

	if v.Len() == 0 {
		return nil
	}

	// 收集所有创建者ID
	creatorIDs := make([]string, 0)
	creatorMap := make(map[string]*model.User)

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i)
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}

		// 查找CreatedBy字段
		createdByField := item.FieldByName("CreatedBy")
		if !createdByField.IsValid() || createdByField.IsNil() {
			continue
		}

		createdByValue := createdByField.Elem().Interface().(string)
		creatorIDs = append(creatorIDs, createdByValue)
	}

	if len(creatorIDs) == 0 {
		return nil
	}

	// 批量查询创建者
	var creators []model.User
	err := p.db.WithContext(ctx).
		Where("id IN ? AND deleted_at IS NULL", creatorIDs).
		Find(&creators).Error

	if err != nil {
		return err
	}

	// 建立创建者映射
	for i := range creators {
		creatorMap[creators[i].ID] = &creators[i]
	}

	// 分配创建者给项目
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i)
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}

		createdByField := item.FieldByName("CreatedBy")
		creatorField := item.FieldByName("Creator")

		if !createdByField.IsValid() || createdByField.IsNil() || !creatorField.IsValid() {
			continue
		}

		createdByValue := createdByField.Elem().Interface().(string)
		if creator, exists := creatorMap[createdByValue]; exists {
			creatorField.Set(reflect.ValueOf(creator))
		}
	}

	return nil
}

// LoadMessageRelations 加载消息关联数据
func (p *PreloadHelper) LoadMessageRelations(ctx context.Context, message *model.Message) error {
	if message == nil {
		return nil
	}

	// 加载渠道信息
	if message.ChannelID != nil {
		var channel model.Channel
		err := p.db.WithContext(ctx).
			Where("id = ? AND deleted_at IS NULL", *message.ChannelID).
			First(&channel).Error
		if err == nil {
			message.Channel = &channel
		}
	}

	// 加载模板信息
	if message.TemplateID != nil {
		var template model.Template
		err := p.db.WithContext(ctx).
			Where("id = ? AND deleted_at IS NULL", *message.TemplateID).
			First(&template).Error
		if err == nil {
			message.Template = &template
		}
	}

	// 加载路由规则信息
	if message.RoutingRuleID != nil {
		var routingRule model.RoutingRule
		err := p.db.WithContext(ctx).
			Where("id = ? AND deleted_at IS NULL", *message.RoutingRuleID).
			First(&routingRule).Error
		if err == nil {
			message.RoutingRule = &routingRule
		}
	}

	return nil
}

// LoadMessagesRelations 批量加载消息关联数据
func (p *PreloadHelper) LoadMessagesRelations(ctx context.Context, messages []model.Message) error {
	if len(messages) == 0 {
		return nil
	}

	// 收集所有关联ID
	channelIDs := make([]uint, 0)
	templateIDs := make([]uint, 0)
	routingRuleIDs := make([]uint, 0)

	for _, msg := range messages {
		if msg.ChannelID != nil {
			channelIDs = append(channelIDs, *msg.ChannelID)
		}
		if msg.TemplateID != nil {
			templateIDs = append(templateIDs, *msg.TemplateID)
		}
		if msg.RoutingRuleID != nil {
			routingRuleIDs = append(routingRuleIDs, *msg.RoutingRuleID)
		}
	}

	// 批量查询关联数据
	channelMap := make(map[uint]*model.Channel)
	templateMap := make(map[uint]*model.Template)
	routingRuleMap := make(map[uint]*model.RoutingRule)

	// 查询渠道
	if len(channelIDs) > 0 {
		var channels []model.Channel
		if err := p.db.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", channelIDs).Find(&channels).Error; err == nil {
			for i := range channels {
				channelMap[channels[i].ID] = &channels[i]
			}
		}
	}

	// 查询模板
	if len(templateIDs) > 0 {
		var templates []model.Template
		if err := p.db.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", templateIDs).Find(&templates).Error; err == nil {
			for i := range templates {
				templateMap[templates[i].ID] = &templates[i]
			}
		}
	}

	// 查询路由规则
	if len(routingRuleIDs) > 0 {
		var routingRules []model.RoutingRule
		if err := p.db.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", routingRuleIDs).Find(&routingRules).Error; err == nil {
			for i := range routingRules {
				routingRuleMap[routingRules[i].ID] = &routingRules[i]
			}
		}
	}

	// 分配关联数据
	for i := range messages {
		if messages[i].ChannelID != nil {
			if channel, exists := channelMap[*messages[i].ChannelID]; exists {
				messages[i].Channel = channel
			}
		}
		if messages[i].TemplateID != nil {
			if template, exists := templateMap[*messages[i].TemplateID]; exists {
				messages[i].Template = template
			}
		}
		if messages[i].RoutingRuleID != nil {
			if routingRule, exists := routingRuleMap[*messages[i].RoutingRuleID]; exists {
				messages[i].RoutingRule = routingRule
			}
		}
	}

	return nil
}
