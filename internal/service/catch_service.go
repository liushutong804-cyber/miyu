package service

import (
	"fmt"
	"miyu/internal/models"
	"miyu/internal/repository"
	"time"
)

type CatchService struct {
	catchRepo *repository.CatchRepository
	spotRepo  *repository.SpotRepository
	userRepo  *repository.UserRepository
}

func NewCatchService(catchRepo *repository.CatchRepository, spotRepo *repository.SpotRepository, userRepo *repository.UserRepository) *CatchService {
	return &CatchService{
		catchRepo: catchRepo,
		spotRepo:  spotRepo,
		userRepo:  userRepo,
	}
}

// CreateCatchLog 创建渔获记录
func (s *CatchService) CreateCatchLog(catchLog *models.CatchLog) error {
	// 验证钓点是否存在
	spot, err := s.spotRepo.GetSpotByID(catchLog.SpotID)
	if err != nil {
		return fmt.Errorf("failed to check spot: %w", err)
	}
	if spot == nil {
		return fmt.Errorf("spot not found")
	}
	
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(catchLog.UserID)
	if err != nil {
		return fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}
	
	// 设置位置信息（如果没有提供）
	if catchLog.Latitude == 0 && catchLog.Longitude == 0 {
		catchLog.Latitude = spot.Location.Latitude
		catchLog.Longitude = spot.Location.Longitude
	}
	
	// 创建记录
	if err := s.catchRepo.CreateCatchLog(catchLog); err != nil {
		return fmt.Errorf("failed to create catch log: %w", err)
	}
	
	// 更新用户统计
	if catchLog.FishCount > 0 {
		if err := s.userRepo.IncrementUserCatches(catchLog.UserID, catchLog.FishCount); err != nil {
			// 不影响主流程，只记录日志
		}
	}
	
	// 如果是新的一天，增加出钓次数
	if err := s.incrementUserTripsIfNew(catchLog.UserID); err != nil {
		// 不影响主流程
	}
	
	return nil
}

// GetCatchLogByID 根据ID获取渔获记录
func (s *CatchService) GetCatchLogByID(id uint, userID *uint) (*CatchDetailResponse, error) {
	catchLog, err := s.catchRepo.GetCatchLogByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get catch log: %w", err)
	}
	if catchLog == nil {
		return nil, fmt.Errorf("catch log not found")
	}
	
	response := &CatchDetailResponse{
		CatchLog: *catchLog,
	}
	
	// 如果有用户ID，检查点赞状态
	if userID != nil {
		isLiked, err := s.catchRepo.IsUserLikedCatchLog(*userID, id)
		if err != nil {
			return nil, fmt.Errorf("failed to check like status: %w", err)
		}
		response.IsLiked = isLiked
	}
	
	// 获取评论列表
	comments, err := s.catchRepo.GetCatchComments(id, 10, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	response.Comments = comments
	
	return response, nil
}

// GetUserCatchLogs 获取用户的渔获记录
func (s *CatchService) GetUserCatchLogs(userID uint, limit, offset int) (*CatchListResponse, error) {
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	
	catchLogs, err := s.catchRepo.GetCatchLogsByUserID(userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user catch logs: %w", err)
	}
	
	response := &CatchListResponse{
		CatchLogs: catchLogs,
		Total:     int64(len(catchLogs)),
	}
	
	return response, nil
}

// GetPublicCatchLogs 获取公开的渔获记录
func (s *CatchService) GetPublicCatchLogs(limit, offset int, userID *uint) (*CatchListResponse, error) {
	catchLogs, err := s.catchRepo.GetPublicCatchLogs(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get public catch logs: %w", err)
	}
	
	var likeMap map[uint]bool
	if userID != nil {
		likeMap = make(map[uint]bool)
		for _, catchLog := range catchLogs {
			isLiked, err := s.catchRepo.IsUserLikedCatchLog(*userID, catchLog.ID)
			if err != nil {
				continue
			}
			likeMap[catchLog.ID] = isLiked
		}
	}
	
	response := &CatchListResponse{
		CatchLogs: catchLogs,
		Total:     int64(len(catchLogs)),
		LikeMap:   likeMap,
	}
	
	return response, nil
}

