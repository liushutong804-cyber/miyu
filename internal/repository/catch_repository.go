package repository

import (
	"errors"
	"fmt"
	"miyu/internal/models"
	"time"

	"gorm.io/gorm"
)

type CatchRepository struct {
	db *gorm.DB
}

func NewCatchRepository(db *gorm.DB) *CatchRepository {
	return &CatchRepository{db: db}
}

// CreateCatchLog 创建渔获记录
func (r *CatchRepository) CreateCatchLog(catchLog *models.CatchLog) error {
	if err := r.db.Create(catchLog).Error; err != nil {
		return fmt.Errorf("failed to create catch log: %w", err)
	}
	return nil
}

// GetCatchLogByID 根据ID获取渔获记录
func (r *CatchRepository) GetCatchLogByID(id uint) (*models.CatchLog, error) {
	var catchLog models.CatchLog
	if err := r.db.Preload("User").Preload("Spot").
		Preload("CatchComments.User").Preload("CatchLikes").
		First(&catchLog, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get catch log by id: %w", err)
	}
	return &catchLog, nil
}

// GetCatchLogsByUserID 获取用户的渔获记录
func (r *CatchRepository) GetCatchLogsByUserID(userID uint, limit, offset int) ([]models.CatchLog, error) {
	var catchLogs []models.CatchLog
	if err := r.db.Where("user_id = ?", userID).
		Preload("Spot").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&catchLogs).Error; err != nil {
		return nil, fmt.Errorf("failed to get catch logs by user id: %w", err)
	}
	return catchLogs, nil
}

// GetPublicCatchLogs 获取公开的渔获记录
func (r *CatchRepository) GetPublicCatchLogs(limit, offset int) ([]models.CatchLog, error) {
	var catchLogs []models.CatchLog
	if err := r.db.Where("is_public = ?", true).
		Preload("User").Preload("Spot").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&catchLogs).Error; err != nil {
		return nil, fmt.Errorf("failed to get public catch logs: %w", err)
	}
	return catchLogs, nil
}

// GetCatchLogsBySpotID 获取钓点的渔获记录
func (r *CatchRepository) GetCatchLogsBySpotID(spotID uint, limit, offset int) ([]models.CatchLog, error) {
	var catchLogs []models.CatchLog
	if err := r.db.Where("spot_id = ? AND is_public = ?", spotID, true).
		Preload("User").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&catchLogs).Error; err != nil {
		return nil, fmt.Errorf("failed to get catch logs by spot id: %w", err)
	}
	return catchLogs, nil
}

// UpdateCatchLog 更新渔获记录
func (r *CatchRepository) UpdateCatchLog(catchLog *models.CatchLog) error {
	if err := r.db.Save(catchLog).Error; err != nil {
		return fmt.Errorf("failed to update catch log: %w", err)
	}
	return nil
}

// DeleteCatchLog 删除渔获记录
func (r *CatchRepository) DeleteCatchLog(id uint) error {
	if err := r.db.Delete(&models.CatchLog{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete catch log: %w", err)
	}
	return nil
}

// GetCatchStatsByUserID 获取用户渔获统计
func (r *CatchRepository) GetCatchStatsByUserID(userID uint) (*UserCatchStats, error) {
	var stats UserCatchStats
	
	// 总记录数
	if err := r.db.Model(&models.CatchLog{}).Where("user_id = ?", userID).Count(&stats.TotalRecords).Error; err != nil {
		return nil, fmt.Errorf("failed to count total records: %w", err)
	}
	
	// 总鱼获数和总重量
	if err := r.db.Model(&models.CatchLog{}).Where("user_id = ?", userID).
		Select("COALESCE(SUM(fish_count), 0) as total_fish, COALESCE(SUM(fish_weight), 0) as total_weight").
		Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("failed to get catch stats: %w", err)
	}
	
	// 最佳记录（最大单条鱼重量）
	if err := r.db.Model(&models.CatchLog{}).Where("user_id = ? AND fish_weight > 0", userID).
		Order("fish_weight DESC").Limit(1).
		Select("fish_species, fish_weight").
		Scan(&stats.BestRecord).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to get best record: %w", err)
	}
	
	// 最常钓的鱼种
	var fishSpecies string
	if err := r.db.Model(&models.CatchLog{}).Where("user_id = ? AND fish_species != ''", userID).
		Group("fish_species").Order("COUNT(*) DESC").Limit(1).
		Select("fish_species").Scan(&fishSpecies).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to get favorite species: %w", err)
	}
	stats.FavoriteSpecies = fishSpecies
	
	// 活跃天数
	var activeDays int64
	if err := r.db.Model(&models.CatchLog{}).Where("user_id = ?", userID).
		Select("COUNT(DISTINCT DATE(created_at))").Scan(&activeDays).Error; err != nil {
		return nil, fmt.Errorf("failed to count active days: %w", err)
	}
	stats.ActiveDays = int(activeDays)
	
	return &stats, nil
}

