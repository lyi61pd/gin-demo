package user

import (
	"errors"

	"github.com/gin-demo/internal/model"
	"gorm.io/gorm"
)

// Service 用户服务接口
type Service struct {
	db *gorm.DB
}

// NewService 创建用户服务实例
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Create 创建用户
func (s *Service) Create(user *model.User) error {
	// 检查用户名是否已存在
	var existingUser model.User
	if err := s.db.Where("username = ?", user.Username).First(&existingUser).Error; err == nil {
		return errors.New("username already exists")
	}

	// 创建用户
	if err := s.db.Create(user).Error; err != nil {
		return err
	}

	return nil
}

// GetByID 根据ID获取用户
func (s *Service) GetByID(id uint) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (s *Service) GetByUsername(username string) (*model.User, error) {
	var user model.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetAll 获取所有用户
func (s *Service) GetAll() ([]model.User, error) {
	var users []model.User
	if err := s.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// Update 更新用户信息
func (s *Service) Update(user *model.User) error {
	if err := s.db.Save(user).Error; err != nil {
		return err
	}
	return nil
}

// Delete 删除用户
func (s *Service) Delete(id uint) error {
	if err := s.db.Delete(&model.User{}, id).Error; err != nil {
		return err
	}
	return nil
}

// GetUserGifts 获取用户关联的礼品
func (s *Service) GetUserGifts(id uint) ([]model.Gift, error) {
	var user model.User
	// Preload 加载关联的礼品
	if err := s.db.Preload("Gifts").First(&user, id).Error; err != nil {
		return nil, err
	}
	return user.Gifts, nil
}

// AssignGift 给用户分配礼品
func (s *Service) AssignGift(userID, giftID uint) error {
	// 检查用户是否存在
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("user not found")
	}

	// 检查礼品是否存在
	var gift model.Gift
	if err := s.db.First(&gift, giftID).Error; err != nil {
		return errors.New("gift not found")
	}

	// 建立关联
	if err := s.db.Model(&user).Association("Gifts").Append(&gift); err != nil {
		return err
	}

	return nil
}