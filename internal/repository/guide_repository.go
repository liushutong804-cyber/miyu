package repository

import (
	"errors"
	"fmt"
	"miyu/internal/models"

	"gorm.io/gorm"
)

type GuideRepository struct {
	db *gorm.DB
}

func NewGuideRepository(db *gorm.DB) *GuideRepository {
	return &GuideRepository{db: db}
}

// CreateSpotGuide 创建钓点攻略
func (r *GuideRepository) CreateSpotGuide(guide *models.SpotGuide) error {
	if err := r.db.Create(guide).Error; err != nil {
		return fmt.Errorf("failed to create spot guide: %w", err)
	}
	return nil
}

// GetGuideByID 根据ID获取攻略
func (r *GuideRepository) GetGuideByID(id uint) (*models.SpotGuide, error) {
	var guide models.SpotGuide
	if err := r.db.Preload("Spot").First(&guide, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get guide by id: %w", err)
	}
	return &guide, nil
}

// GetGuideBySpotID 根据钓点ID获取攻略
func (r *GuideRepository) GetGuideBySpotID(spotID uint) (*models.SpotGuide, error) {
	var guide models.SpotGuide
	if err := r.db.Where("spot_id = ?", spotID).
		Preload("Spot").First(&guide).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get guide by spot id: %w", err)
	}
	return &guide, nil
}

// UpdateSpotGuide 更新钓点攻略
func (r *GuideRepository) UpdateSpotGuide(guide *models.SpotGuide) error {
	if err := r.db.Save(guide).Error; err != nil {
		return fmt.Errorf("failed to update spot guide: %w", err)
	}
	return nil
}

// DeleteSpotGuide 删除钓点攻略
func (r *GuideRepository) DeleteSpotGuide(id uint) error {
	if err := r.db.Delete(&models.SpotGuide{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete spot guide: %w", err)
	}
	return nil
}

// GetGuidesByGenerationSource 根据生成来源获取攻略
func (r *GuideRepository) GetGuidesByGenerationSource(source models.GenerationSource, limit, offset int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Where("generation_source = ?", source).
		Preload("Spot").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get guides by source: %w", err)
	}
	return guides, nil
}

// GetUnreviewedGuides 获取未审核的攻略
func (r *GuideRepository) GetUnreviewedGuides(limit, offset int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Where("reviewed = ?", false).
		Preload("Spot").
		Order("created_at ASC").
		Offset(offset).Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get unreviewed guides: %w", err)
	}
	return guides, nil
}

// GetReviewedGuides 获取已审核的攻略
func (r *GuideRepository) GetReviewedGuides(limit, offset int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Where("reviewed = ?", true).
		Preload("Spot").
		Order("reviewed_at DESC").
		Offset(offset).Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get reviewed guides: %w", err)
	}
	return guides, nil
}

// ReviewGuide 审核攻略
func (r *GuideRepository) ReviewGuide(guideID uint, reviewerID uint, approved bool) error {
	updates := map[string]interface{}{
		"reviewed":    approved,
		"reviewed_by": reviewerID,
		"reviewed_at": gorm.Expr("EXTRACT(EPOCH FROM NOW())"),
	}
	
	if err := r.db.Model(&models.SpotGuide{}).Where("id = ?", guideID).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to review guide: %w", err)
	}
	return nil
}

// SearchGuides 搜索攻略
func (r *GuideRepository) SearchGuides(keyword string, spotType models.SpotType, limit, offset int) ([]models.SpotGuide, int64, error) {
	var guides []models.SpotGuide
	var total int64
	
	query := r.db.Model(&models.SpotGuide{}).Where("reviewed = ?", true)
	
	if keyword != "" {
		query = query.Joins("LEFT JOIN spots ON spot_guides.spot_id = spots.id").
			Where("spots.name ILIKE ? OR position_advice ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	
	if spotType != "" {
		query = query.Joins("LEFT JOIN spots ON spot_guides.spot_id = spots.id").
			Where("spots.spot_type = ?", spotType)
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count guides: %w", err)
	}
	
	// 获取分页数据
	if err := query.Preload("Spot").
		Order("spot_guides.created_at DESC").
		Offset(offset).Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to search guides: %w", err)
	}
	
	return guides, total, nil
}

// GetGuidesByRodLength 根据竿长获取攻略
func (r *GuideRepository) GetGuidesByRodLength(rodLength string, limit int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Where("rod_length = ? AND reviewed = ?", rodLength, true).
		Preload("Spot").
		Order("created_at DESC").
		Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get guides by rod length: %w", err)
	}
	return guides, nil
}

// GetGuidesByBaitType 根据饵料类型获取攻略
func (r *GuideRepository) GetGuidesByBaitType(baitType string, limit int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Where("bait_recipes::text ILIKE ? AND reviewed = ?", "%"+baitType+"%", true).
		Preload("Spot").
		Order("created_at DESC").
		Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get guides by bait type: %w", err)
	}
	return guides, nil
}