// GetSpotCatchLogs 获取钓点的渔获记录
func (s *CatchService) GetSpotCatchLogs(spotID uint, limit, offset int, userID *uint) (*CatchListResponse, error) {
	// 验证钓点是否存在
	spot, err := s.spotRepo.GetSpotByID(spotID)
	if err != nil {
		return nil, fmt.Errorf("failed to check spot: %w", err)
	}
	if spot == nil {
		return nil, fmt.Errorf("spot not found")
	}
	
	catchLogs, err := s.catchRepo.GetCatchLogsBySpotID(spotID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get spot catch logs: %w", err)
	}
	
	var likeMap map[uint]bool
	if userID != nil {
		likeMap = make(map[uint]bool)
		for _, catchLog := range catchLogs {
			isLiked, err := s.catchRepo.IsUserLikedCatchLog(*userID, catchLog.ID)
			if err != nil {
				continue
			}
			likeMap[catchLog.ID] = isLiked
		}
	}
	
	response := &CatchListResponse{
		CatchLogs: catchLogs,
		Total:     int64(len(catchLogs)),
		LikeMap:   likeMap,
	}
	
	return response, nil
}

// UpdateCatchLog 更新渔获记录
func (s *CatchService) UpdateCatchLog(catchLog *models.CatchLog, userID uint) error {
	// 验证是否为记录所有者
	existingLog, err := s.catchRepo.GetCatchLogByID(catchLog.ID)
	if err != nil {
		return fmt.Errorf("failed to get catch log: %w", err)
	}
	if existingLog == nil {
		return fmt.Errorf("catch log not found")
	}
	if existingLog.UserID != userID {
		return fmt.Errorf("permission denied")
	}
	
	// 更新记录
	if err := s.catchRepo.UpdateCatchLog(catchLog); err != nil {
		return fmt.Errorf("failed to update catch log: %w", err)
	}
	
	return nil
}

// DeleteCatchLog 删除渔获记录
func (s *CatchService) DeleteCatchLog(id uint, userID uint) error {
	// 验证是否为记录所有者
	catchLog, err := s.catchRepo.GetCatchLogByID(id)
	if err != nil {
		return fmt.Errorf("failed to get catch log: %w", err)
	}
	if catchLog == nil {
		return fmt.Errorf("catch log not found")
	}
	if catchLog.UserID != userID {
		return fmt.Errorf("permission denied")
	}
	
	// 删除记录
	if err := s.catchRepo.DeleteCatchLog(id); err != nil {
		return fmt.Errorf("failed to delete catch log: %w", err)
	}
	
	// 更新用户统计
	if catchLog.FishCount > 0 {
		if err := s.userRepo.IncrementUserCatches(userID, -catchLog.FishCount); err != nil {
			// 不影响主流程
		}
	}
	
	return nil
}

// LikeCatchLog 点赞渔获记录
func (s *CatchService) LikeCatchLog(userID, catchLogID uint) error {
	// 验证渔获记录是否存在
	catchLog, err := s.catchRepo.GetCatchLogByID(catchLogID)
	if err != nil {
		return fmt.Errorf("failed to get catch log: %w", err)
	}
	if catchLog == nil {
		return fmt.Errorf("catch log not found")
	}
	
	// 不能给自己的记录点赞
	if catchLog.UserID == userID {
		return fmt.Errorf("cannot like your own catch log")
	}
	
	if err := s.catchRepo.LikeCatchLog(userID, catchLogID); err != nil {
		return fmt.Errorf("failed to like catch log: %w", err)
	}
	
	return nil
}

// UnlikeCatchLog 取消点赞渔获记录
func (s *CatchService) UnlikeCatchLog(userID, catchLogID uint) error {
	if err := s.catchRepo.UnlikeCatchLog(userID, catchLogID); err != nil {
		return fmt.Errorf("failed to unlike catch log: %w", err)
	}
	
	return nil
}

// CreateCatchComment 创建渔获评论
func (s *CatchService) CreateCatchComment(comment *models.CatchComment) error {
	// 验证渔获记录是否存在
	catchLog, err := s.catchRepo.GetCatchLogByID(comment.CatchLogID)
	if err != nil {
		return fmt.Errorf("failed to get catch log: %w", err)
	}
	if catchLog == nil {
		return fmt.Errorf("catch log not found")
	}
	
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(comment.UserID)
	if err != nil {
		return fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}
	
	// 创建评论
	if err := s.catchRepo.CreateCatchComment(comment); err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}
	
	return nil
}

