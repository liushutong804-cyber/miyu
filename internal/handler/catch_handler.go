package handler

import (
	"net/http"
	"strconv"
	"time"

	"miyu/internal/models"
	"miyu/internal/service"

	"github.com/gin-gonic/gin"
)

type CatchHandler struct {
	catchService *service.CatchService
}

func NewCatchHandler(catchService *service.CatchService) *CatchHandler {
	return &CatchHandler{
		catchService: catchService,
	}
}

// CreateCatchLogRequest 创建渔获记录请求
type CreateCatchLogRequest struct {
	SpotID        uint      `json:"spot_id" binding:"required"`
	PhotoURLs     []string  `json:"photo_urls"`
	FishSpecies   string    `json:"fish_species"`
	FishCount     int       `json:"fish_count"`
	FishWeight    float64   `json:"fish_weight"`
	Note          string    `json:"note"`
	Latitude      float64   `json:"latitude"`
	Longitude     float64   `json:"longitude"`
	Temperature   float64   `json:"temperature"`
	Pressure      float64   `json:"pressure"`
	WindDirection string    `json:"wind_direction"`
	WindSpeed     float64   `json:"wind_speed"`
	Weather       string    `json:"weather"`
	MoonPhase     string    `json:"moon_phase"`
	IsPublic      bool      `json:"is_public"`
}

// CreateCatchLog 创建渔获记录
func (h *CatchHandler) CreateCatchLog(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	var req CreateCatchLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	catchLog := &models.CatchLog{
		UserID:        userID.(uint),
		SpotID:        req.SpotID,
		PhotoURLs:     models.JSONArray(req.PhotoURLs),
		FishSpecies:   req.FishSpecies,
		FishCount:     req.FishCount,
		FishWeight:    req.FishWeight,
		Note:          req.Note,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Temperature:   req.Temperature,
		Pressure:      req.Pressure,
		WindDirection: req.WindDirection,
		WindSpeed:     req.WindSpeed,
		Weather:       req.Weather,
		MoonPhase:     req.MoonPhase,
		IsPublic:      req.IsPublic,
	}
	
	if err := h.catchService.CreateCatchLog(catchLog); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "打卡成功",
		"data":    catchLog,
	})
}

// GetCatchLogByID 根据ID获取渔获记录
func (h *CatchHandler) GetCatchLogByID(c *gin.Context) {
	catchLogIDStr := c.Param("id")
	catchLogID, err := strconv.ParseUint(catchLogIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的记录ID",
			"data":    nil,
		})
		return
	}
	
	// 获取用户ID（可选）
	var userID *uint
	if uid, exists := c.Get("user_id"); exists {
		userIDVal := uid.(uint)
		userID = &userIDVal
	}
	
	catchLog, err := h.catchService.GetCatchLogByID(uint(catchLogID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    catchLog,
	})
}

// GetMyCatchLogs 获取我的渔获记录
func (h *CatchHandler) GetMyCatchLogs(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	// 获取分页参数
	limit := 20
	offset := 0
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}
	
	result, err := h.catchService.GetUserCatchLogs(userID.(uint), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    result,
	})
}

// GetPublicCatchLogs 获取公开的渔获记录
func (h *CatchHandler) GetPublicCatchLogs(c *gin.Context) {
	// 获取分页参数
	limit := 20
	offset := 0
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}
	
	// 获取用户ID（可选）
	var userID *uint
	if uid, exists := c.Get("user_id"); exists {
		userIDVal := uid.(uint)
		userID = &userIDVal
	}
	
	result, err := h.catchService.GetPublicCatchLogs(limit, offset, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    result,
	})
}

// GetSpotCatchLogs 获取钓点的渔获记录
func (h *CatchHandler) GetSpotCatchLogs(c *gin.Context) {
	spotIDStr := c.Param("spot_id")
	spotID, err := strconv.ParseUint(spotIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的钓点ID",
			"data":    nil,
		})
		return
	}
	
	// 获取分页参数
	limit := 20
	offset := 0
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}
	
	// 获取用户ID（可选）
	var userID *uint
	if uid, exists := c.Get("user_id"); exists {
		userIDVal := uid.(uint)
		userID = &userIDVal
	}
	
	result, err := h.catchService.GetSpotCatchLogs(uint(spotID), limit, offset, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取钓点渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    result,
	})
}

// UpdateCatchLog 更新渔获记录
func (h *CatchHandler) UpdateCatchLog(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	catchLogIDStr := c.Param("id")
	catchLogID, err := strconv.ParseUint(catchLogIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的记录ID",
			"data":    nil,
		})
		return
	}
	
	var req CreateCatchLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	catchLog := &models.CatchLog{
		BaseModel:     models.BaseModel{ID: uint(catchLogID)},
		SpotID:        req.SpotID,
		PhotoURLs:     models.JSONArray(req.PhotoURLs),
		FishSpecies:   req.FishSpecies,
		FishCount:     req.FishCount,
		FishWeight:    req.FishWeight,
		Note:          req.Note,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Temperature:   req.Temperature,
		Pressure:      req.Pressure,
		WindDirection: req.WindDirection,
		WindSpeed:     req.WindSpeed,
		Weather:       req.Weather,
		MoonPhase:     req.MoonPhase,
		IsPublic:      req.IsPublic,
	}
	
	if err := h.catchService.UpdateCatchLog(catchLog, userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "更新渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
		"data":    catchLog,
	})
}