// GetPopularGuides 获取热门攻略（根据关联钓点的浏览量）
func (r *GuideRepository) GetPopularGuides(limit int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Joins("LEFT JOIN spots ON spot_guides.spot_id = spots.id").
		Where("spot_guides.reviewed = ?", true).
		Preload("Spot").
		Order("spots.view_count DESC, spots.rating DESC").
		Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get popular guides: %w", err)
	}
	return guides, nil
}

// GetRecentGuides 获取最新攻略
func (r *GuideRepository) GetRecentGuides(limit int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Where("reviewed = ?", true).
		Preload("Spot").
		Order("created_at DESC").
		Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get recent guides: %w", err)
	}
	return guides, nil
}

// GetGuidesByCityCode 根据城市代码获取攻略
func (r *GuideRepository) GetGuidesByCityCode(cityCode string, limit, offset int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	if err := r.db.Joins("LEFT JOIN spots ON spot_guides.spot_id = spots.id").
		Where("spots.city_code = ? AND spot_guides.reviewed = ?", cityCode, true).
		Preload("Spot").
		Order("spot_guides.created_at DESC").
		Offset(offset).Limit(limit).
		Find(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get guides by city: %w", err)
	}
	return guides, nil
}

// BatchUpdateGuides 批量更新攻略
func (r *GuideRepository) BatchUpdateGuides(guides []models.SpotGuide) error {
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		for _, guide := range guides {
			if err := tx.Save(&guide).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to batch update guides: %w", err)
	}
	return nil
}

// GetGuideStats 获取攻略统计信息
func (r *GuideRepository) GetGuideStats() (*GuideStats, error) {
	var stats GuideStats
	
	// 总攻略数
	if err := r.db.Model(&models.SpotGuide{}).Count(&stats.TotalGuides).Error; err != nil {
		return nil, fmt.Errorf("failed to count total guides: %w", err)
	}
	
	// 已审核攻略数
	if err := r.db.Model(&models.SpotGuide{}).Where("reviewed = ?", true).Count(&stats.ReviewedGuides).Error; err != nil {
		return nil, fmt.Errorf("failed to count reviewed guides: %w", err)
	}
	
	// 待审核攻略数
	if err := r.db.Model(&models.SpotGuide{}).Where("reviewed = ?", false).Count(&stats.PendingGuides).Error; err != nil {
		return nil, fmt.Errorf("failed to count pending guides: %w", err)
	}
	
	// 按生成来源统计
	if err := r.db.Model(&models.SpotGuide{}).
		Select("generation_source, COUNT(*) as count").
		Group("generation_source").
		Scan(&stats.BySource).Error; err != nil {
		return nil, fmt.Errorf("failed to count by source: %w", err)
	}
	
	// 有攻略的钓点数
	if err := r.db.Model(&models.SpotGuide{}).
		Distinct("spot_id").Count(&stats.SpotsWithGuides).Error; err != nil {
		return nil, fmt.Errorf("failed to count spots with guides: %w", err)
	}
	
	return &stats, nil
}

// GetGuidesNeedingUpdate 获取需要更新的攻略（AI生成且较老的）
func (r *GuideRepository) GetGuidesNeedingUpdate(daysSinceUpdate int, limit int) ([]models.SpotGuide, error) {
	var guides []models.SpotGuide
	
	query := `
		SELECT * FROM spot_guides 
		WHERE generation_source = 'AI' 
		AND reviewed = true 
		AND updated_at < NOW() - INTERVAL '%d days'
		ORDER BY updated_at ASC 
		LIMIT ?
	`
	
	if err := r.db.Raw(fmt.Sprintf(query, daysSinceUpdate), limit).Scan(&guides).Error; err != nil {
		return nil, fmt.Errorf("failed to get guides needing update: %w", err)
	}
	
	// 预加载关联的钓点信息
	if len(guides) > 0 {
		var guideIDs []uint
		for _, guide := range guides {
			guideIDs = append(guideIDs, guide.ID)
		}
		
		if err := r.db.Preload("Spot").Where("id IN ?", guideIDs).Find(&guides).Error; err != nil {
			return nil, fmt.Errorf("failed to preload spots for guides: %w", err)
		}
	}
	
	return guides, nil
}

// IsGuideExistsForSpot 检查钓点是否已有攻略
func (r *GuideRepository) IsGuideExistsForSpot(spotID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&models.SpotGuide{}).Where("spot_id = ?", spotID).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check guide existence: %w", err)
	}
	return count > 0, nil
}

// GuideStats 攻略统计信息
type GuideStats struct {
	TotalGuides     int64                 `json:"total_guides"`
	ReviewedGuides  int64                 `json:"reviewed_guides"`
	PendingGuides   int64                 `json:"pending_guides"`
	SpotsWithGuides int64                 `json:"spots_with_guides"`
	BySource        []GuideSourceCount    `json:"by_source"`
}

type GuideSourceCount struct {
	GenerationSource models.GenerationSource `json:"generation_source"`
	Count           int64                    `json:"count"`
}