package models

// User 用户模型
type User struct {
	BaseModel
	OpenID        string       `json:"openid" gorm:"uniqueIndex;not null"`
	Nickname      string       `json:"nickname" gorm:"size:100"`
	AvatarURL     string       `json:"avatar_url" gorm:"size:500"`
	City          string       `json:"city" gorm:"size:50"`
	FishingLevel  FishingLevel `json:"fishing_level" gorm:"default:'新手'"`
	TotalCatches  int          `json:"total_catches" gorm:"default:0"`
	TotalTrips    int          `json:"total_trips" gorm:"default:0"`
	IsActive      bool         `json:"is_active" gorm:"default:true"`
	LastLoginAt   *int64       `json:"last_login_at,omitempty"`
	
	// 关联关系
	CatchLogs     []CatchLog    `json:"catch_logs,omitempty" gorm:"foreignKey:UserID"`
	SpotReviews   []SpotReview  `json:"spot_reviews,omitempty" gorm:"foreignKey:UserID"`
	UserFavorites []UserFavorite `json:"user_favorites,omitempty" gorm:"foreignKey:UserID"`
}

// UserFavorite 用户收藏
type UserFavorite struct {
	BaseModel
	UserID uint `json:"user_id" gorm:"not null;index:idx_user_spot,unique"`
	SpotID uint `json:"spot_id" gorm:"not null;index:idx_user_spot,unique"`
	
	// 关联关系
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Spot *Spot `json:"spot,omitempty" gorm:"foreignKey:SpotID"`
}

// UserStats 用户统计信息
type UserStats struct {
	UserID       uint    `json:"user_id"`
	TotalCatches int     `json:"total_catches"`
	TotalTrips   int     `json:"total_trips"`
	FavoriteSpot *string `json:"favorite_spot,omitempty"`
	BestCatch    *string `json:"best_catch,omitempty"`
	ActiveDays   int     `json:"active_days"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// TableName 指定表名
func (UserFavorite) TableName() string {
	return "user_favorites"
}

// BeforeCreate 创建前钩子
func (u *User) BeforeCreate() error {
	if u.FishingLevel == "" {
		u.FishingLevel = FishingLevelBeginner
	}
	return nil
}

// UpdateStats 更新用户统计数据
func (u *User) UpdateStats(db interface{}) error {
	// 这里后续会实现统计逻辑
	return nil
}

// IsValidFishingLevel 验证钓鱼水平是否有效
func IsValidFishingLevel(level FishingLevel) bool {
	switch level {
	case FishingLevelBeginner, FishingLevelIntermediate, FishingLevelAdvanced, FishingLevelExpert:
		return true
	}
	return false
}