package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"miyu/internal/config"
	"miyu/internal/repository"
	"miyu/internal/router"
	"miyu/internal/service"

	"github.com/sirupsen/logrus"
)

func main() {
	// 加载配置
	cfg := config.Load()
	
	// 初始化日志
	initLogger(cfg)
	
	logrus.Info("Starting Miyu API Server...")
	logrus.Infof("Environment: %s", cfg.Server.GinMode)
	logrus.Infof("Port: %s", cfg.Server.Port)
	
	// 初始化数据库连接
	database, err := repository.NewDatabase(cfg)
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}
	logrus.Info("Database connected successfully")
	
	// 初始化Redis连接
	redisClient, err := repository.NewRedisClient(cfg)
	if err != nil {
		logrus.Fatalf("Failed to connect to Redis: %v", err)
	}
	logrus.Info("Redis connected successfully")
	
	// 获取GORM数据库实例
	db := database.GetDB()
	
	// 创建Repository层
	userRepo := repository.NewUserRepository(db)
	spotRepo := repository.NewSpotRepository(db)
	guideRepo := repository.NewGuideRepository(db)
	catchRepo := repository.NewCatchRepository(db)
	favoriteRepo := repository.NewFavoriteRepository(db)
	
	// 创建Service层
	userService := service.NewUserService(userRepo, favoriteRepo, catchRepo)
	spotService := service.NewSpotService(spotRepo, favoriteRepo, catchRepo)
	guideService := service.NewGuideService(guideRepo, spotRepo)
	catchService := service.NewCatchService(catchRepo, spotRepo, userRepo)
	
	// 创建路由
	engine := router.SetupRoutes(spotService, catchService, userService, guideService, cfg)
	
	// 创建HTTP服务器
	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: engine,
		
		// 超时设置
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
		
		// 头部大小限制
		ReadHeaderTimeout: 5 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}
	
	// 启动服务器的goroutine
	go func() {
		logrus.Infof("Server starting on port %s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server failed to start: %v", err)
		}
	}()
	
	// 等待中断信号以优雅关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logrus.Info("Server is shutting down...")
	
	// 给服务器30秒时间完成正在处理的请求
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	// 关闭HTTP服务器
	if err := server.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}
	
	// 关闭数据库连接
	if err := database.Close(); err != nil {
		logrus.Errorf("Failed to close database connection: %v", err)
	} else {
		logrus.Info("Database connection closed")
	}
	
	// 关闭Redis连接
	if err := redisClient.Close(); err != nil {
		logrus.Errorf("Failed to close Redis connection: %v", err)
	} else {
		logrus.Info("Redis connection closed")
	}
	
	logrus.Info("Server shutdown completed")
}

// initLogger 初始化日志配置
func initLogger(cfg *config.Config) {
	// 设置日志级别
	switch cfg.Log.Level {
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "warn":
		logrus.SetLevel(logrus.WarnLevel)
	case "error":
		logrus.SetLevel(logrus.ErrorLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}
	
	// 设置日志格式
	switch cfg.Log.Format {
	case "json":
		logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	case "text":
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	default:
		if cfg.Server.GinMode == "release" {
			logrus.SetFormatter(&logrus.JSONFormatter{
				TimestampFormat: "2006-01-02 15:04:05",
			})
		} else {
			logrus.SetFormatter(&logrus.TextFormatter{
				FullTimestamp:   true,
				TimestampFormat: "2006-01-02 15:04:05",
				ForceColors:     true,
			})
		}
	}
	
	// 设置输出目标（这里简单使用标准输出，实际项目中可能需要文件输出）
	logrus.SetOutput(os.Stdout)
	
	// 在生产环境中，可能需要设置文件输出
	if cfg.Server.GinMode == "release" {
		// TODO: 配置文件日志输出
		// file, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		// if err != nil {
		//     log.Fatalln("Failed to open log file:", err)
		// }
		// logrus.SetOutput(file)
	}
}

// printStartupBanner 打印启动横幅
func printStartupBanner(cfg *config.Config) {
	banner := `
	 __  __ _            
	|  \/  (_)_   _ _   _ 
	| |\/| | | | | | | | |
	| |  | | | |_| | |_| |
	|_|  |_|_|\__, |\__,_|
	          |___/       
	
	觅渔 - 钓鱼爱好者的智能助手
	`
	
	fmt.Println(banner)
	fmt.Printf("Version: %s\n", "1.0.0")
	fmt.Printf("Environment: %s\n", cfg.Server.GinMode)
	fmt.Printf("Port: %s\n", cfg.Server.Port)
	fmt.Printf("Database: %s:%s/%s\n", cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)
	fmt.Printf("Redis: %s:%s\n", cfg.Redis.Host, cfg.Redis.Port)
	fmt.Println("----------------------------------------")
}

// checkDependencies 检查依赖服务
func checkDependencies(cfg *config.Config) error {
	logrus.Info("Checking dependencies...")
	
	// 检查数据库连接
	database, err := repository.NewDatabase(cfg)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	
	// 测试数据库查询
	if err := database.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}
	database.Close()
	
	// 检查Redis连接
	redisClient, err := repository.NewRedisClient(cfg)
	if err != nil {
		return fmt.Errorf("redis connection failed: %w", err)
	}
	
	// 测试Redis连接
	if err := redisClient.Ping(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}
	redisClient.Close()
	
	logrus.Info("All dependencies are healthy")
	return nil
}

// init 初始化函数
func init() {
	// 设置时区
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		log.Printf("Failed to set timezone: %v", err)
	} else {
		time.Local = loc
	}
}