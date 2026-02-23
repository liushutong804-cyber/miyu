package repository

import (
	"errors"
	"fmt"
	"miyu/internal/models"

	"gorm.io/gorm"
)

type SpotRepository struct {
	db *gorm.DB
}

func NewSpotRepository(db *gorm.DB) *SpotRepository {
	return &SpotRepository{db: db}
}

// CreateSpot 创建钓点
func (r *SpotRepository) CreateSpot(spot *models.Spot) error {
	if err := r.db.Create(spot).Error; err != nil {
		return fmt.Errorf("failed to create spot: %w", err)
	}
	return nil
}

// GetSpotByID 根据ID获取钓点
func (r *SpotRepository) GetSpotByID(id uint) (*models.Spot, error) {
	var spot models.Spot
	if err := r.db.Preload("SpotGuides").Preload("SpotReviews.User").First(&spot, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get spot by id: %w", err)
	}
	return &spot, nil
}

// GetNearbySpots 根据地理位置获取附近钓点
func (r *SpotRepository) GetNearbySpots(lat, lng float64, radiusKM float64, limit, offset int) ([]models.Spot, error) {
	var spots []models.Spot
	
	// 使用PostGIS ST_DWithin函数查询附近的钓点
	// ST_DWithin(geography, geography, meters)
	query := `
		SELECT * FROM spots 
		WHERE status = 'active' 
		AND ST_DWithin(
			location::geography, 
			ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, 
			?
		)
		ORDER BY ST_Distance(
			location::geography, 
			ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography
		)
		LIMIT ? OFFSET ?
	`
	
	radiusMeters := radiusKM * 1000
	if err := r.db.Raw(query, lng, lat, radiusMeters, lng, lat, limit, offset).Scan(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get nearby spots: %w", err)
	}
	
	return spots, nil
}

// SearchSpots 搜索钓点
func (r *SpotRepository) SearchSpots(keyword string, spotType models.SpotType, cityCode string, limit, offset int) ([]models.Spot, int64, error) {
	var spots []models.Spot
	var total int64

	query := r.db.Model(&models.Spot{}).Where("status = ?", "active")
	
	if keyword != "" {
		query = query.Where("name ILIKE ? OR address ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	
	if spotType != "" {
		query = query.Where("spot_type = ?", spotType)
	}
	
	if cityCode != "" {
		query = query.Where("city_code = ?", cityCode)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count spots: %w", err)
	}

	// 获取分页数据
	if err := query.Offset(offset).Limit(limit).Find(&spots).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to search spots: %w", err)
	}

	return spots, total, nil
}

// UpdateSpot 更新钓点信息
func (r *SpotRepository) UpdateSpot(spot *models.Spot) error {
	if err := r.db.Save(spot).Error; err != nil {
		return fmt.Errorf("failed to update spot: %w", err)
	}
	return nil
}

// DeleteSpot 软删除钓点
func (r *SpotRepository) DeleteSpot(id uint) error {
	if err := r.db.Delete(&models.Spot{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete spot: %w", err)
	}
	return nil
}

// IncrementViewCount 增加钓点浏览量
func (r *SpotRepository) IncrementViewCount(spotID uint) error {
	if err := r.db.Model(&models.Spot{}).Where("id = ?", spotID).
		Update("view_count", gorm.Expr("view_count + 1")).Error; err != nil {
		return fmt.Errorf("failed to increment view count: %w", err)
	}
	return nil
}

// UpdateRating 更新钓点评分
func (r *SpotRepository) UpdateRating(spotID uint) error {
	// 计算平均评分和评价总数
	var avgRating float64
	var reviewCount int64
	
	if err := r.db.Model(&models.SpotReview{}).
		Where("spot_id = ?", spotID).
		Count(&reviewCount).Error; err != nil {
		return fmt.Errorf("failed to count reviews: %w", err)
	}
	
	if reviewCount > 0 {
		if err := r.db.Model(&models.SpotReview{}).
			Where("spot_id = ?", spotID).
			Select("AVG(rating)").
			Scan(&avgRating).Error; err != nil {
			return fmt.Errorf("failed to calculate average rating: %w", err)
		}
	}
	
	// 更新钓点的评分和评价数
	if err := r.db.Model(&models.Spot{}).Where("id = ?", spotID).
		Updates(map[string]interface{}{
			"rating":       avgRating,
			"review_count": reviewCount,
		}).Error; err != nil {
		return fmt.Errorf("failed to update spot rating: %w", err)
	}
	
	return nil
}

// GetSpotsByType 根据类型获取钓点
func (r *SpotRepository) GetSpotsByType(spotType models.SpotType, limit, offset int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Where("spot_type = ? AND status = ?", spotType, "active").
		Order("rating DESC, view_count DESC").
		Offset(offset).Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get spots by type: %w", err)
	}
	return spots, nil
}

// GetPopularSpots 获取热门钓点
func (r *SpotRepository) GetPopularSpots(limit int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Where("status = ?", "active").
		Order("view_count DESC, rating DESC").
		Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get popular spots: %w", err)
	}
	return spots, nil
}

