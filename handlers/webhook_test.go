package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"aliyun_server_webhook/config"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter(cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	handler := NewWebhookHandler(cfg)
	r.POST("/webhook/restart", handler.HandleRestart)
	return r
}

func TestHandleRestart_InstanceNotFound(t *testing.T) {
	cfg := &config.Config{
		Aliyun: config.AliyunConfig{
			Instances: []config.InstanceConfig{
				{Name: "test-instance", InstanceID: "i-123", Type: "ecs"},
			},
		},
	}

	router := setupRouter(cfg)

	body := map[string]string{"instance_name": "non-existent"}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/webhook/restart", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"], "Instance not found")
}

func TestHandleRestart_InvalidRequest(t *testing.T) {
	cfg := &config.Config{}
	router := setupRouter(cfg)

	// Missing required field
	body := map[string]string{"invalid": "data"}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/webhook/restart", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}