// DeleteCatchComment 删除渔获评论
func (s *CatchService) DeleteCatchComment(commentID uint, userID uint) error {
	// TODO: 这里应该有专门的comment repository来获取评论详情
	// 现在简化处理，假设已经验证了权限
	
	if err := s.catchRepo.DeleteCatchComment(commentID); err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}
	
	return nil
}

// SearchCatchLogs 搜索渔获记录
func (s *CatchService) SearchCatchLogs(keyword string, fishSpecies string, limit, offset int, userID *uint) (*CatchListResponse, error) {
	catchLogs, total, err := s.catchRepo.SearchCatchLogs(keyword, fishSpecies, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search catch logs: %w", err)
	}
	
	var likeMap map[uint]bool
	if userID != nil {
		likeMap = make(map[uint]bool)
		for _, catchLog := range catchLogs {
			isLiked, err := s.catchRepo.IsUserLikedCatchLog(*userID, catchLog.ID)
			if err != nil {
				continue
			}
			likeMap[catchLog.ID] = isLiked
		}
	}
	
	response := &CatchListResponse{
		CatchLogs: catchLogs,
		Total:     total,
		LikeMap:   likeMap,
	}
	
	return response, nil
}

// GetTopCatchLogs 获取热门渔获记录
func (s *CatchService) GetTopCatchLogs(limit int, userID *uint) (*CatchListResponse, error) {
	catchLogs, err := s.catchRepo.GetTopCatchLogs(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top catch logs: %w", err)
	}
	
	var likeMap map[uint]bool
	if userID != nil {
		likeMap = make(map[uint]bool)
		for _, catchLog := range catchLogs {
			isLiked, err := s.catchRepo.IsUserLikedCatchLog(*userID, catchLog.ID)
			if err != nil {
				continue
			}
			likeMap[catchLog.ID] = isLiked
		}
	}
	
	response := &CatchListResponse{
		CatchLogs: catchLogs,
		Total:     int64(len(catchLogs)),
		LikeMap:   likeMap,
	}
	
	return response, nil
}

// GetUserCatchStats 获取用户渔获统计
func (s *CatchService) GetUserCatchStats(userID uint) (*repository.UserCatchStats, error) {
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	
	stats, err := s.catchRepo.GetCatchStatsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get catch stats: %w", err)
	}
	
	return stats, nil
}

// GetCatchAnalytics 获取渔获数据分析
func (s *CatchService) GetCatchAnalytics(userID uint, days int) (*repository.CatchAnalytics, error) {
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	
	analytics, err := s.catchRepo.GetCatchAnalytics(userID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get catch analytics: %w", err)
	}
	
	return analytics, nil
}

// GetCatchLogsByDateRange 根据日期范围获取渔获记录
func (s *CatchService) GetCatchLogsByDateRange(userID uint, startDate, endDate time.Time, limit, offset int) (*CatchListResponse, error) {
	catchLogs, err := s.catchRepo.GetCatchLogsByDateRange(userID, startDate, endDate, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get catch logs by date range: %w", err)
	}
	
	response := &CatchListResponse{
		CatchLogs: catchLogs,
		Total:     int64(len(catchLogs)),
	}
	
	return response, nil
}

// incrementUserTripsIfNew 如果是用户今天第一次打卡，增加出钓次数
func (s *CatchService) incrementUserTripsIfNew(userID uint) error {
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	
	// 检查今天是否已有记录
	catchLogs, err := s.catchRepo.GetCatchLogsByDateRange(userID, today, tomorrow, 1, 0)
	if err != nil {
		return err
	}
	
	// 如果只有一条记录（刚创建的这条），说明是今天第一次打卡
	if len(catchLogs) == 1 {
		return s.userRepo.IncrementUserTrips(userID, 1)
	}
	
	return nil
}

// CatchDetailResponse 渔获详情响应
type CatchDetailResponse struct {
	models.CatchLog
	IsLiked  bool                   `json:"is_liked"`
	Comments []models.CatchComment  `json:"comments"`
}

// CatchListResponse 渔获列表响应
type CatchListResponse struct {
	CatchLogs []models.CatchLog `json:"catch_logs"`
	Total     int64             `json:"total"`
	LikeMap   map[uint]bool     `json:"like_map,omitempty"`
}