// GetCatchLogsByDateRange 根据日期范围获取渔获记录
func (r *CatchRepository) GetCatchLogsByDateRange(userID uint, startDate, endDate time.Time, limit, offset int) ([]models.CatchLog, error) {
	var catchLogs []models.CatchLog
	
	query := r.db.Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, startDate, endDate)
	if err := query.Preload("Spot").Order("created_at DESC").
		Offset(offset).Limit(limit).Find(&catchLogs).Error; err != nil {
		return nil, fmt.Errorf("failed to get catch logs by date range: %w", err)
	}
	
	return catchLogs, nil
}

// GetTopCatchLogs 获取热门渔获记录
func (r *CatchRepository) GetTopCatchLogs(limit int) ([]models.CatchLog, error) {
	var catchLogs []models.CatchLog
	if err := r.db.Where("is_public = ?", true).
		Preload("User").Preload("Spot").
		Order("like_count DESC, comment_count DESC").
		Limit(limit).Find(&catchLogs).Error; err != nil {
		return nil, fmt.Errorf("failed to get top catch logs: %w", err)
	}
	return catchLogs, nil
}

// SearchCatchLogs 搜索渔获记录
func (r *CatchRepository) SearchCatchLogs(keyword string, fishSpecies string, limit, offset int) ([]models.CatchLog, int64, error) {
	var catchLogs []models.CatchLog
	var total int64
	
	query := r.db.Model(&models.CatchLog{}).Where("is_public = ?", true)
	
	if keyword != "" {
		query = query.Where("note ILIKE ?", "%"+keyword+"%")
	}
	
	if fishSpecies != "" {
		query = query.Where("fish_species = ?", fishSpecies)
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count catch logs: %w", err)
	}
	
	// 获取分页数据
	if err := query.Preload("User").Preload("Spot").
		Order("created_at DESC").
		Offset(offset).Limit(limit).Find(&catchLogs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to search catch logs: %w", err)
	}
	
	return catchLogs, total, nil
}

// CreateCatchComment 创建渔获评论
func (r *CatchRepository) CreateCatchComment(comment *models.CatchComment) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 创建评论
		if err := tx.Create(comment).Error; err != nil {
			return fmt.Errorf("failed to create comment: %w", err)
		}
		
		// 更新渔获记录的评论数
		if err := tx.Model(&models.CatchLog{}).Where("id = ?", comment.CatchLogID).
			Update("comment_count", gorm.Expr("comment_count + 1")).Error; err != nil {
			return fmt.Errorf("failed to update comment count: %w", err)
		}
		
		return nil
	})
}

// DeleteCatchComment 删除渔获评论
func (r *CatchRepository) DeleteCatchComment(commentID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 获取评论信息
		var comment models.CatchComment
		if err := tx.First(&comment, commentID).Error; err != nil {
			return fmt.Errorf("failed to find comment: %w", err)
		}
		
		// 删除评论
		if err := tx.Delete(&comment).Error; err != nil {
			return fmt.Errorf("failed to delete comment: %w", err)
		}
		
		// 更新渔获记录的评论数
		if err := tx.Model(&models.CatchLog{}).Where("id = ?", comment.CatchLogID).
			Update("comment_count", gorm.Expr("comment_count - 1")).Error; err != nil {
			return fmt.Errorf("failed to update comment count: %w", err)
		}
		
		return nil
	})
}

