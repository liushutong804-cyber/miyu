package handler

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"miyu/internal/config"
	"miyu/internal/models"
	"miyu/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	userService *service.UserService
	config      *config.Config
}

func NewAuthHandler(userService *service.UserService, config *config.Config) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		config:      config,
	}
}

// WeChatLoginRequest 微信登录请求
type WeChatLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

// WeChatLoginResponse 微信登录响应
type WeChatLoginResponse struct {
	Token    string      `json:"token"`
	User     models.User `json:"user"`
	IsNewUser bool       `json:"is_new_user"`
}

// WeChatLogin 微信登录
func (h *AuthHandler) WeChatLogin(c *gin.Context) {
	var req WeChatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误",
			"data":    nil,
		})
		return
	}

	// TODO: 实际项目中这里应该调用微信API获取用户信息
	// Mock 模式仅在开发环境下允许
	ginMode := os.Getenv("GIN_MODE")
	enableMock := os.Getenv("ENABLE_MOCK_LOGIN")
	isMockAllowed := ginMode == "" || ginMode == "debug" || enableMock == "true"

	if !isMockAllowed {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"code":    1,
			"message": "微信登录服务暂不可用",
			"data":    nil,
		})
		return
	}

	openID := fmt.Sprintf("mock_openid_%s_%d", req.Code, time.Now().Unix())
	
	// 检查用户是否存在
	user, err := h.userService.GetUserByOpenID(openID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "服务器内部错误",
			"data":    nil,
		})
		return
	}
	
	isNewUser := false
	if user == nil {
		// 创建新用户
		user = &models.User{
			OpenID:    openID,
			Nickname:  "钓友" + req.Code,
			AvatarURL: "https://example.com/default-avatar.png",
			City:      "武汉",
			FishingLevel: models.FishingLevelBeginner,
		}
		
		if err := h.userService.CreateUser(user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    1,
				"message": "创建用户失败",
				"data":    nil,
			})
			return
		}
		isNewUser = true
	} else {
		// 更新最后登录时间
		if err := h.userService.UpdateUserLastLogin(user.ID); err != nil {
			// 不影响主流程，只记录日志
		}
	}
	
	// 生成JWT token
	token, err := h.generateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "生成token失败",
			"data":    nil,
		})
		return
	}
	
	response := WeChatLoginResponse{
		Token:     token,
		User:      *user,
		IsNewUser: isNewUser,
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "登录成功",
		"data":    response,
	})
}

// RefreshToken 刷新token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	// 生成新的token
	token, err := h.generateToken(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "生成token失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "刷新成功",
		"data": gin.H{
			"token": token,
		},
	})
}

// GetProfile 获取当前用户信息
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未授权",
			"data":    nil,
		})
		return
	}
	
	profile, err := h.userService.GetUserProfile(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取用户信息失败",
			"data":    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "成功",
		"data":    profile,
	})
}

// Logout 登出
func (h *AuthHandler) Logout(c *gin.Context) {
	// JWT是无状态的，不需要服务端处理
	// 实际应用中可能需要将token加入黑名单
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "登出成功",
		"data":    nil,
	})
}

// generateToken 生成JWT token
func (h *AuthHandler) generateToken(userID uint) (string, error) {
	// 创建claims
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(h.config.GetJWTExpiration()).Unix(),
		"iat":     time.Now().Unix(),
	}
	
	// 创建token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	// 签名
	tokenString, err := token.SignedString([]byte(h.config.JWT.Secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	
	return tokenString, nil
}

// ParseToken 解析JWT token
func (h *AuthHandler) ParseToken(tokenString string) (uint, error) {
	// 解析token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(h.config.JWT.Secret), nil
	})
	
	if err != nil {
		return 0, fmt.Errorf("failed to parse token: %w", err)
	}
	
	// 验证claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			return 0, fmt.Errorf("invalid user_id in token")
		}
		return uint(userIDFloat), nil
	}
	
	return 0, fmt.Errorf("invalid token")
}