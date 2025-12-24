package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	v1 "github.com/hik/data-veil/internal/api/v1"
	"github.com/hik/data-veil/internal/repository"
	"github.com/hik/data-veil/internal/service"
	"github.com/hik/data-veil/pkg/utils"
	"go.uber.org/zap"
)

func main() {
	// 1. 加载配置
	if err := utils.LoadConfig(); err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// 2. 初始化日志
	if err := utils.InitLogger(utils.GlobalConfig.Log.Level, utils.GlobalConfig.Log.Filename); err != nil {
		panic(fmt.Sprintf("Failed to init logger: %v", err))
	}
	defer utils.Logger.Sync()

	utils.Logger.Info("Starting DataVeil Server...", zap.Int("port", utils.GlobalConfig.Server.Port))

	// 3. 初始化数据库
	if err := repository.InitDB(); err != nil {
		utils.Logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// 4. 初始化依赖 (DI)
	policyRepo := repository.NewPolicyRepository()
	policySvc := service.NewPolicyService(policyRepo)
	policyHandler := v1.NewPolicyHandler(policySvc)

	// 5. 配置 Web 服务
	gin.SetMode(utils.GlobalConfig.Server.Mode)
	r := gin.Default()

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := repository.DB.DB()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "db connection error"})
			return
		}

		if err := sqlDB.Ping(); err != nil {
			utils.Logger.Error("Health check failed: db unreachable", zap.Error(err))
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "component": "database"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": "0.1.0",
			"components": gin.H{
				"database": "connected",
			},
		})
	})

	// API 路由
	apiV1 := r.Group("/api/v1")
	{
		policies := apiV1.Group("/policies")
		{
			policies.POST("", policyHandler.Create)
			policies.GET("", policyHandler.List)
			policies.GET("/:id", policyHandler.Get)
			// policies.PUT("/:id", policyHandler.Update)
			// policies.DELETE("/:id", policyHandler.Delete)
		}
	}

	addr := fmt.Sprintf(":%d", utils.GlobalConfig.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 6. 启动服务 (Goroutine)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Logger.Fatal("Listen: %s\n", zap.Error(err))
		}
	}()

	// 7. 优雅停机 (Graceful Shutdown)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	utils.Logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		utils.Logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	utils.Logger.Info("Server exiting")
}