// LikeCatchLog 点赞渔获记录
func (r *CatchRepository) LikeCatchLog(userID, catchLogID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 检查是否已经点赞
		var count int64
		if err := tx.Model(&models.CatchLike{}).
			Where("user_id = ? AND catch_log_id = ?", userID, catchLogID).
			Count(&count).Error; err != nil {
			return fmt.Errorf("failed to check like status: %w", err)
		}
		
		if count > 0 {
			return fmt.Errorf("already liked")
		}
		
		// 创建点赞记录
		like := &models.CatchLike{
			UserID:     userID,
			CatchLogID: catchLogID,
		}
		if err := tx.Create(like).Error; err != nil {
			return fmt.Errorf("failed to create like: %w", err)
		}
		
		// 更新渔获记录的点赞数
		if err := tx.Model(&models.CatchLog{}).Where("id = ?", catchLogID).
			Update("like_count", gorm.Expr("like_count + 1")).Error; err != nil {
			return fmt.Errorf("failed to update like count: %w", err)
		}
		
		return nil
	})
}

// UnlikeCatchLog 取消点赞渔获记录
func (r *CatchRepository) UnlikeCatchLog(userID, catchLogID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除点赞记录
		result := tx.Where("user_id = ? AND catch_log_id = ?", userID, catchLogID).
			Delete(&models.CatchLike{})
		
		if result.Error != nil {
			return fmt.Errorf("failed to delete like: %w", result.Error)
		}
		
		if result.RowsAffected == 0 {
			return fmt.Errorf("like not found")
		}
		
		// 更新渔获记录的点赞数
		if err := tx.Model(&models.CatchLog{}).Where("id = ?", catchLogID).
			Update("like_count", gorm.Expr("like_count - 1")).Error; err != nil {
			return fmt.Errorf("failed to update like count: %w", err)
		}
		
		return nil
	})
}

// IsUserLikedCatchLog 检查用户是否已点赞
func (r *CatchRepository) IsUserLikedCatchLog(userID, catchLogID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&models.CatchLike{}).
		Where("user_id = ? AND catch_log_id = ?", userID, catchLogID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check like status: %w", err)
	}
	return count > 0, nil
}

// GetCatchComments 获取渔获评论
func (r *CatchRepository) GetCatchComments(catchLogID uint, limit, offset int) ([]models.CatchComment, error) {
	var comments []models.CatchComment
	if err := r.db.Where("catch_log_id = ? AND reply_to_id IS NULL", catchLogID).
		Preload("User").Preload("Replies.User").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&comments).Error; err != nil {
		return nil, fmt.Errorf("failed to get catch comments: %w", err)
	}
	return comments, nil
}

// GetCatchAnalytics 获取渔获数据分析
func (r *CatchRepository) GetCatchAnalytics(userID uint, days int) (*CatchAnalytics, error) {
	var analytics CatchAnalytics
	startDate := time.Now().AddDate(0, 0, -days)
	
	// 按日期统计
	type DailyCatch struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
		Weight float64 `json:"weight"`
	}
	
	if err := r.db.Model(&models.CatchLog{}).
		Where("user_id = ? AND created_at >= ?", userID, startDate).
		Select("DATE(created_at) as date, COUNT(*) as count, COALESCE(SUM(fish_weight), 0) as weight").
		Group("DATE(created_at)").
		Order("date").
		Scan(&analytics.DailyStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get daily stats: %w", err)
	}
	
	// 按鱼种统计
	type SpeciesCount struct {
		Species string `json:"species"`
		Count   int    `json:"count"`
	}
	
	if err := r.db.Model(&models.CatchLog{}).
		Where("user_id = ? AND created_at >= ? AND fish_species != ''", userID, startDate).
		Select("fish_species as species, COUNT(*) as count").
		Group("fish_species").
		Order("count DESC").
		Limit(10).
		Scan(&analytics.SpeciesStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get species stats: %w", err)
	}
	
	return &analytics, nil
}

// UserCatchStats 用户渔获统计
type UserCatchStats struct {
	TotalRecords    int64   `json:"total_records"`
	TotalFish       int     `json:"total_fish"`
	TotalWeight     float64 `json:"total_weight"`
	FavoriteSpecies string  `json:"favorite_species"`
	ActiveDays      int     `json:"active_days"`
	BestRecord      struct {
		FishSpecies string  `json:"fish_species"`
		FishWeight  float64 `json:"fish_weight"`
	} `json:"best_record"`
}

// CatchAnalytics 渔获数据分析
type CatchAnalytics struct {
	DailyStats   []interface{} `json:"daily_stats"`
	SpeciesStats []interface{} `json:"species_stats"`
}