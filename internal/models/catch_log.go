package models

// CatchLog 渔获打卡记录
type CatchLog struct {
	BaseModel
	UserID        uint      `json:"user_id" gorm:"not null;index"`
	SpotID        uint      `json:"spot_id" gorm:"not null;index"`
	PhotoURLs     JSONArray `json:"photo_urls" gorm:"type:jsonb"`
	FishSpecies   string    `json:"fish_species" gorm:"size:100"`
	FishCount     int       `json:"fish_count" gorm:"default:0"`
	FishWeight    float64   `json:"fish_weight" gorm:"default:0"` // 单位：克
	Note          string    `json:"note" gorm:"type:text"`
	Latitude      float64   `json:"latitude"`
	Longitude     float64   `json:"longitude"`
	
	// 环境数据
	Temperature   float64 `json:"temperature"`     // 温度（摄氏度）
	Pressure      float64 `json:"pressure"`        // 气压（hPa）
	WindDirection string  `json:"wind_direction" gorm:"size:20"`  // 风向
	WindSpeed     float64 `json:"wind_speed"`      // 风速（m/s）
	Weather       string  `json:"weather" gorm:"size:50"`        // 天气
	MoonPhase     string  `json:"moon_phase" gorm:"size:20"`     // 月相
	
	IsPublic      bool      `json:"is_public" gorm:"default:true"`
	LikeCount     int       `json:"like_count" gorm:"default:0"`
	CommentCount  int       `json:"comment_count" gorm:"default:0"`
	
	// 关联关系
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Spot *Spot `json:"spot,omitempty" gorm:"foreignKey:SpotID"`
	CatchComments []CatchComment `json:"catch_comments,omitempty" gorm:"foreignKey:CatchLogID"`
	CatchLikes    []CatchLike    `json:"catch_likes,omitempty" gorm:"foreignKey:CatchLogID"`
}

// CatchComment 打卡评论
type CatchComment struct {
	BaseModel
	CatchLogID uint   `json:"catch_log_id" gorm:"not null;index"`
	UserID     uint   `json:"user_id" gorm:"not null;index"`
	Content    string `json:"content" gorm:"type:text;not null"`
	ReplyToID  *uint  `json:"reply_to_id,omitempty" gorm:"index"` // 回复的评论ID
	
	// 关联关系
	CatchLog *CatchLog     `json:"catch_log,omitempty" gorm:"foreignKey:CatchLogID"`
	User     *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	ReplyTo  *CatchComment `json:"reply_to,omitempty" gorm:"foreignKey:ReplyToID"`
	Replies  []CatchComment `json:"replies,omitempty" gorm:"foreignKey:ReplyToID"`
}

// CatchLike 打卡点赞
type CatchLike struct {
	BaseModel
	CatchLogID uint `json:"catch_log_id" gorm:"not null;index:idx_catch_user_like,unique"`
	UserID     uint `json:"user_id" gorm:"not null;index:idx_catch_user_like,unique"`
	
	// 关联关系
	CatchLog *CatchLog `json:"catch_log,omitempty" gorm:"foreignKey:CatchLogID"`
	User     *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// WeatherData 天气数据结构
type WeatherData struct {
	Temperature   float64 `json:"temperature"`
	Pressure      float64 `json:"pressure"`
	WindDirection string  `json:"wind_direction"`
	WindSpeed     float64 `json:"wind_speed"`
	Weather       string  `json:"weather"`
	Humidity      float64 `json:"humidity"`
	Visibility    float64 `json:"visibility"`
}

// MoonPhaseData 月相数据结构
type MoonPhaseData struct {
	Phase      string  `json:"phase"`       // 新月、上弦月、满月、下弦月等
	Percentage float64 `json:"percentage"`  // 月亮可见百分比
	Age        float64 `json:"age"`         // 月龄（天）
}

// TableName 指定表名
func (CatchLog) TableName() string {
	return "catch_logs"
}

// TableName 指定表名
func (CatchComment) TableName() string {
	return "catch_comments"
}

// TableName 指定表名
func (CatchLike) TableName() string {
	return "catch_likes"
}

// BeforeCreate 创建前钩子
func (cl *CatchLog) BeforeCreate() error {
	if cl.PhotoURLs == nil {
		cl.PhotoURLs = make(JSONArray, 0)
	}
	return nil
}

// GetFishingConditionScore 获取钓鱼条件评分（基于环境数据）
func (cl *CatchLog) GetFishingConditionScore() float64 {
	score := 50.0 // 基础分
	
	// 温度评分（15-25度最佳）
	if cl.Temperature >= 15 && cl.Temperature <= 25 {
		score += 20
	} else if cl.Temperature >= 10 && cl.Temperature <= 30 {
		score += 10
	}
	
	// 气压评分（1010-1020 hPa最佳）
	if cl.Pressure >= 1010 && cl.Pressure <= 1020 {
		score += 15
	} else if cl.Pressure >= 1005 && cl.Pressure <= 1025 {
		score += 8
	}
	
	// 风速评分（轻风最佳）
	if cl.WindSpeed >= 1 && cl.WindSpeed <= 3 {
		score += 15
	} else if cl.WindSpeed <= 5 {
		score += 10
	} else if cl.WindSpeed > 8 {
		score -= 10
	}
	
	// 确保评分在0-100之间
	if score > 100 {
		score = 100
	} else if score < 0 {
		score = 0
	}
	
	return score
}

// IsGoodFishingWeather 判断是否是好的钓鱼天气
func (cl *CatchLog) IsGoodFishingWeather() bool {
	return cl.GetFishingConditionScore() >= 70
}

// GetSeasonByTime 根据时间获取季节
func (cl *CatchLog) GetSeasonByTime() string {
	month := cl.CreatedAt.Month()
	switch {
	case month >= 3 && month <= 5:
		return "春季"
	case month >= 6 && month <= 8:
		return "夏季"
	case month >= 9 && month <= 11:
		return "秋季"
	default:
		return "冬季"
	}
}

// GetTimeOfDay 获取钓鱼时段
func (cl *CatchLog) GetTimeOfDay() string {
	hour := cl.CreatedAt.Hour()
	switch {
	case hour >= 5 && hour < 9:
		return "晨钓"
	case hour >= 9 && hour < 17:
		return "日钓"
	case hour >= 17 && hour < 21:
		return "晚钓"
	default:
		return "夜钓"
	}
}