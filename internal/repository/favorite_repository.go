package repository

import (
	"fmt"
	"miyu/internal/models"

	"gorm.io/gorm"
)

type FavoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository(db *gorm.DB) *FavoriteRepository {
	return &FavoriteRepository{db: db}
}

// AddFavorite 添加收藏
func (r *FavoriteRepository) AddFavorite(userID, spotID uint) error {
	// 检查是否已经收藏
	var count int64
	if err := r.db.Model(&models.UserFavorite{}).
		Where("user_id = ? AND spot_id = ?", userID, spotID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check favorite existence: %w", err)
	}
	
	if count > 0 {
		return fmt.Errorf("spot already in favorites")
	}
	
	// 添加收藏
	favorite := &models.UserFavorite{
		UserID: userID,
		SpotID: spotID,
	}
	
	if err := r.db.Create(favorite).Error; err != nil {
		return fmt.Errorf("failed to add favorite: %w", err)
	}
	
	return nil
}

// RemoveFavorite 移除收藏
func (r *FavoriteRepository) RemoveFavorite(userID, spotID uint) error {
	result := r.db.Where("user_id = ? AND spot_id = ?", userID, spotID).
		Delete(&models.UserFavorite{})
	
	if result.Error != nil {
		return fmt.Errorf("failed to remove favorite: %w", result.Error)
	}
	
	if result.RowsAffected == 0 {
		return fmt.Errorf("favorite not found")
	}
	
	return nil
}

// GetUserFavorites 获取用户收藏列表
func (r *FavoriteRepository) GetUserFavorites(userID uint, limit, offset int) ([]models.UserFavorite, error) {
	var favorites []models.UserFavorite
	if err := r.db.Where("user_id = ?", userID).
		Preload("Spot").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&favorites).Error; err != nil {
		return nil, fmt.Errorf("failed to get user favorites: %w", err)
	}
	return favorites, nil
}

// GetUserFavoriteSpots 获取用户收藏的钓点列表
func (r *FavoriteRepository) GetUserFavoriteSpots(userID uint, limit, offset int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Table("spots").
		Joins("INNER JOIN user_favorites ON spots.id = user_favorites.spot_id").
		Where("user_favorites.user_id = ? AND spots.status = ?", userID, "active").
		Order("user_favorites.created_at DESC").
		Offset(offset).Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get favorite spots: %w", err)
	}
	return spots, nil
}

// IsUserFavorite 检查钓点是否被用户收藏
func (r *FavoriteRepository) IsUserFavorite(userID, spotID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&models.UserFavorite{}).
		Where("user_id = ? AND spot_id = ?", userID, spotID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check favorite status: %w", err)
	}
	return count > 0, nil
}

// GetFavoriteCount 获取钓点的收藏数量
func (r *FavoriteRepository) GetFavoriteCount(spotID uint) (int64, error) {
	var count int64
	if err := r.db.Model(&models.UserFavorite{}).
		Where("spot_id = ?", spotID).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to get favorite count: %w", err)
	}
	return count, nil
}

// GetUserFavoriteCount 获取用户收藏的总数
func (r *FavoriteRepository) GetUserFavoriteCount(userID uint) (int64, error) {
	var count int64
	if err := r.db.Model(&models.UserFavorite{}).
		Where("user_id = ?", userID).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to get user favorite count: %w", err)
	}
	return count, nil
}

// GetPopularSpots 获取最受欢迎的钓点（按收藏数排序）
func (r *FavoriteRepository) GetPopularSpots(limit int) ([]PopularSpot, error) {
	var popularSpots []PopularSpot
	
	query := `
		SELECT s.*, COUNT(uf.spot_id) as favorite_count
		FROM spots s
		LEFT JOIN user_favorites uf ON s.id = uf.spot_id
		WHERE s.status = 'active'
		GROUP BY s.id
		ORDER BY favorite_count DESC, s.rating DESC
		LIMIT ?
	`
	
	if err := r.db.Raw(query, limit).Scan(&popularSpots).Error; err != nil {
		return nil, fmt.Errorf("failed to get popular spots: %w", err)
	}
	
	return popularSpots, nil
}

// GetRecentFavorites 获取最近收藏的钓点
func (r *FavoriteRepository) GetRecentFavorites(limit int) ([]models.UserFavorite, error) {
	var favorites []models.UserFavorite
	if err := r.db.Preload("User").Preload("Spot").
		Order("created_at DESC").
		Limit(limit).
		Find(&favorites).Error; err != nil {
		return nil, fmt.Errorf("failed to get recent favorites: %w", err)
	}
	return favorites, nil
}

// GetFavoritesByCity 根据城市获取收藏的钓点
func (r *FavoriteRepository) GetFavoritesByCity(userID uint, cityCode string, limit, offset int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Table("spots").
		Joins("INNER JOIN user_favorites ON spots.id = user_favorites.spot_id").
		Where("user_favorites.user_id = ? AND spots.city_code = ? AND spots.status = ?", 
			userID, cityCode, "active").
		Order("user_favorites.created_at DESC").
		Offset(offset).Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get favorites by city: %w", err)
	}
	return spots, nil
}

