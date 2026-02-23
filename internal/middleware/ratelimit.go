package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter 限流器
type RateLimiter struct {
	mu       sync.RWMutex
	visitors map[string]*visitor
	rate     int           // 每秒允许的请求数
	burst    int           // 突发请求数
	cleanup  time.Duration // 清理间隔
}

// visitor 访问者信息
type visitor struct {
	tokens    int       // 当前令牌数
	lastSeen  time.Time // 最后访问时间
	createdAt time.Time // 创建时间
}

// NewRateLimiter 创建限流器
func NewRateLimiter(rate, burst int) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		rate:     rate,
		burst:    burst,
		cleanup:  time.Minute * 3, // 3分钟清理一次
	}
	
	// 启动清理协程
	go rl.cleanupVisitors()
	
	return rl
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	v, exists := rl.visitors[ip]
	if !exists {
		// 新访问者，初始化令牌桶
		rl.visitors[ip] = &visitor{
			tokens:    rl.burst - 1, // 消耗一个令牌
			lastSeen:  time.Now(),
			createdAt: time.Now(),
		}
		return true
	}
	
	// 更新令牌数
	now := time.Now()
	elapsed := now.Sub(v.lastSeen)
	tokensToAdd := int(elapsed.Seconds()) * rl.rate
	
	v.tokens += tokensToAdd
	if v.tokens > rl.burst {
		v.tokens = rl.burst
	}
	
	v.lastSeen = now
	
	// 检查是否有足够的令牌
	if v.tokens > 0 {
		v.tokens--
		return true
	}
	
	return false
}

// cleanupVisitors 清理过期的访问者
func (rl *RateLimiter) cleanupVisitors() {
	for {
		time.Sleep(rl.cleanup)
		
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if time.Since(v.lastSeen) > rl.cleanup {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// GetVisitorCount 获取当前访问者数量
func (rl *RateLimiter) GetVisitorCount() int {
	rl.mu.RLock()
	defer rl.mu.RUnlock()
	return len(rl.visitors)
}

// 全局限流器实例
var (
	globalLimiter *RateLimiter
	userLimiter   *RateLimiter
	apiLimiter    *RateLimiter
	onceLimiter   sync.Once
)

// initLimiters 初始化限流器
func initLimiters() {
	onceLimiter.Do(func() {
		// 全局限流：每秒100个请求，突发200
		globalLimiter = NewRateLimiter(100, 200)
		
		// 用户限流：每秒10个请求，突发20
		userLimiter = NewRateLimiter(10, 20)
		
		// API限流：每秒50个请求，突发100
		apiLimiter = NewRateLimiter(50, 100)
	})
}

// GlobalRateLimitMiddleware 全局限流中间件
func GlobalRateLimitMiddleware() gin.HandlerFunc {
	initLimiters()
	
	return func(c *gin.Context) {
		ip := getClientIP(c)
		
		if !globalLimiter.Allow(ip) {
			c.Header("X-RateLimit-Limit", strconv.Itoa(globalLimiter.rate))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Second).Unix(), 10))
			
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    1,
				"message": "请求过于频繁，请稍后再试",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// UserRateLimitMiddleware 用户限流中间件
func UserRateLimitMiddleware() gin.HandlerFunc {
	initLimiters()
	
	return func(c *gin.Context) {
		// 获取用户标识（优先使用用户ID，否则使用IP）
		var identifier string
		if userID, exists := c.Get("user_id"); exists {
			identifier = fmt.Sprintf("user_%d", userID.(uint))
		} else {
			identifier = fmt.Sprintf("ip_%s", getClientIP(c))
		}
		
		if !userLimiter.Allow(identifier) {
			c.Header("X-RateLimit-Limit", strconv.Itoa(userLimiter.rate))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Second).Unix(), 10))
			
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    1,
				"message": "操作过于频繁，请稍后再试",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// APIRateLimitMiddleware API限流中间件
func APIRateLimitMiddleware() gin.HandlerFunc {
	initLimiters()
	
	return func(c *gin.Context) {
		ip := getClientIP(c)
		
		if !apiLimiter.Allow(ip) {
			c.Header("X-RateLimit-Limit", strconv.Itoa(apiLimiter.rate))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Second).Unix(), 10))
			
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    1,
				"message": "API调用过于频繁，请稍后再试",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// CustomRateLimitMiddleware 自定义限流中间件
func CustomRateLimitMiddleware(rate, burst int) gin.HandlerFunc {
	limiter := NewRateLimiter(rate, burst)
	
	return func(c *gin.Context) {
		ip := getClientIP(c)
		
		if !limiter.Allow(ip) {
			c.Header("X-RateLimit-Limit", strconv.Itoa(rate))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Second).Unix(), 10))
			
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    1,
				"message": "请求过于频繁，请稍后再试",
				"data":    nil,
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// UploadRateLimitMiddleware 上传限流中间件（更严格）
func UploadRateLimitMiddleware() gin.HandlerFunc {
	// 上传限流：每秒2个请求，突发5个
	return CustomRateLimitMiddleware(2, 5)
}

// SearchRateLimitMiddleware 搜索限流中间件
func SearchRateLimitMiddleware() gin.HandlerFunc {
	// 搜索限流：每秒5个请求，突发10个
	return CustomRateLimitMiddleware(5, 10)
}

// getClientIP 获取客户端IP
func getClientIP(c *gin.Context) string {
	// 优先检查X-Forwarded-For头
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For可能包含多个IP，取第一个
		if ip := net.ParseIP(xff); ip != nil {
			return xff
		}
	}
	
	// 检查X-Real-IP头
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		if ip := net.ParseIP(xri); ip != nil {
			return xri
		}
	}
	
	// 使用RemoteAddr
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}
	
	return ip
}

// GetRateLimiterStats 获取限流器统计信息
func GetRateLimiterStats() map[string]int {
	initLimiters()
	
	return map[string]int{
		"global_visitors": globalLimiter.GetVisitorCount(),
		"user_visitors":   userLimiter.GetVisitorCount(),
		"api_visitors":    apiLimiter.GetVisitorCount(),
	}
}