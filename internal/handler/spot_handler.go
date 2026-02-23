package handler

import (
	"net/http"
	"strconv"

	"miyu/internal/models"
	"miyu/internal/service"

	"github.com/gin-gonic/gin"
)

type SpotHandler struct {
	spotService *service.SpotService
}

func NewSpotHandler(spotService *service.SpotService) *SpotHandler {
	return &SpotHandler{
		spotService: spotService,
	}
}

// GetNearbySpots 获取附近钓点
func (h *SpotHandler) GetNearbySpots(c *gin.Context) {
	// 获取位置参数
	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	radiusStr := c.Query("radius")
	
	if latStr == "" || lngStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "缺少位置参数",
			"data":    nil,
		})
		return
	}
	
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的纬度参数",
			"data":    nil,
		})
		return
	}
	
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的经度参数",
			"data":    nil,
		})
		return
	}
	
	// 默认半径为5公里
	radius := 5.0
	if radiusStr != "" {
		if parsedRadius, err := strconv.ParseFloat(radiusStr, 64); err == nil && parsedRadius > 0 && parsedRadius <= 50 {
			radius = parsedRadius
		}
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
	
	result, err := h.spotService.GetNearbySpots(lat, lng, radius, limit, offset, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取附近钓点失败",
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

// GetSpotByID 根据ID获取钓点详情
func (h *SpotHandler) GetSpotByID(c *gin.Context) {
	spotIDStr := c.Param("id")
	spotID, err := strconv.ParseUint(spotIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的钓点ID",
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
	
	spot, err := h.spotService.GetSpotByID(uint(spotID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取钓点详情失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    spot,
	})
}

// SearchSpots 搜索钓点
func (h *SpotHandler) SearchSpots(c *gin.Context) {
	keyword := c.Query("q")
	spotTypeStr := c.Query("spot_type")
	cityCode := c.Query("city_code")
	
	var spotType models.SpotType
	if spotTypeStr != "" {
		spotType = models.SpotType(spotTypeStr)
		if !models.IsValidSpotType(spotType) {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    1,
				"message": "无效的钓点类型",
				"data":    nil,
			})
			return
		}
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
	
	result, err := h.spotService.SearchSpots(keyword, spotType, cityCode, limit, offset, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "搜索钓点失败",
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

// GetPopularSpots 获取热门钓点
func (h *SpotHandler) GetPopularSpots(c *gin.Context) {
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
	
	result, err := h.spotService.GetPopularSpots(limit, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取热门钓点失败",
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

// GetRecentSpots 获取最新钓点
func (h *SpotHandler) GetRecentSpots(c *gin.Context) {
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
	
	result, err := h.spotService.GetRecentSpots(limit, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取最新钓点失败",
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

// GetSpotsByCity 根据城市获取钓点
func (h *SpotHandler) GetSpotsByCity(c *gin.Context) {
	cityCode := c.Query("city_code")
	if cityCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请指定城市代码",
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
	
	result, err := h.spotService.GetSpotsByCity(cityCode, limit, offset, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取城市钓点失败",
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

// GetSpotsByType 根据类型获取钓点
func (h *SpotHandler) GetSpotsByType(c *gin.Context) {
	spotTypeStr := c.Query("spot_type")
	if spotTypeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请指定钓点类型",
			"data":    nil,
		})
		return
	}
	
	spotType := models.SpotType(spotTypeStr)
	if !models.IsValidSpotType(spotType) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的钓点类型",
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
	
	result, err := h.spotService.GetSpotsByType(spotType, limit, offset, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取钓点列表失败",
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

// CreateSpotReviewRequest 创建钓点评价请求
type CreateSpotReviewRequest struct {
	Content string `json:"content"`
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
}

// CreateSpotReview 创建钓点评价
func (h *SpotHandler) CreateSpotReview(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	spotIDStr := c.Param("id")
	spotID, err := strconv.ParseUint(spotIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的钓点ID",
			"data":    nil,
		})
		return
	}
	
	var req CreateSpotReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	review := &models.SpotReview{
		UserID:  userID.(uint),
		SpotID:  uint(spotID),
		Content: req.Content,
		Rating:  req.Rating,
	}
	
	if err := h.spotService.CreateSpotReview(review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建评价失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "评价成功",
		"data":    review,
	})
}

// CreateSpotRequest 创建钓点请求
type CreateSpotRequest struct {
	Name        string             `json:"name" binding:"required"`
	Latitude    float64            `json:"latitude" binding:"required"`
	Longitude   float64            `json:"longitude" binding:"required"`
	CityCode    string             `json:"city_code" binding:"required"`
	SpotType    models.SpotType    `json:"spot_type" binding:"required"`
	Address     string             `json:"address"`
	ParkingInfo string             `json:"parking_info"`
	FeeInfo     string             `json:"fee_info"`
	CoverImages []string           `json:"cover_images"`
	FishSpecies []string           `json:"fish_species"`
	AISummary   string             `json:"ai_summary"`
}

// CreateSpot 创建钓点（管理员功能）
func (h *SpotHandler) CreateSpot(c *gin.Context) {
	// TODO: 添加管理员权限检查
	
	var req CreateSpotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	spot := &models.Spot{
		Name: req.Name,
		Location: models.Point{
			Latitude:  req.Latitude,
			Longitude: req.Longitude,
		},
		CityCode:    req.CityCode,
		SpotType:    req.SpotType,
		Address:     req.Address,
		ParkingInfo: req.ParkingInfo,
		FeeInfo:     req.FeeInfo,
		CoverImages: models.JSONArray(req.CoverImages),
		FishSpecies: models.JSONArray(req.FishSpecies),
		AISummary:   req.AISummary,
	}
	
	if err := h.spotService.CreateSpot(spot); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建钓点失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    spot,
	})
}

// GetSpotStats 获取钓点统计信息
func (h *SpotHandler) GetSpotStats(c *gin.Context) {
	stats, err := h.spotService.GetSpotStats()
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