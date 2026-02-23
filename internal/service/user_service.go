package service

import (
	"fmt"
	"miyu/internal/models"
	"miyu/internal/repository"
	"time"
)

type UserService struct {
	userRepo     *repository.UserRepository
	favoriteRepo *repository.FavoriteRepository
	catchRepo    *repository.CatchRepository
}

func NewUserService(userRepo *repository.UserRepository, favoriteRepo *repository.FavoriteRepository, catchRepo *repository.CatchRepository) *UserService {
	return &UserService{
		userRepo:     userRepo,
		favoriteRepo: favoriteRepo,
		catchRepo:    catchRepo,
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(user *models.User) error {
	// 验证钓鱼水平
	if user.FishingLevel != "" && !models.IsValidFishingLevel(user.FishingLevel) {
		return fmt.Errorf("invalid fishing level: %s", user.FishingLevel)
	}
	
	// 检查OpenID是否已存在
	existingUser, err := s.userRepo.GetUserByOpenID(user.OpenID)
	if err != nil {
		return fmt.Errorf("failed to check existing user: %w", err)
	}
	if existingUser != nil {
		return fmt.Errorf("user with this openid already exists")
	}
	
	// 设置默认值
	if user.FishingLevel == "" {
		user.FishingLevel = models.FishingLevelBeginner
	}
	if user.Nickname == "" {
		user.Nickname = "钓友" + user.OpenID[len(user.OpenID)-6:] // 使用OpenID后6位作为默认昵称
	}
	
	// 创建用户
	if err := s.userRepo.CreateUser(user); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	
	return nil
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	
	return user, nil
}

// GetUserByOpenID 根据OpenID获取用户信息
func (s *UserService) GetUserByOpenID(openID string) (*models.User, error) {
	user, err := s.userRepo.GetUserByOpenID(openID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by openid: %w", err)
	}
	
	return user, nil
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(user *models.User) error {
	// 验证钓鱼水平
	if user.FishingLevel != "" && !models.IsValidFishingLevel(user.FishingLevel) {
		return fmt.Errorf("invalid fishing level: %s", user.FishingLevel)
	}
	
	// 验证用户是否存在
	existingUser, err := s.userRepo.GetUserByID(user.ID)
	if err != nil {
		return fmt.Errorf("failed to check user: %w", err)
	}
	if existingUser == nil {
		return fmt.Errorf("user not found")
	}
	
	// 更新用户
	if err := s.userRepo.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}

// UpdateUserLastLogin 更新用户最后登录时间
func (s *UserService) UpdateUserLastLogin(userID uint) error {
	if err := s.userRepo.UpdateUserLastLogin(userID); err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}
	return nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}
	
	if err := s.userRepo.DeleteUser(id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	
	return nil
}

// GetUserProfile 获取用户完整档案
func (s *UserService) GetUserProfile(userID uint) (*UserProfileResponse, error) {
	// 获取用户基本信息
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	
	// 获取用户统计信息
	stats, err := s.userRepo.GetUserStats(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}
	
	// 获取渔获统计
	catchStats, err := s.catchRepo.GetCatchStatsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get catch stats: %w", err)
	}
	
	// 获取收藏数量
	favoriteCount, err := s.favoriteRepo.GetUserFavoriteCount(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get favorite count: %w", err)
	}
	
	response := &UserProfileResponse{
		User:          *user,
		Stats:         *stats,
		CatchStats:    *catchStats,
		FavoriteCount: favoriteCount,
	}
	
	return response, nil
}

// GetUserFavorites 获取用户收藏列表
func (s *UserService) GetUserFavorites(userID uint, limit, offset int) (*UserFavoriteResponse, error) {
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	
	spots, err := s.favoriteRepo.GetUserFavoriteSpots(userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user favorites: %w", err)
	}
	
	total, err := s.favoriteRepo.GetUserFavoriteCount(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get favorite count: %w", err)
	}
	
	response := &UserFavoriteResponse{
		Spots: spots,
		Total: total,
	}
	
	return response, nil
}

// AddFavoriteSpot 添加收藏钓点
func (s *UserService) AddFavoriteSpot(userID, spotID uint) error {
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}
	
	if err := s.favoriteRepo.AddFavorite(userID, spotID); err != nil {
		return fmt.Errorf("failed to add favorite: %w", err)
	}
	
	return nil
}

// RemoveFavoriteSpot 移除收藏钓点
func (s *UserService) RemoveFavoriteSpot(userID, spotID uint) error {
	if err := s.favoriteRepo.RemoveFavorite(userID, spotID); err != nil {
		return fmt.Errorf("failed to remove favorite: %w", err)
	}
	
	return nil
}

// GetActiveUsers 获取活跃用户
func (s *UserService) GetActiveUsers(limit int) ([]models.User, error) {
	users, err := s.userRepo.GetActiveUsers(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}
	
	return users, nil
}

