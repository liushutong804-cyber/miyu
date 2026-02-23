package repository

import (
	"errors"
	"fmt"
	"miyu/internal/models"
	"time"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser 创建用户
func (r *UserRepository) CreateUser(user *models.User) error {
	if err := r.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// GetUserByID 根据ID获取用户
func (r *UserRepository) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}

// GetUserByOpenID 根据OpenID获取用户
func (r *UserRepository) GetUserByOpenID(openid string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("openid = ?", openid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by openid: %w", err)
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func (r *UserRepository) UpdateUser(user *models.User) error {
	if err := r.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

// UpdateUserLastLogin 更新用户最后登录时间
func (r *UserRepository) UpdateUserLastLogin(userID uint) error {
	now := time.Now().Unix()
	if err := r.db.Model(&models.User{}).Where("id = ?", userID).Update("last_login_at", now).Error; err != nil {
		return fmt.Errorf("failed to update user last login: %w", err)
	}
	return nil
}

// DeleteUser 软删除用户
func (r *UserRepository) DeleteUser(id uint) error {
	if err := r.db.Delete(&models.User{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// GetUserStats 获取用户统计信息
func (r *UserRepository) GetUserStats(userID uint) (*models.UserStats, error) {
	var stats models.UserStats
	stats.UserID = userID

	// 获取总渔获数和总出钓次数
	var user models.User
	if err := r.db.Select("total_catches, total_trips").First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}
	stats.TotalCatches = user.TotalCatches
	stats.TotalTrips = user.TotalTrips

	// 获取最常去的钓点
	var favoriteSpot string
	if err := r.db.Table("catch_logs cl").
		Select("s.name").
		Joins("LEFT JOIN spots s ON cl.spot_id = s.id").
		Where("cl.user_id = ?", userID).
		Group("s.id, s.name").
		Order("COUNT(*) DESC").
		Limit(1).
		Scan(&favoriteSpot).Error; err == nil && favoriteSpot != "" {
		stats.FavoriteSpot = &favoriteSpot
	}

	// 获取最佳渔获（按重量）
	var bestCatch string
	if err := r.db.Table("catch_logs").
		Select("fish_species").
		Where("user_id = ? AND fish_weight > 0", userID).
		Order("fish_weight DESC").
		Limit(1).
		Scan(&bestCatch).Error; err == nil && bestCatch != "" {
		stats.BestCatch = &bestCatch
	}

	// 获取活跃天数（有打卡记录的天数）
	var activeDays int64
	if err := r.db.Table("catch_logs").
		Select("COUNT(DISTINCT DATE(created_at))").
		Where("user_id = ?", userID).
		Scan(&activeDays).Error; err == nil {
		stats.ActiveDays = int(activeDays)
	}

	return &stats, nil
}

// IncrementUserCatches 增加用户渔获数量
func (r *UserRepository) IncrementUserCatches(userID uint, count int) error {
	if err := r.db.Model(&models.User{}).Where("id = ?", userID).
		Update("total_catches", gorm.Expr("total_catches + ?", count)).Error; err != nil {
		return fmt.Errorf("failed to increment user catches: %w", err)
	}
	return nil
}

// IncrementUserTrips 增加用户出钓次数
func (r *UserRepository) IncrementUserTrips(userID uint, count int) error {
	if err := r.db.Model(&models.User{}).Where("id = ?", userID).
		Update("total_trips", gorm.Expr("total_trips + ?", count)).Error; err != nil {
		return fmt.Errorf("failed to increment user trips: %w", err)
	}
	return nil
}

// GetActiveUsers 获取活跃用户列表
func (r *UserRepository) GetActiveUsers(limit int) ([]models.User, error) {
	var users []models.User
	if err := r.db.Where("is_active = ? AND last_login_at IS NOT NULL", true).
		Order("last_login_at DESC").
		Limit(limit).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}
	return users, nil
}

// SearchUsers 搜索用户
func (r *UserRepository) SearchUsers(keyword string, limit, offset int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := r.db.Model(&models.User{}).Where("is_active = ?", true)
	if keyword != "" {
		query = query.Where("nickname ILIKE ?", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// 获取分页数据
	if err := query.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to search users: %w", err)
	}

	return users, total, nil
}

// GetUsersByCity 根据城市获取用户
func (r *UserRepository) GetUsersByCity(city string, limit, offset int) ([]models.User, error) {
	var users []models.User
	if err := r.db.Where("city = ? AND is_active = ?", city, true).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get users by city: %w", err)
	}
	return users, nil
}

// GetUsersByFishingLevel 根据钓鱼水平获取用户
func (r *UserRepository) GetUsersByFishingLevel(level models.FishingLevel, limit, offset int) ([]models.User, error) {
	var users []models.User
	if err := r.db.Where("fishing_level = ? AND is_active = ?", level, true).
		Order("total_catches DESC").
		Offset(offset).Limit(limit).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get users by fishing level: %w", err)
	}
	return users, nil
}

// UpdateUserFishingLevel 更新用户钓鱼水平
func (r *UserRepository) UpdateUserFishingLevel(userID uint, level models.FishingLevel) error {
	if !models.IsValidFishingLevel(level) {
		return fmt.Errorf("invalid fishing level: %s", level)
	}

	if err := r.db.Model(&models.User{}).Where("id = ?", userID).
		Update("fishing_level", level).Error; err != nil {
		return fmt.Errorf("failed to update fishing level: %w", err)
	}
	return nil
}