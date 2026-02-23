package service

import (
	"fmt"
	"miyu/internal/models"
	"miyu/internal/repository"
)

type GuideService struct {
	guideRepo *repository.GuideRepository
	spotRepo  *repository.SpotRepository
}

func NewGuideService(guideRepo *repository.GuideRepository, spotRepo *repository.SpotRepository) *GuideService {
	return &GuideService{
		guideRepo: guideRepo,
		spotRepo:  spotRepo,
	}
}

// CreateSpotGuide 创建钓点攻略
func (s *GuideService) CreateSpotGuide(guide *models.SpotGuide) error {
	// 验证钓点是否存在
	spot, err := s.spotRepo.GetSpotByID(guide.SpotID)
	if err != nil {
		return fmt.Errorf("failed to check spot: %w", err)
	}
	if spot == nil {
		return fmt.Errorf("spot not found")
	}
	
	// 检查是否已有攻略
	existingGuide, err := s.guideRepo.GetGuideBySpotID(guide.SpotID)
	if err != nil {
		return fmt.Errorf("failed to check existing guide: %w", err)
	}
	if existingGuide != nil {
		return fmt.Errorf("guide already exists for this spot")
	}
	
	// 设置默认值
	if guide.GenerationSource == "" {
		guide.GenerationSource = models.GenerationSourceManual
	}
	
	// 创建攻略
	if err := s.guideRepo.CreateSpotGuide(guide); err != nil {
		return fmt.Errorf("failed to create guide: %w", err)
	}
	
	return nil
}

// GetGuideByID 根据ID获取攻略
func (s *GuideService) GetGuideByID(id uint) (*models.SpotGuide, error) {
	guide, err := s.guideRepo.GetGuideByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get guide: %w", err)
	}
	if guide == nil {
		return nil, fmt.Errorf("guide not found")
	}
	
	return guide, nil
}

// GetGuideBySpotID 根据钓点ID获取攻略
func (s *GuideService) GetGuideBySpotID(spotID uint) (*models.SpotGuide, error) {
	// 验证钓点是否存在
	spot, err := s.spotRepo.GetSpotByID(spotID)
	if err != nil {
		return nil, fmt.Errorf("failed to check spot: %w", err)
	}
	if spot == nil {
		return nil, fmt.Errorf("spot not found")
	}
	
	guide, err := s.guideRepo.GetGuideBySpotID(spotID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guide: %w", err)
	}
	if guide == nil {
		return nil, fmt.Errorf("guide not found for this spot")
	}
	
	return guide, nil
}

// UpdateSpotGuide 更新钓点攻略
func (s *GuideService) UpdateSpotGuide(guide *models.SpotGuide) error {
	// 验证攻略是否存在
	existingGuide, err := s.guideRepo.GetGuideByID(guide.ID)
	if err != nil {
		return fmt.Errorf("failed to check guide: %w", err)
	}
	if existingGuide == nil {
		return fmt.Errorf("guide not found")
	}
	
	if err := s.guideRepo.UpdateSpotGuide(guide); err != nil {
		return fmt.Errorf("failed to update guide: %w", err)
	}
	
	return nil
}

// DeleteSpotGuide 删除钓点攻略
func (s *GuideService) DeleteSpotGuide(id uint) error {
	// 验证攻略是否存在
	guide, err := s.guideRepo.GetGuideByID(id)
	if err != nil {
		return fmt.Errorf("failed to check guide: %w", err)
	}
	if guide == nil {
		return fmt.Errorf("guide not found")
	}
	
	if err := s.guideRepo.DeleteSpotGuide(id); err != nil {
		return fmt.Errorf("failed to delete guide: %w", err)
	}
	
	return nil
}

// GetUnreviewedGuides 获取未审核的攻略
func (s *GuideService) GetUnreviewedGuides(limit, offset int) (*GuideListResponse, error) {
	guides, err := s.guideRepo.GetUnreviewedGuides(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get unreviewed guides: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  int64(len(guides)),
	}
	
	return response, nil
}

// GetReviewedGuides 获取已审核的攻略
func (s *GuideService) GetReviewedGuides(limit, offset int) (*GuideListResponse, error) {
	guides, err := s.guideRepo.GetReviewedGuides(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewed guides: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  int64(len(guides)),
	}
	
	return response, nil
}

// ReviewGuide 审核攻略
func (s *GuideService) ReviewGuide(guideID uint, reviewerID uint, approved bool) error {
	// 验证攻略是否存在
	guide, err := s.guideRepo.GetGuideByID(guideID)
	if err != nil {
		return fmt.Errorf("failed to check guide: %w", err)
	}
	if guide == nil {
		return fmt.Errorf("guide not found")
	}
	
	if guide.Reviewed {
		return fmt.Errorf("guide already reviewed")
	}
	
	if err := s.guideRepo.ReviewGuide(guideID, reviewerID, approved); err != nil {
		return fmt.Errorf("failed to review guide: %w", err)
	}
	
	return nil
}

// SearchGuides 搜索攻略
func (s *GuideService) SearchGuides(keyword string, spotType models.SpotType, limit, offset int) (*GuideListResponse, error) {
	guides, total, err := s.guideRepo.SearchGuides(keyword, spotType, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search guides: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  total,
	}
	
	return response, nil
}

// GetPopularGuides 获取热门攻略
func (s *GuideService) GetPopularGuides(limit int) (*GuideListResponse, error) {
	guides, err := s.guideRepo.GetPopularGuides(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular guides: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  int64(len(guides)),
	}
	
	return response, nil
}

