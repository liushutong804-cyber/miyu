package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"miyu/internal/config"
	"miyu/internal/handler"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware(config *config.Config) gin.HandlerFunc {
	// 创建一个临时的handler来使用ParseToken方法
	tempHandler := handler.NewAuthHandler(nil, config)
	
	return func(c *gin.Context) {
		// 从Authorization header获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "缺少授权头",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		// 检查Bearer前缀
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "无效的授权头格式",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		// 提取token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "token不能为空",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		// 解析token
		userID, err := tempHandler.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "无效的token",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		// 将用户ID存储到上下文中
		c.Set("user_id", userID)
		c.Next()
	}
}

// OptionalAuthMiddleware 可选的JWT认证中间件（不强制要求认证）
func OptionalAuthMiddleware(config *config.Config) gin.HandlerFunc {
	tempHandler := handler.NewAuthHandler(nil, config)
	
	return func(c *gin.Context) {
		// 从Authorization header获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// 没有token，直接继续
			c.Next()
			return
		}
		
		// 检查Bearer前缀
		if !strings.HasPrefix(authHeader, "Bearer ") {
			// 格式错误，直接继续
			c.Next()
			return
		}
		
		// 提取token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			// token为空，直接继续
			c.Next()
			return
		}
		
		// 解析token
		userID, err := tempHandler.ParseToken(token)
		if err != nil {
			// token无效，直接继续（不设置user_id）
			c.Next()
			return
		}
		
		// 将用户ID存储到上下文中
		c.Set("user_id", userID)
		c.Next()
	}
}

// AdminMiddleware 管理员权限中间件
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "未授权",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		// TODO: 实现管理员权限检查
		// 这里应该查询数据库检查用户是否有管理员权限
		// 现在简化处理，假设用户ID为1的是管理员
		if userID.(uint) != 1 {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    1,
				"message": "权限不足",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// ReviewerMiddleware 审核员权限中间件
func ReviewerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "未授权",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		// TODO: 实现审核员权限检查
		// 现在简化处理，假设用户ID小于等于10的是审核员
		if userID.(uint) > 10 {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    1,
				"message": "权限不足",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// extractTokenFromHeader 从请求头中提取token
func extractTokenFromHeader(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("missing authorization header")
	}
	
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", fmt.Errorf("invalid authorization header format")
	}
	
	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		return "", fmt.Errorf("empty token")
	}
	
	return token, nil
}

// getUserIDFromContext 从上下文中获取用户ID
func getUserIDFromContext(c *gin.Context) (uint, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	
	userIDUint, ok := userID.(uint)
	if !ok {
		return 0, false
	}
	
	return userIDUint, true
}