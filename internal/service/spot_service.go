package service

import (
	"fmt"
	"miyu/internal/models"
	"miyu/internal/repository"
)

type SpotService struct {
	spotRepo     *repository.SpotRepository
	favoriteRepo *repository.FavoriteRepository
	catchRepo    *repository.CatchRepository
}

func NewSpotService(spotRepo *repository.SpotRepository, favoriteRepo *repository.FavoriteRepository, catchRepo *repository.CatchRepository) *SpotService {
	return &SpotService{
		spotRepo:     spotRepo,
		favoriteRepo: favoriteRepo,
		catchRepo:    catchRepo,
	}
}

// CreateSpot 创建钓点
func (s *SpotService) CreateSpot(spot *models.Spot) error {
	// 验证钓点类型
	if !models.IsValidSpotType(spot.SpotType) {
		return fmt.Errorf("invalid spot type: %s", spot.SpotType)
	}
	
	// 检查是否已存在相同位置的钓点
	exists, err := s.spotRepo.IsSpotExists(spot.Name, spot.Location.Latitude, spot.Location.Longitude)
	if err != nil {
		return fmt.Errorf("failed to check spot existence: %w", err)
	}
	if exists {
		return fmt.Errorf("spot already exists at this location")
	}
	
	// 创建钓点
	if err := s.spotRepo.CreateSpot(spot); err != nil {
		return fmt.Errorf("failed to create spot: %w", err)
	}
	
	return nil
}

// GetSpotByID 根据ID获取钓点详情
func (s *SpotService) GetSpotByID(id uint, userID *uint) (*SpotDetailResponse, error) {
	// 获取钓点信息
	spot, err := s.spotRepo.GetSpotByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get spot: %w", err)
	}
	if spot == nil {
		return nil, fmt.Errorf("spot not found")
	}
	
	// 增加浏览量
	if err := s.spotRepo.IncrementViewCount(id); err != nil {
		// 不影响主流程，只记录日志
		// TODO: 添加日志记录
	}
	
	response := &SpotDetailResponse{
		Spot: *spot,
	}
	
	// 如果有用户ID，检查收藏状态
	if userID != nil {
		isFavorite, err := s.favoriteRepo.IsUserFavorite(*userID, id)
		if err != nil {
			return nil, fmt.Errorf("failed to check favorite status: %w", err)
		}
		response.IsFavorite = isFavorite
	}
	
	// 获取收藏数
	favoriteCount, err := s.favoriteRepo.GetFavoriteCount(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get favorite count: %w", err)
	}
	response.FavoriteCount = favoriteCount
	
	// 获取最近打卡记录
	recentCatches, err := s.catchRepo.GetCatchLogsBySpotID(id, 5, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent catches: %w", err)
	}
	response.RecentCatches = recentCatches
	
	return response, nil
}

// GetNearbySpots 获取附近钓点
func (s *SpotService) GetNearbySpots(lat, lng float64, radiusKM float64, limit, offset int, userID *uint) (*SpotListResponse, error) {
	spots, err := s.spotRepo.GetNearbySpots(lat, lng, radiusKM, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get nearby spots: %w", err)
	}
	
	// 如果有用户ID，批量获取收藏状态
	var favoriteMap map[uint]bool
	if userID != nil {
		favoriteMap = make(map[uint]bool)
		for _, spot := range spots {
			isFavorite, err := s.favoriteRepo.IsUserFavorite(*userID, spot.ID)
			if err != nil {
				continue // 不影响主流程
			}
			favoriteMap[spot.ID] = isFavorite
		}
	}
	
	response := &SpotListResponse{
		Spots:        spots,
		Total:        int64(len(spots)),
		FavoriteMap:  favoriteMap,
	}
	
	return response, nil
}

// SearchSpots 搜索钓点
func (s *SpotService) SearchSpots(keyword string, spotType models.SpotType, cityCode string, limit, offset int, userID *uint) (*SpotListResponse, error) {
	spots, total, err := s.spotRepo.SearchSpots(keyword, spotType, cityCode, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search spots: %w", err)
	}
	
	// 如果有用户ID，批量获取收藏状态
	var favoriteMap map[uint]bool
	if userID != nil {
		favoriteMap = make(map[uint]bool)
		for _, spot := range spots {
			isFavorite, err := s.favoriteRepo.IsUserFavorite(*userID, spot.ID)
			if err != nil {
				continue
			}
			favoriteMap[spot.ID] = isFavorite
		}
	}
	
	response := &SpotListResponse{
		Spots:       spots,
		Total:       total,
		FavoriteMap: favoriteMap,
	}
	
	return response, nil
}

