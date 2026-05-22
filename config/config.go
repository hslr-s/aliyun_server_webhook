package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构
type Config struct {
	Server ServerConfig `yaml:"server"`
	Aliyun AliyunConfig `yaml:"aliyun"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int `yaml:"port"`
}

// AliyunConfig 阿里云配置
type AliyunConfig struct {
	AccessKeyID     string           `yaml:"access_key_id"`
	AccessKeySecret string           `yaml:"access_key_secret"`
	Instances       []InstanceConfig `yaml:"instances"`
}

// InstanceConfig 实例配置
type InstanceConfig struct {
	Name        string `yaml:"name"`
	InstanceID  string `yaml:"instance_id"`
	RegionID    string `yaml:"region_id"`    // 实例所在地域
	Type        string `yaml:"type"`         // ecs 或 lightweight
	Password    string `yaml:"password"`     // webhook 验证密码，为空则不验证
	ForceReboot bool   `yaml:"force_reboot"` // 是否强制重启，默认 false
}

// LoadConfig 从文件加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// GenerateDefaultConfig 生成默认配置文件
func GenerateDefaultConfig(path string) error {
	defaultConfig := Config{
		Server: ServerConfig{
			Port: 3026,
		},
		Aliyun: AliyunConfig{
			AccessKeyID:     "your_access_key_id",
			AccessKeySecret: "your_access_key_secret",
			Instances: []InstanceConfig{
				{
					Name:        "my-ecs-server",
					InstanceID:  "i-xxxxxxxxxxxxxxxx",
					RegionID:    "cn-hangzhou",       // 实例所在地域
					Type:        "ecs",
					Password:    "your_password",     // 留空则不验证密码
					ForceReboot: false,               // true 为强制重启，false 为普通重启
				},
			},
		},
	}

	data, err := yaml.Marshal(&defaultConfig)
	if err != nil {
		return fmt.Errorf("failed to marshal default config: %w", err)
	}

	// 确保目录存在
	dir := "conf"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write default config file: %w", err)
	}

	return nil
}
