package models

import "time"

// CrawledData 爬虫数据模型
type CrawledData struct {
	BaseModel
	SourceURL    string      `json:"source_url" gorm:"size:500;not null;index"`
	SourceType   string      `json:"source_type" gorm:"size:50;index"`    // 来源类型：forum, blog, video等
	Title        string      `json:"title" gorm:"size:200;index"`
	RawContent   string      `json:"raw_content" gorm:"type:text"`
	ParsedJSON   JSONObject  `json:"parsed_json" gorm:"type:jsonb"`
	SpotID       *uint       `json:"spot_id,omitempty" gorm:"index"`      // 关联的钓点ID
	Status       CrawlStatus `json:"status" gorm:"size:20;default:'PENDING';index"`
	ErrorMessage string      `json:"error_message,omitempty" gorm:"type:text"`
	ProcessedAt  *int64      `json:"processed_at,omitempty"`
	RetryCount   int         `json:"retry_count" gorm:"default:0"`
	
	// AI处理相关
	AIProcessed    bool       `json:"ai_processed" gorm:"default:false;index"`
	AIExtractedData JSONObject `json:"ai_extracted_data" gorm:"type:jsonb"`
	AIConfidence   float64    `json:"ai_confidence" gorm:"default:0"`      // AI提取的置信度
	
	// 内容分类
	ContentType    string     `json:"content_type" gorm:"size:50;index"`   // 内容类型：spot_info, fishing_guide, catch_report等
	Keywords       JSONArray  `json:"keywords" gorm:"type:jsonb"`          // 提取的关键词
	
	// 关联关系
	Spot *Spot `json:"spot,omitempty" gorm:"foreignKey:SpotID"`
}

// CrawlTask 爬虫任务模型
type CrawlTask struct {
	BaseModel
	TaskType    string      `json:"task_type" gorm:"size:50;not null;index"`     // 任务类型
	TargetURL   string      `json:"target_url" gorm:"size:500;not null"`
	Parameters  JSONObject  `json:"parameters" gorm:"type:jsonb"`                // 任务参数
	Priority    int         `json:"priority" gorm:"default:1;index"`             // 优先级：1-10
	Status      CrawlStatus `json:"status" gorm:"size:20;default:'PENDING';index"`
	ScheduledAt *int64      `json:"scheduled_at,omitempty"`                      // 计划执行时间
	StartedAt   *int64      `json:"started_at,omitempty"`
	CompletedAt *int64      `json:"completed_at,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty" gorm:"type:text"`
	RetryCount   int        `json:"retry_count" gorm:"default:0"`
	MaxRetries   int        `json:"max_retries" gorm:"default:3"`
	
	// 执行结果
	ResultCount   int        `json:"result_count" gorm:"default:0"`               // 成功处理的数据数量
	ResultSummary JSONObject `json:"result_summary" gorm:"type:jsonb"`           // 执行结果摘要
}

// AIProcessingLog AI处理日志
type AIProcessingLog struct {
	BaseModel
	CrawledDataID uint       `json:"crawled_data_id" gorm:"not null;index"`
	TaskType      string     `json:"task_type" gorm:"size:50;not null"`          // 处理任务类型：extract, classify, generate等
	InputData     JSONObject `json:"input_data" gorm:"type:jsonb"`               // 输入数据
	OutputData    JSONObject `json:"output_data" gorm:"type:jsonb"`              // 输出数据
	ModelName     string     `json:"model_name" gorm:"size:100"`                 // 使用的AI模型
	Confidence    float64    `json:"confidence" gorm:"default:0"`                // 置信度
	ProcessingTime int64     `json:"processing_time"`                            // 处理时间（毫秒）
	TokensUsed    int        `json:"tokens_used" gorm:"default:0"`               // 使用的token数量
	Success       bool       `json:"success" gorm:"default:false;index"`
	ErrorMessage  string     `json:"error_message,omitempty" gorm:"type:text"`
	
	// 关联关系
	CrawledData *CrawledData `json:"crawled_data,omitempty" gorm:"foreignKey:CrawledDataID"`
}

// TableName 指定表名
func (CrawledData) TableName() string {
	return "crawled_data"
}

// TableName 指定表名
func (CrawlTask) TableName() string {
	return "crawl_tasks"
}

// TableName 指定表名
func (AIProcessingLog) TableName() string {
	return "ai_processing_logs"
}

// BeforeCreate 创建前钩子
func (cd *CrawledData) BeforeCreate() error {
	if cd.Status == "" {
		cd.Status = CrawlStatusPending
	}
	if cd.ParsedJSON == nil {
		cd.ParsedJSON = make(JSONObject)
	}
	if cd.AIExtractedData == nil {
		cd.AIExtractedData = make(JSONObject)
	}
	if cd.Keywords == nil {
		cd.Keywords = make(JSONArray, 0)
	}
	return nil
}

// BeforeCreate 创建前钩子
func (ct *CrawlTask) BeforeCreate() error {
	if ct.Status == "" {
		ct.Status = CrawlStatusPending
	}
	if ct.Parameters == nil {
		ct.Parameters = make(JSONObject)
	}
	if ct.ResultSummary == nil {
		ct.ResultSummary = make(JSONObject)
	}
	if ct.Priority == 0 {
		ct.Priority = 1
	}
	if ct.MaxRetries == 0 {
		ct.MaxRetries = 3
	}
	return nil
}

// BeforeCreate 创建前钩子
func (apl *AIProcessingLog) BeforeCreate() error {
	if apl.InputData == nil {
		apl.InputData = make(JSONObject)
	}
	if apl.OutputData == nil {
		apl.OutputData = make(JSONObject)
	}
	return nil
}

// IsValidCrawlStatus 验证爬虫状态是否有效
func IsValidCrawlStatus(status CrawlStatus) bool {
	switch status {
	case CrawlStatusPending, CrawlStatusProcessed, CrawlStatusFailed, CrawlStatusIgnored:
		return true
	}
	return false
}

// CanRetry 判断是否可以重试
func (ct *CrawlTask) CanRetry() bool {
	return ct.RetryCount < ct.MaxRetries
}

// MarkAsStarted 标记任务为开始状态
func (ct *CrawlTask) MarkAsStarted() {
	now := time.Now().Unix()
	ct.StartedAt = &now
	ct.Status = CrawlStatusPending
}

// MarkAsCompleted 标记任务为完成状态
func (ct *CrawlTask) MarkAsCompleted() {
	now := time.Now().Unix()
	ct.CompletedAt = &now
	ct.Status = CrawlStatusProcessed
}

// MarkAsFailed 标记任务为失败状态
func (ct *CrawlTask) MarkAsFailed(errorMessage string) {
	ct.Status = CrawlStatusFailed
	ct.ErrorMessage = errorMessage
	ct.RetryCount++
}

// GetExtractedSpotInfo 获取提取的钓点信息
func (cd *CrawledData) GetExtractedSpotInfo() map[string]interface{} {
	if spotInfo, exists := cd.AIExtractedData["spot_info"]; exists {
		if spotInfoMap, ok := spotInfo.(map[string]interface{}); ok {
			return spotInfoMap
		}
	}
	return make(map[string]interface{})
}

// GetExtractedGuideInfo 获取提取的攻略信息
func (cd *CrawledData) GetExtractedGuideInfo() map[string]interface{} {
	if guideInfo, exists := cd.AIExtractedData["guide_info"]; exists {
		if guideInfoMap, ok := guideInfo.(map[string]interface{}); ok {
			return guideInfoMap
		}
	}
	return make(map[string]interface{})
}