// DeleteCatchLog 删除渔获记录
func (h *CatchHandler) DeleteCatchLog(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	catchLogIDStr := c.Param("id")
	catchLogID, err := strconv.ParseUint(catchLogIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的记录ID",
			"data":    nil,
		})
		return
	}
	
	if err := h.catchService.DeleteCatchLog(uint(catchLogID), userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "删除渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
		"data":    nil,
	})
}

// LikeCatchLog 点赞渔获记录
func (h *CatchHandler) LikeCatchLog(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	catchLogIDStr := c.Param("id")
	catchLogID, err := strconv.ParseUint(catchLogIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的记录ID",
			"data":    nil,
		})
		return
	}
	
	if err := h.catchService.LikeCatchLog(userID.(uint), uint(catchLogID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "点赞失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "点赞成功",
		"data":    nil,
	})
}

// UnlikeCatchLog 取消点赞渔获记录
func (h *CatchHandler) UnlikeCatchLog(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	catchLogIDStr := c.Param("id")
	catchLogID, err := strconv.ParseUint(catchLogIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的记录ID",
			"data":    nil,
		})
		return
	}
	
	if err := h.catchService.UnlikeCatchLog(userID.(uint), uint(catchLogID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "取消点赞失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "取消点赞成功",
		"data":    nil,
	})
}

// CreateCatchCommentRequest 创建渔获评论请求
type CreateCatchCommentRequest struct {
	Content   string `json:"content" binding:"required"`
	ReplyToID *uint  `json:"reply_to_id,omitempty"`
}

// CreateCatchComment 创建渔获评论
func (h *CatchHandler) CreateCatchComment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	catchLogIDStr := c.Param("id")
	catchLogID, err := strconv.ParseUint(catchLogIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的记录ID",
			"data":    nil,
		})
		return
	}
	
	var req CreateCatchCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	comment := &models.CatchComment{
		CatchLogID: uint(catchLogID),
		UserID:     userID.(uint),
		Content:    req.Content,
		ReplyToID:  req.ReplyToID,
	}
	
	if err := h.catchService.CreateCatchComment(comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建评论失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "评论成功",
		"data":    comment,
	})
}

// DeleteCatchComment 删除渔获评论
func (h *CatchHandler) DeleteCatchComment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	commentIDStr := c.Param("comment_id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的评论ID",
			"data":    nil,
		})
		return
	}
	
	if err := h.catchService.DeleteCatchComment(uint(commentID), userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "删除评论失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
		"data":    nil,
	})
}

// SearchCatchLogs 搜索渔获记录
func (h *CatchHandler) SearchCatchLogs(c *gin.Context) {
	keyword := c.Query("q")
	fishSpecies := c.Query("fish_species")
	
	// 获取分页参数
	limit := 20
	offset := 0
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}
	
	// 获取用户ID（可选）
	var userID *uint
	if uid, exists := c.Get("user_id"); exists {
		userIDVal := uid.(uint)
		userID = &userIDVal
	}
	
	result, err := h.catchService.SearchCatchLogs(keyword, fishSpecies, limit, offset, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "搜索渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    result,
	})
}

// GetTopCatchLogs 获取热门渔获记录
func (h *CatchHandler) GetTopCatchLogs(c *gin.Context) {
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	
	// 获取用户ID（可选）
	var userID *uint
	if uid, exists := c.Get("user_id"); exists {
		userIDVal := uid.(uint)
		userID = &userIDVal
	}
	
	result, err := h.catchService.GetTopCatchLogs(limit, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取热门渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    result,
	})
}

// GetUserCatchStats 获取用户渔获统计
func (h *CatchHandler) GetUserCatchStats(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	stats, err := h.catchService.GetUserCatchStats(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取统计信息失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    stats,
	})
}

// GetCatchAnalytics 获取渔获数据分析
func (h *CatchHandler) GetCatchAnalytics(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	days := 30
	if d := c.Query("days"); d != "" {
		if parsedDays, err := strconv.Atoi(d); err == nil && parsedDays > 0 && parsedDays <= 365 {
			days = parsedDays
		}
	}
	
	analytics, err := h.catchService.GetCatchAnalytics(userID.(uint), days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取数据分析失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    analytics,
	})
}

// GetCatchLogsByDateRange 根据日期范围获取渔获记录
func (h *CatchHandler) GetCatchLogsByDateRange(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")
	
	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请指定开始和结束日期",
			"data":    nil,
		})
		return
	}
	
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的开始日期格式",
			"data":    nil,
		})
		return
	}
	
	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的结束日期格式",
			"data":    nil,
		})
		return
	}
	
	// 获取分页参数
	limit := 20
	offset := 0
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}
	
	result, err := h.catchService.GetCatchLogsByDateRange(userID.(uint), startDate, endDate, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取渔获记录失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    result,
	})
}