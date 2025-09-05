package gift

import (
	"errors"

	"github.com/gin-demo/internal/model"
	"gorm.io/gorm"
)

// Service 礼品服务接口
type Service struct {
	db *gorm.DB
}

// NewService 创建礼品服务实例
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Create 创建礼品
func (s *Service) Create(gift *model.Gift) error {
	if err := s.db.Create(gift).Error; err != nil {
		return err
	}
	return nil
}

// GetByID 根据ID获取礼品
func (s *Service) GetByID(id uint) (*model.Gift, error) {
	var gift model.Gift
	if err := s.db.First(&gift, id).Error; err != nil {
		return nil, err
	}
	return &gift, nil
}

// GetAll 获取所有礼品
func (s *Service) GetAll() ([]model.Gift, error) {
	var gifts []model.Gift
	if err := s.db.Find(&gifts).Error; err != nil {
		return nil, err
	}
	return gifts, nil
}

// Update 更新礼品信息
func (s *Service) Update(gift *model.Gift) error {
	if err := s.db.Save(gift).Error; err != nil {
		return err
	}
	return nil
}

// Delete 删除礼品
func (s *Service) Delete(id uint) error {
	if err := s.db.Delete(&model.Gift{}, id).Error; err != nil {
		return err
	}
	return nil
}

// GetGiftUsers 获取礼品关联的用户
func (s *Service) GetGiftUsers(id uint) ([]model.User, error) {
	var gift model.Gift
	// Preload 加载关联的用户
	if err := s.db.Preload("Users").First(&gift, id).Error; err != nil {
		return nil, err
	}
	return gift.Users, nil
}

// AssignUser 给礼品分配用户
func (s *Service) AssignUser(giftID, userID uint) error {
	// 检查礼品是否存在
	var gift model.Gift
	if err := s.db.First(&gift, giftID).Error; err != nil {
		return errors.New("gift not found")
	}

	// 检查用户是否存在
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("user not found")
	}

	// 建立关联
	if err := s.db.Model(&gift).Association("Users").Append(&user); err != nil {
		return err
	}

	return nil
}