package model

import (
	"gorm.io/gorm"
)

// UserGift 用户礼品关联模型
type UserGift struct {
	gorm.Model
	UserID uint `gorm:"not null" json:"user_id"`
	GiftID uint `gorm:"not null" json:"gift_id"`
	// 可以添加额外的关联属性，如分配时间等
	AssignedAt string `gorm:"type:datetime" json:"assigned_at,omitempty"`
}