// SearchUsers 搜索用户
func (s *UserService) SearchUsers(keyword string, limit, offset int) (*UserListResponse, error) {
	users, total, err := s.userRepo.SearchUsers(keyword, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	
	response := &UserListResponse{
		Users: users,
		Total: total,
	}
	
	return response, nil
}

// GetUsersByCity 根据城市获取用户
func (s *UserService) GetUsersByCity(city string, limit, offset int) ([]models.User, error) {
	users, err := s.userRepo.GetUsersByCity(city, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get users by city: %w", err)
	}
	
	return users, nil
}

// GetUsersByFishingLevel 根据钓鱼水平获取用户
func (s *UserService) GetUsersByFishingLevel(level models.FishingLevel, limit, offset int) ([]models.User, error) {
	users, err := s.userRepo.GetUsersByFishingLevel(level, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get users by fishing level: %w", err)
	}
	
	return users, nil
}

// UpdateUserFishingLevel 更新用户钓鱼水平
func (s *UserService) UpdateUserFishingLevel(userID uint, level models.FishingLevel) error {
	if err := s.userRepo.UpdateUserFishingLevel(userID, level); err != nil {
		return fmt.Errorf("failed to update fishing level: %w", err)
	}
	
	return nil
}

// GetUserActivities 获取用户活动记录
func (s *UserService) GetUserActivities(userID uint, days int, limit, offset int) (*UserActivityResponse, error) {
	// 验证用户是否存在
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}
	
	// 获取指定天数内的渔获记录
	startDate := time.Now().AddDate(0, 0, -days)
	endDate := time.Now()
	
	catchLogs, err := s.catchRepo.GetCatchLogsByDateRange(userID, startDate, endDate, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get catch logs: %w", err)
	}
	
	// 获取最近的收藏记录
	favorites, err := s.favoriteRepo.GetUserFavoritesByDateRange(userID, 
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), limit, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get favorites: %w", err)
	}
	
	response := &UserActivityResponse{
		CatchLogs: catchLogs,
		Favorites: favorites,
		DateRange: struct {
			StartDate string `json:"start_date"`
			EndDate   string `json:"end_date"`
		}{
			StartDate: startDate.Format("2006-01-02"),
			EndDate:   endDate.Format("2006-01-02"),
		},
	}
	
	return response, nil
}

// UpdateUserStats 更新用户统计信息
func (s *UserService) UpdateUserStats(userID uint) error {
	// 重新计算用户的渔获统计
	catchStats, err := s.catchRepo.GetCatchStatsByUserID(userID)
	if err != nil {
		return fmt.Errorf("failed to get catch stats: %w", err)
	}
	
	// 更新用户表中的统计数据
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found")
	}
	
	user.TotalCatches = catchStats.TotalFish
	user.TotalTrips = int(catchStats.TotalRecords) // 简化处理
	
	if err := s.userRepo.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user stats: %w", err)
	}
	
	return nil
}

// GetUserRanking 获取用户排行榜
func (s *UserService) GetUserRanking(rankType string, limit int) ([]UserRankItem, error) {
	var users []models.User
	var err error
	
	switch rankType {
	case "catches":
		// 按总渔获数排序
		// 这里应该有专门的排行榜query，简化处理
		users, err = s.userRepo.GetActiveUsers(limit)
	case "trips":
		// 按出钓次数排序
		users, err = s.userRepo.GetActiveUsers(limit)
	default:
		return nil, fmt.Errorf("invalid rank type: %s", rankType)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to get users for ranking: %w", err)
	}
	
	var ranking []UserRankItem
	for i, user := range users {
		item := UserRankItem{
			Rank:      i + 1,
			User:      user,
			Score:     user.TotalCatches,
			ScoreType: rankType,
		}
		if rankType == "trips" {
			item.Score = user.TotalTrips
		}
		ranking = append(ranking, item)
	}
	
	return ranking, nil
}

// CheckUserPermission 检查用户权限
func (s *UserService) CheckUserPermission(userID uint, permission string) (bool, error) {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return false, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return false, fmt.Errorf("user not found")
	}
	
	if !user.IsActive {
		return false, fmt.Errorf("user is inactive")
	}
	
	// TODO: 实现权限检查逻辑
	// 现在简化处理，所有活跃用户都有基本权限
	return true, nil
}

// UserProfileResponse 用户档案响应
type UserProfileResponse struct {
	models.User
	Stats         models.UserStats               `json:"stats"`
	CatchStats    repository.UserCatchStats      `json:"catch_stats"`
	FavoriteCount int64                          `json:"favorite_count"`
}

// UserFavoriteResponse 用户收藏响应
type UserFavoriteResponse struct {
	Spots []models.Spot `json:"spots"`
	Total int64         `json:"total"`
}

// UserListResponse 用户列表响应
type UserListResponse struct {
	Users []models.User `json:"users"`
	Total int64         `json:"total"`
}

// UserActivityResponse 用户活动响应
type UserActivityResponse struct {
	CatchLogs []models.CatchLog     `json:"catch_logs"`
	Favorites []models.UserFavorite `json:"favorites"`
	DateRange struct {
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
	} `json:"date_range"`
}

// UserRankItem 用户排行项
type UserRankItem struct {
	Rank      int         `json:"rank"`
	User      models.User `json:"user"`
	Score     int         `json:"score"`
	ScoreType string      `json:"score_type"`
}