// GetFavoritesBySpotType 根据钓点类型获取收藏
func (r *FavoriteRepository) GetFavoritesBySpotType(userID uint, spotType models.SpotType, limit, offset int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Table("spots").
		Joins("INNER JOIN user_favorites ON spots.id = user_favorites.spot_id").
		Where("user_favorites.user_id = ? AND spots.spot_type = ? AND spots.status = ?", 
			userID, spotType, "active").
		Order("user_favorites.created_at DESC").
		Offset(offset).Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get favorites by spot type: %w", err)
	}
	return spots, nil
}

// BatchRemoveFavorites 批量移除收藏
func (r *FavoriteRepository) BatchRemoveFavorites(userID uint, spotIDs []uint) error {
	if len(spotIDs) == 0 {
		return fmt.Errorf("no spot IDs provided")
	}
	
	result := r.db.Where("user_id = ? AND spot_id IN ?", userID, spotIDs).
		Delete(&models.UserFavorite{})
	
	if result.Error != nil {
		return fmt.Errorf("failed to batch remove favorites: %w", result.Error)
	}
	
	return nil
}

// GetFavoriteStats 获取收藏统计信息
func (r *FavoriteRepository) GetFavoriteStats() (*FavoriteStats, error) {
	var stats FavoriteStats
	
	// 总收藏数
	if err := r.db.Model(&models.UserFavorite{}).Count(&stats.TotalFavorites).Error; err != nil {
		return nil, fmt.Errorf("failed to count total favorites: %w", err)
	}
	
	// 有收藏的用户数
	if err := r.db.Model(&models.UserFavorite{}).
		Distinct("user_id").Count(&stats.UsersWithFavorites).Error; err != nil {
		return nil, fmt.Errorf("failed to count users with favorites: %w", err)
	}
	
	// 被收藏的钓点数
	if err := r.db.Model(&models.UserFavorite{}).
		Distinct("spot_id").Count(&stats.FavoritedSpots).Error; err != nil {
		return nil, fmt.Errorf("failed to count favorited spots: %w", err)
	}
	
	// 平均每用户收藏数
	if stats.UsersWithFavorites > 0 {
		stats.AvgFavoritesPerUser = float64(stats.TotalFavorites) / float64(stats.UsersWithFavorites)
	}
	
	return &stats, nil
}

// GetUserFavoritesByDateRange 根据日期范围获取用户收藏
func (r *FavoriteRepository) GetUserFavoritesByDateRange(userID uint, startDate, endDate string, limit, offset int) ([]models.UserFavorite, error) {
	var favorites []models.UserFavorite
	if err := r.db.Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, startDate, endDate).
		Preload("Spot").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&favorites).Error; err != nil {
		return nil, fmt.Errorf("failed to get favorites by date range: %w", err)
	}
	return favorites, nil
}

// GetSpotFans 获取收藏某钓点的用户列表
func (r *FavoriteRepository) GetSpotFans(spotID uint, limit, offset int) ([]models.User, error) {
	var users []models.User
	if err := r.db.Table("users").
		Joins("INNER JOIN user_favorites ON users.id = user_favorites.user_id").
		Where("user_favorites.spot_id = ? AND users.is_active = ?", spotID, true).
		Order("user_favorites.created_at DESC").
		Offset(offset).Limit(limit).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get spot fans: %w", err)
	}
	return users, nil
}

// SearchFavoriteSpots 搜索用户收藏的钓点
func (r *FavoriteRepository) SearchFavoriteSpots(userID uint, keyword string, limit, offset int) ([]models.Spot, error) {
	var spots []models.Spot
	
	query := r.db.Table("spots").
		Joins("INNER JOIN user_favorites ON spots.id = user_favorites.spot_id").
		Where("user_favorites.user_id = ? AND spots.status = ?", userID, "active")
	
	if keyword != "" {
		query = query.Where("spots.name ILIKE ? OR spots.address ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	
	if err := query.Order("user_favorites.created_at DESC").
		Offset(offset).Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to search favorite spots: %w", err)
	}
	
	return spots, nil
}

// GetMutualFavorites 获取两个用户的共同收藏
func (r *FavoriteRepository) GetMutualFavorites(userID1, userID2 uint, limit int) ([]models.Spot, error) {
	var spots []models.Spot
	
	query := `
		SELECT DISTINCT s.* FROM spots s
		INNER JOIN user_favorites uf1 ON s.id = uf1.spot_id
		INNER JOIN user_favorites uf2 ON s.id = uf2.spot_id
		WHERE uf1.user_id = ? AND uf2.user_id = ? AND s.status = 'active'
		ORDER BY s.rating DESC
		LIMIT ?
	`
	
	if err := r.db.Raw(query, userID1, userID2, limit).Scan(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get mutual favorites: %w", err)
	}
	
	return spots, nil
}

// PopularSpot 热门钓点结构
type PopularSpot struct {
	models.Spot
	FavoriteCount int64 `json:"favorite_count"`
}

// FavoriteStats 收藏统计信息
type FavoriteStats struct {
	TotalFavorites        int64   `json:"total_favorites"`
	UsersWithFavorites    int64   `json:"users_with_favorites"`
	FavoritedSpots        int64   `json:"favorited_spots"`
	AvgFavoritesPerUser   float64 `json:"avg_favorites_per_user"`
}