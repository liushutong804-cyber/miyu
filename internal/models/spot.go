package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Spot 钓点模型
type Spot struct {
	BaseModel
	Name         string    `json:"name" gorm:"size:100;not null;index"`
	Location     Point     `json:"location" gorm:"type:geometry(POINT,4326);not null;index"`
	CityCode     string    `json:"city_code" gorm:"size:10;index"`
	SpotType     SpotType  `json:"spot_type" gorm:"size:20;not null;index"`
	Address      string    `json:"address" gorm:"size:200"`
	ParkingInfo  string    `json:"parking_info" gorm:"type:text"`
	FeeInfo      string    `json:"fee_info" gorm:"type:text"`
	CoverImages  JSONArray `json:"cover_images" gorm:"type:jsonb"`
	FishSpecies  JSONArray `json:"fish_species" gorm:"type:jsonb"`
	AISummary    string    `json:"ai_summary" gorm:"type:text"`
	Status       string    `json:"status" gorm:"size:20;default:'active';index"`
	ViewCount    int       `json:"view_count" gorm:"default:0"`
	Rating       float64   `json:"rating" gorm:"default:0"`
	ReviewCount  int       `json:"review_count" gorm:"default:0"`
	
	// 关联关系
	SpotGuides    []SpotGuide    `json:"spot_guides,omitempty" gorm:"foreignKey:SpotID"`
	CatchLogs     []CatchLog     `json:"catch_logs,omitempty" gorm:"foreignKey:SpotID"`
	SpotReviews   []SpotReview   `json:"spot_reviews,omitempty" gorm:"foreignKey:SpotID"`
	UserFavorites []UserFavorite `json:"user_favorites,omitempty" gorm:"foreignKey:SpotID"`
	CrawledData   []CrawledData  `json:"crawled_data,omitempty" gorm:"foreignKey:SpotID"`
}

// SpotGuide 钓点攻略
type SpotGuide struct {
	BaseModel
	SpotID           uint             `json:"spot_id" gorm:"not null;index"`
	RodLength        string           `json:"rod_length" gorm:"size:50"`
	MainLine         string           `json:"main_line" gorm:"size:50"`
	SubLine          string           `json:"sub_line" gorm:"size:50"`
	FloatType        string           `json:"float_type" gorm:"size:50"`
	HookSpec         string           `json:"hook_spec" gorm:"size:50"`
	BaitRecipes      JSONObject       `json:"bait_recipes" gorm:"type:jsonb"`
	PositionAdvice   string           `json:"position_advice" gorm:"type:text"`
	Checklist        JSONArray        `json:"checklist" gorm:"type:jsonb"`
	GenerationSource GenerationSource `json:"generation_source" gorm:"size:20;default:'MANUAL'"`
	Reviewed         bool             `json:"reviewed" gorm:"default:false"`
	ReviewedBy       *uint            `json:"reviewed_by,omitempty"`
	ReviewedAt       *int64           `json:"reviewed_at,omitempty"`
	
	// 关联关系
	Spot *Spot `json:"spot,omitempty" gorm:"foreignKey:SpotID"`
}

// SpotReview 钓点评价
type SpotReview struct {
	BaseModel
	UserID  uint    `json:"user_id" gorm:"not null;index:idx_user_spot_review,unique"`
	SpotID  uint    `json:"spot_id" gorm:"not null;index:idx_user_spot_review,unique"`
	Content string  `json:"content" gorm:"type:text"`
	Rating  int     `json:"rating" gorm:"check:rating >= 1 AND rating <= 5"`
	
	// 关联关系
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Spot *Spot `json:"spot,omitempty" gorm:"foreignKey:SpotID"`
}

// JSONArray 自定义JSON数组类型
type JSONArray []string

// JSONObject 自定义JSON对象类型
type JSONObject map[string]interface{}

// Scan implements the sql.Scanner interface
func (j *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONArray, 0)
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into JSONArray", value)
	}
	
	return json.Unmarshal(bytes, j)
}

// Value implements the driver.Valuer interface
func (j JSONArray) Value() (driver.Value, error) {
	if len(j) == 0 {
		return "[]", nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONObject) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONObject)
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into JSONObject", value)
	}
	
	return json.Unmarshal(bytes, j)
}

// Value implements the driver.Valuer interface
func (j JSONObject) Value() (driver.Value, error) {
	if len(j) == 0 {
		return "{}", nil
	}
	return json.Marshal(j)
}

// TableName 指定表名
func (Spot) TableName() string {
	return "spots"
}

// TableName 指定表名
func (SpotGuide) TableName() string {
	return "spot_guides"
}

// TableName 指定表名
func (SpotReview) TableName() string {
	return "spot_reviews"
}

// BeforeCreate 创建前钩子
func (s *Spot) BeforeCreate() error {
	if s.Status == "" {
		s.Status = "active"
	}
	if s.CoverImages == nil {
		s.CoverImages = make(JSONArray, 0)
	}
	if s.FishSpecies == nil {
		s.FishSpecies = make(JSONArray, 0)
	}
	return nil
}

// BeforeCreate 创建前钩子
func (sg *SpotGuide) BeforeCreate() error {
	if sg.GenerationSource == "" {
		sg.GenerationSource = GenerationSourceManual
	}
	if sg.BaitRecipes == nil {
		sg.BaitRecipes = make(JSONObject)
	}
	if sg.Checklist == nil {
		sg.Checklist = make(JSONArray, 0)
	}
	return nil
}

// IsValidSpotType 验证钓点类型是否有效
func IsValidSpotType(spotType SpotType) bool {
	switch spotType {
	case SpotTypeWild, SpotTypeBlackPit, SpotTypeForbidden:
		return true
	}
	return false
}

// UpdateRating 更新钓点评分
func (s *Spot) UpdateRating(db interface{}) error {
	// 这里后续会实现评分计算逻辑
	return nil
}