// GetPopularSpots 获取热门钓点
func (s *SpotService) GetPopularSpots(limit int, userID *uint) (*SpotListResponse, error) {
	spots, err := s.spotRepo.GetPopularSpots(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular spots: %w", err)
	}
	
	var favoriteMap map[uint]bool
	if userID != nil {
		favoriteMap = make(map[uint]bool)
		for _, spot := range spots {
			isFavorite, err := s.favoriteRepo.IsUserFavorite(*userID, spot.ID)
			if err != nil {
				continue
			}
			favoriteMap[spot.ID] = isFavorite
		}
	}
	
	response := &SpotListResponse{
		Spots:       spots,
		Total:       int64(len(spots)),
		FavoriteMap: favoriteMap,
	}
	
	return response, nil
}

// GetRecentSpots 获取最新钓点
func (s *SpotService) GetRecentSpots(limit int, userID *uint) (*SpotListResponse, error) {
	spots, err := s.spotRepo.GetRecentSpots(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent spots: %w", err)
	}
	
	var favoriteMap map[uint]bool
	if userID != nil {
		favoriteMap = make(map[uint]bool)
		for _, spot := range spots {
			isFavorite, err := s.favoriteRepo.IsUserFavorite(*userID, spot.ID)
			if err != nil {
				continue
			}
			favoriteMap[spot.ID] = isFavorite
		}
	}
	
	response := &SpotListResponse{
		Spots:       spots,
		Total:       int64(len(spots)),
		FavoriteMap: favoriteMap,
	}
	
	return response, nil
}

// UpdateSpot 更新钓点信息
func (s *SpotService) UpdateSpot(spot *models.Spot) error {
	// 验证钓点类型
	if !models.IsValidSpotType(spot.SpotType) {
		return fmt.Errorf("invalid spot type: %s", spot.SpotType)
	}
	
	if err := s.spotRepo.UpdateSpot(spot); err != nil {
		return fmt.Errorf("failed to update spot: %w", err)
	}
	
	return nil
}

// DeleteSpot 删除钓点
func (s *SpotService) DeleteSpot(id uint) error {
	if err := s.spotRepo.DeleteSpot(id); err != nil {
		return fmt.Errorf("failed to delete spot: %w", err)
	}
	return nil
}

// CreateSpotReview 创建钓点评价
func (s *SpotService) CreateSpotReview(review *models.SpotReview) error {
	// 验证评分范围
	if review.Rating < 1 || review.Rating > 5 {
		return fmt.Errorf("rating must be between 1 and 5")
	}
	
	// 创建评价（这里应该有专门的review repository，简化处理）
	if err := s.spotRepo.CreateReview(review); err != nil {
		return err
	}
	
	// 更新钓点评分
	if err := s.spotRepo.UpdateRating(review.SpotID); err != nil {
		return fmt.Errorf("failed to update spot rating: %w", err)
	}
	
	return nil
}

// GetSpotsByCity 根据城市获取钓点
func (s *SpotService) GetSpotsByCity(cityCode string, limit, offset int, userID *uint) (*SpotListResponse, error) {
	spots, err := s.spotRepo.GetSpotsByCity(cityCode, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get spots by city: %w", err)
	}
	
	var favoriteMap map[uint]bool
	if userID != nil {
		favoriteMap = make(map[uint]bool)
		for _, spot := range spots {
			isFavorite, err := s.favoriteRepo.IsUserFavorite(*userID, spot.ID)
			if err != nil {
				continue
			}
			favoriteMap[spot.ID] = isFavorite
		}
	}
	
	response := &SpotListResponse{
		Spots:       spots,
		Total:       int64(len(spots)),
		FavoriteMap: favoriteMap,
	}
	
	return response, nil
}

// GetSpotsByType 根据类型获取钓点
func (s *SpotService) GetSpotsByType(spotType models.SpotType, limit, offset int, userID *uint) (*SpotListResponse, error) {
	spots, err := s.spotRepo.GetSpotsByType(spotType, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get spots by type: %w", err)
	}
	
	var favoriteMap map[uint]bool
	if userID != nil {
		favoriteMap = make(map[uint]bool)
		for _, spot := range spots {
			isFavorite, err := s.favoriteRepo.IsUserFavorite(*userID, spot.ID)
			if err != nil {
				continue
			}
			favoriteMap[spot.ID] = isFavorite
		}
	}
	
	response := &SpotListResponse{
		Spots:       spots,
		Total:       int64(len(spots)),
		FavoriteMap: favoriteMap,
	}
	
	return response, nil
}

// GetSpotStats 获取钓点统计信息
func (s *SpotService) GetSpotStats() (*repository.SpotStats, error) {
	stats, err := s.spotRepo.GetSpotStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get spot stats: %w", err)
	}
	return stats, nil
}

// SpotDetailResponse 钓点详情响应
type SpotDetailResponse struct {
	models.Spot
	IsFavorite    bool                `json:"is_favorite"`
	FavoriteCount int64               `json:"favorite_count"`
	RecentCatches []models.CatchLog   `json:"recent_catches"`
}

// SpotListResponse 钓点列表响应
type SpotListResponse struct {
	Spots       []models.Spot   `json:"spots"`
	Total       int64           `json:"total"`
	FavoriteMap map[uint]bool   `json:"favorite_map,omitempty"`
}