// GetSpotsByCity 根据城市获取钓点
func (r *SpotRepository) GetSpotsByCity(cityCode string, limit, offset int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Where("city_code = ? AND status = ?", cityCode, "active").
		Order("rating DESC, view_count DESC").
		Offset(offset).Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get spots by city: %w", err)
	}
	return spots, nil
}

// GetRecentSpots 获取最新添加的钓点
func (r *SpotRepository) GetRecentSpots(limit int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Where("status = ?", "active").
		Order("created_at DESC").
		Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get recent spots: %w", err)
	}
	return spots, nil
}

// BatchUpdateSpots 批量更新钓点
func (r *SpotRepository) BatchUpdateSpots(spots []models.Spot) error {
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		for _, spot := range spots {
			if err := tx.Save(&spot).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to batch update spots: %w", err)
	}
	return nil
}

// GetSpotsWithoutGuides 获取没有攻略的钓点
func (r *SpotRepository) GetSpotsWithoutGuides(limit int) ([]models.Spot, error) {
	var spots []models.Spot
	if err := r.db.Where("status = ? AND id NOT IN (?)", "active", 
		r.db.Table("spot_guides").Select("spot_id")).
		Order("view_count DESC").
		Limit(limit).
		Find(&spots).Error; err != nil {
		return nil, fmt.Errorf("failed to get spots without guides: %w", err)
	}
	return spots, nil
}

// GetSpotStats 获取钓点统计信息
func (r *SpotRepository) GetSpotStats() (*SpotStats, error) {
	var stats SpotStats
	
	// 总钓点数
	if err := r.db.Model(&models.Spot{}).Where("status = ?", "active").Count(&stats.TotalSpots).Error; err != nil {
		return nil, fmt.Errorf("failed to count total spots: %w", err)
	}
	
	// 按类型统计
	if err := r.db.Model(&models.Spot{}).
		Select("spot_type, COUNT(*) as count").
		Where("status = ?", "active").
		Group("spot_type").
		Scan(&stats.ByType).Error; err != nil {
		return nil, fmt.Errorf("failed to count spots by type: %w", err)
	}
	
	// 按城市统计
	if err := r.db.Model(&models.Spot{}).
		Select("city_code, COUNT(*) as count").
		Where("status = ?", "active").
		Group("city_code").
		Order("count DESC").
		Limit(10).
		Scan(&stats.ByCity).Error; err != nil {
		return nil, fmt.Errorf("failed to count spots by city: %w", err)
	}
	
	return &stats, nil
}

// SpotStats 钓点统计信息
type SpotStats struct {
	TotalSpots int64                    `json:"total_spots"`
	ByType     []SpotTypeCount          `json:"by_type"`
	ByCity     []SpotCityCount          `json:"by_city"`
}

type SpotTypeCount struct {
	SpotType models.SpotType `json:"spot_type"`
	Count    int64           `json:"count"`
}

type SpotCityCount struct {
	CityCode string `json:"city_code"`
	Count    int64  `json:"count"`
}

// IsSpotExists 检查钓点是否存在
func (r *SpotRepository) IsSpotExists(name string, lat, lng float64) (bool, error) {
	var count int64
	if err := r.db.Model(&models.Spot{}).
		Where("name = ? AND ST_DWithin(location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, 100)", 
			name, lng, lat).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check spot existence: %w", err)
	}
	return count > 0, nil
}

// CreateReview 创建钓点评价
func (r *SpotRepository) CreateReview(review *models.SpotReview) error {
	if err := r.db.Create(review).Error; err != nil {
		return fmt.Errorf("failed to create review: %w", err)
	}
	return nil
}