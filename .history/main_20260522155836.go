package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"aliyun_server_webhook/config"
	"aliyun_server_webhook/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	configPath := "conf/config.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// 生成默认配置文件
		if err := config.GenerateDefaultConfig(configPath); err != nil {
			log.Fatalf("Failed to generate default config: %v", err)
		}
		fmt.Printf("Default config file generated at %s\n", configPath)
	}

	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化Gin引擎
	r := gin.Default()

	// 创建webhook处理器
	webhookHandler := handlers.NewWebhookHandler(cfg)

	// 注册路由
	r.POST("/webhook/restart", webhookHandler.HandleRestart)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func handleRestartWebhook(c *gin.Context) {
	// TODO: 实现webhook重启逻辑
	c.JSON(http.StatusOK, gin.H{
		"message": "Webhook received",
	})
}