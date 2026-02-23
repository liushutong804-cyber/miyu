package handler

import (
	"net/http"
	"strconv"

	"miyu/internal/models"
	"miyu/internal/service"

	"github.com/gin-gonic/gin"
)

type GuideHandler struct {
	guideService *service.GuideService
}

func NewGuideHandler(guideService *service.GuideService) *GuideHandler {
	return &GuideHandler{
		guideService: guideService,
	}
}

// GetGuideBySpotID 根据钓点ID获取攻略
func (h *GuideHandler) GetGuideBySpotID(c *gin.Context) {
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
	
	guide, err := h.guideService.GetGuideBySpotID(uint(spotID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取攻略失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    guide,
	})
}

// GetGuideByID 根据ID获取攻略
func (h *GuideHandler) GetGuideByID(c *gin.Context) {
	guideIDStr := c.Param("id")
	guideID, err := strconv.ParseUint(guideIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的攻略ID",
			"data":    nil,
		})
		return
	}
	
	guide, err := h.guideService.GetGuideByID(uint(guideID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取攻略失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    guide,
	})
}

// SearchGuides 搜索攻略
func (h *GuideHandler) SearchGuides(c *gin.Context) {
	keyword := c.Query("q")
	spotTypeStr := c.Query("spot_type")
	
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
	
	result, err := h.guideService.SearchGuides(keyword, spotType, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "搜索攻略失败",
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

// GetPopularGuides 获取热门攻略
func (h *GuideHandler) GetPopularGuides(c *gin.Context) {
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	
	result, err := h.guideService.GetPopularGuides(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取热门攻略失败",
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

// GetRecentGuides 获取最新攻略
func (h *GuideHandler) GetRecentGuides(c *gin.Context) {
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	
	result, err := h.guideService.GetRecentGuides(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取最新攻略失败",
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

// GetGuidesByCity 根据城市获取攻略
func (h *GuideHandler) GetGuidesByCity(c *gin.Context) {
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
	
	result, err := h.guideService.GetGuidesByCity(cityCode, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取城市攻略失败",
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

// GetGuidesByRodLength 根据竿长获取攻略
func (h *GuideHandler) GetGuidesByRodLength(c *gin.Context) {
	rodLength := c.Query("rod_length")
	if rodLength == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请指定竿长",
			"data":    nil,
		})
		return
	}
	
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	
	result, err := h.guideService.GetGuidesByRodLength(rodLength, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取攻略失败",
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

// GetGuidesByBaitType 根据饵料类型获取攻略
func (h *GuideHandler) GetGuidesByBaitType(c *gin.Context) {
	baitType := c.Query("bait_type")
	if baitType == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请指定饵料类型",
			"data":    nil,
		})
		return
	}
	
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}
	
	result, err := h.guideService.GetGuidesByBaitType(baitType, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取攻略失败",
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

// CreateSpotGuideRequest 创建钓点攻略请求
type CreateSpotGuideRequest struct {
	SpotID         uint                     `json:"spot_id" binding:"required"`
	RodLength      string                   `json:"rod_length"`
	MainLine       string                   `json:"main_line"`
	SubLine        string                   `json:"sub_line"`
	FloatType      string                   `json:"float_type"`
	HookSpec       string                   `json:"hook_spec"`
	BaitRecipes    map[string]interface{}   `json:"bait_recipes"`
	PositionAdvice string                   `json:"position_advice"`
	Checklist      []string                 `json:"checklist"`
}

// CreateSpotGuide 创建钓点攻略
func (h *GuideHandler) CreateSpotGuide(c *gin.Context) {
	// TODO: 添加权限检查（管理员或高级用户）
	
	var req CreateSpotGuideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	guide := &models.SpotGuide{
		SpotID:           req.SpotID,
		RodLength:        req.RodLength,
		MainLine:         req.MainLine,
		SubLine:          req.SubLine,
		FloatType:        req.FloatType,
		HookSpec:         req.HookSpec,
		BaitRecipes:      models.JSONObject(req.BaitRecipes),
		PositionAdvice:   req.PositionAdvice,
		Checklist:        models.JSONArray(req.Checklist),
		GenerationSource: models.GenerationSourceManual,
		Reviewed:         false,
	}
	
	if err := h.guideService.CreateSpotGuide(guide); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建攻略失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    guide,
	})
}

// UpdateSpotGuide 更新钓点攻略
func (h *GuideHandler) UpdateSpotGuide(c *gin.Context) {
	// TODO: 添加权限检查
	
	guideIDStr := c.Param("id")
	guideID, err := strconv.ParseUint(guideIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的攻略ID",
			"data":    nil,
		})
		return
	}
	
	var req CreateSpotGuideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	guide := &models.SpotGuide{
		BaseModel:        models.BaseModel{ID: uint(guideID)},
		SpotID:           req.SpotID,
		RodLength:        req.RodLength,
		MainLine:         req.MainLine,
		SubLine:          req.SubLine,
		FloatType:        req.FloatType,
		HookSpec:         req.HookSpec,
		BaitRecipes:      models.JSONObject(req.BaitRecipes),
		PositionAdvice:   req.PositionAdvice,
		Checklist:        models.JSONArray(req.Checklist),
	}
	
	if err := h.guideService.UpdateSpotGuide(guide); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "更新攻略失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
		"data":    guide,
	})
}

// DeleteSpotGuide 删除钓点攻略
func (h *GuideHandler) DeleteSpotGuide(c *gin.Context) {
	// TODO: 添加权限检查
	
	guideIDStr := c.Param("id")
	guideID, err := strconv.ParseUint(guideIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的攻略ID",
			"data":    nil,
		})
		return
	}
	
	if err := h.guideService.DeleteSpotGuide(uint(guideID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "删除攻略失败",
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

// GenerateAIGuide 生成AI攻略
func (h *GuideHandler) GenerateAIGuide(c *gin.Context) {
	// TODO: 添加权限检查
	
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
	
	guide, err := h.guideService.GenerateAIGuide(uint(spotID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "生成攻略失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "生成成功",
		"data":    guide,
	})
}

// ReviewGuideRequest 审核攻略请求
type ReviewGuideRequest struct {
	Approved bool `json:"approved" binding:"required"`
}

// ReviewGuide 审核攻略
func (h *GuideHandler) ReviewGuide(c *gin.Context) {
	// TODO: 添加管理员权限检查
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	guideIDStr := c.Param("id")
	guideID, err := strconv.ParseUint(guideIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的攻略ID",
			"data":    nil,
		})
		return
	}
	
	var req ReviewGuideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}
	
	if err := h.guideService.ReviewGuide(uint(guideID), userID.(uint), req.Approved); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "审核失败",
			"data":    nil,
		})
		return
	}
	
	message := "审核通过"
	if !req.Approved {
		message = "审核拒绝"
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": message,
		"data":    nil,
	})
}

// GetUnreviewedGuides 获取未审核的攻略
func (h *GuideHandler) GetUnreviewedGuides(c *gin.Context) {
	// TODO: 添加管理员权限检查
	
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
	
	result, err := h.guideService.GetUnreviewedGuides(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取未审核攻略失败",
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

// GetGuideStats 获取攻略统计信息
func (h *GuideHandler) GetGuideStats(c *gin.Context) {
	stats, err := h.guideService.GetGuideStats()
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