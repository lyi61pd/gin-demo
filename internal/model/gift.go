package model

import (
	"gorm.io/gorm"
)

// Gift 礼品模型
type Gift struct {
	gorm.Model
	Name        string  `gorm:"type:varchar(100);not null" json:"name"`
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"type:decimal(10,2);not null" json:"price"`
	Stock       int     `gorm:"type:int;not null;default:0" json:"stock"`
	// 关联的用户
	Users []User `gorm:"many2many:user_gifts;" json:"users,omitempty"`
}