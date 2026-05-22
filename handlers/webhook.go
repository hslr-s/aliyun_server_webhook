package handlers

import (
	"net/http"

	"aliyun_server_webhook/config"
	"aliyun_server_webhook/utils"

	"github.com/gin-gonic/gin"
)

// RestartRequest 重启请求结构
type RestartRequest struct {
	InstanceName string `json:"instance_name" binding:"required"`
	Password     string `json:"password"` // 验证密码，如果实例配置了密码则必填
}

// WebhookHandler webhook处理器
type WebhookHandler struct {
	Config *config.Config
}

// NewWebhookHandler 创建新的webhook处理器
func NewWebhookHandler(cfg *config.Config) *WebhookHandler {
	return &WebhookHandler{
		Config: cfg,
	}
}

// HandleRestart 处理重启webhook
func (h *WebhookHandler) HandleRestart(c *gin.Context) {
	var req RestartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// 查找对应的实例配置
	var instanceConfig *config.InstanceConfig
	for _, instance := range h.Config.Aliyun.Instances {
		if instance.Name == req.InstanceName {
			instanceConfig = &instance
			break
		}
	}

	if instanceConfig == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Instance not found: " + req.InstanceName,
		})
		return
	}

	// 验证密码（如果实例配置了密码）
	if instanceConfig.Password != "" && instanceConfig.Password != req.Password {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid password",
		})
		return
	}

	// 根据实例类型调用不同的重启函数
	var err error
	switch instanceConfig.Type {
	case "ecs":
		err = utils.RebootECSInstance(
			h.Config.Aliyun.AccessKeyID,
			h.Config.Aliyun.AccessKeySecret,
			h.Config.Aliyun.RegionID,
			instanceConfig.InstanceID,
			instanceConfig.ForceReboot,
		)
	case "lightweight":
		err = utils.RebootLightweightInstance(
			h.Config.Aliyun.AccessKeyID,
			h.Config.Aliyun.AccessKeySecret,
			h.Config.Aliyun.RegionID,
			instanceConfig.InstanceID,
		)
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unsupported instance type: " + instanceConfig.Type,
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to restart instance: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Instance restart initiated",
		"instance": req.InstanceName,
		"type":     instanceConfig.Type,
	})
}