// GetRecentGuides 获取最新攻略
func (s *GuideService) GetRecentGuides(limit int) (*GuideListResponse, error) {
	guides, err := s.guideRepo.GetRecentGuides(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent guides: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  int64(len(guides)),
	}
	
	return response, nil
}

// GetGuidesByCity 根据城市获取攻略
func (s *GuideService) GetGuidesByCity(cityCode string, limit, offset int) (*GuideListResponse, error) {
	guides, err := s.guideRepo.GetGuidesByCityCode(cityCode, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get guides by city: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  int64(len(guides)),
	}
	
	return response, nil
}

// GetGuidesByRodLength 根据竿长获取攻略
func (s *GuideService) GetGuidesByRodLength(rodLength string, limit int) (*GuideListResponse, error) {
	guides, err := s.guideRepo.GetGuidesByRodLength(rodLength, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get guides by rod length: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  int64(len(guides)),
	}
	
	return response, nil
}

// GetGuidesByBaitType 根据饵料类型获取攻略
func (s *GuideService) GetGuidesByBaitType(baitType string, limit int) (*GuideListResponse, error) {
	guides, err := s.guideRepo.GetGuidesByBaitType(baitType, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get guides by bait type: %w", err)
	}
	
	response := &GuideListResponse{
		Guides: guides,
		Total:  int64(len(guides)),
	}
	
	return response, nil
}

// GenerateAIGuide 生成AI攻略
func (s *GuideService) GenerateAIGuide(spotID uint) (*models.SpotGuide, error) {
	// 获取钓点信息
	spot, err := s.spotRepo.GetSpotByID(spotID)
	if err != nil {
		return nil, fmt.Errorf("failed to get spot: %w", err)
	}
	if spot == nil {
		return nil, fmt.Errorf("spot not found")
	}
	
	// 检查是否已有攻略
	existingGuide, err := s.guideRepo.GetGuideBySpotID(spotID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing guide: %w", err)
	}
	if existingGuide != nil {
		return nil, fmt.Errorf("guide already exists for this spot")
	}
	
	// TODO: 这里应该调用AI服务生成攻略
	// 目前先创建一个基础的攻略模板
	guide := &models.SpotGuide{
		SpotID:           spotID,
		RodLength:        "4.5米",
		MainLine:         "2.0号",
		SubLine:          "1.5号",
		FloatType:        "立漂",
		HookSpec:         "5号伊势尼",
		BaitRecipes:      models.JSONObject{
			"base": "蚯蚓、玉米",
			"additives": "麝香米",
		},
		PositionAdvice:   "选择水深2-3米的位置，避开人多的地方",
		Checklist:        models.JSONArray{"鱼竿", "鱼线", "浮漂", "鱼钩", "饵料", "抄网"},
		GenerationSource: models.GenerationSourceAI,
		Reviewed:         false,
	}
	
	// 创建攻略
	if err := s.guideRepo.CreateSpotGuide(guide); err != nil {
		return nil, fmt.Errorf("failed to create AI guide: %w", err)
	}
	
	return guide, nil
}

// GetGuideStats 获取攻略统计信息
func (s *GuideService) GetGuideStats() (*repository.GuideStats, error) {
	stats, err := s.guideRepo.GetGuideStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get guide stats: %w", err)
	}
	return stats, nil
}

// GetSpotsWithoutGuides 获取没有攻略的钓点
func (s *GuideService) GetSpotsWithoutGuides(limit int) ([]models.Spot, error) {
	spots, err := s.spotRepo.GetSpotsWithoutGuides(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get spots without guides: %w", err)
	}
	return spots, nil
}

// BatchGenerateGuides 批量生成攻略
func (s *GuideService) BatchGenerateGuides(spotIDs []uint) ([]*models.SpotGuide, error) {
	var guides []*models.SpotGuide
	var errors []error
	
	for _, spotID := range spotIDs {
		guide, err := s.GenerateAIGuide(spotID)
		if err != nil {
			errors = append(errors, err)
			continue
		}
		guides = append(guides, guide)
	}
	
	if len(errors) > 0 {
		return guides, fmt.Errorf("some guides failed to generate: %v", errors)
	}
	
	return guides, nil
}

// UpdateGuidesNeedingRefresh 更新需要刷新的攻略
func (s *GuideService) UpdateGuidesNeedingRefresh(daysSinceUpdate int, limit int) error {
	guides, err := s.guideRepo.GetGuidesNeedingUpdate(daysSinceUpdate, limit)
	if err != nil {
		return fmt.Errorf("failed to get guides needing update: %w", err)
	}
	
	for _, guide := range guides {
		// TODO: 这里应该调用AI服务重新生成攻略内容
		// 现在先简单更新一下时间戳
		guide.Reviewed = false // 重新生成的攻略需要重新审核
		
		if err := s.guideRepo.UpdateSpotGuide(&guide); err != nil {
			// 不中断流程，只记录错误
			continue
		}
	}
	
	return nil
}

// GuideListResponse 攻略列表响应
type GuideListResponse struct {
	Guides []models.SpotGuide `json:"guides"`
	Total  int64              `json:"total"`
}

// GuideDetailResponse 攻略详情响应
type GuideDetailResponse struct {
	models.SpotGuide
	SpotInfo *models.Spot `json:"spot_info,omitempty"`
}