package repository

import (
	"github.com/GTLordLL/CutinPage/backend/internal/app/model"
	"gorm.io/gorm"
)

// UserRepo 用户数据访问
type UserRepo struct {
	DB *gorm.DB
}

// NewUserRepo 创建 UserRepo
func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{DB: db}
}

// FindByEmail 按邮箱查找用户，未找到返回 nil
func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Create 创建用户
func (r *UserRepo) Create(user *model.User) error {
	return r.DB.Create(user).Error
}

// DeleteByEmail 按邮箱删除用户（测试用）
func (r *UserRepo) DeleteByEmail(email string) error {
	return r.DB.Where("email = ?", email).Delete(&model.User{}).Error
}
