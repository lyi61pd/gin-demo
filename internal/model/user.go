package model

import (
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	gorm.Model
	Username string `gorm:"type:varchar(50);unique_index;not null" json:"username"`
	Email    string `gorm:"type:varchar(100);unique_index;not null" json:"email"`
	Password string `gorm:"type:varchar(255);not null" json:"-"`
	Fullname string `gorm:"type:varchar(100)" json:"fullname"`
	Age      int    `gorm:"type:int" json:"age"`
	// 关联的礼品
	Gifts []Gift `gorm:"many2many:user_gifts;" json:"gifts,omitempty"`
}