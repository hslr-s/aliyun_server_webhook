package utils

import (
	"fmt"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
)

// RebootECSInstance 重启ECS实例
func RebootECSInstance(accessKeyID, accessKeySecret, regionID, instanceID string) error {
	// 创建ECS客户端
	client, err := ecs.NewClientWithAccessKey(regionID, accessKeyID, accessKeySecret)
	if err != nil {
		return fmt.Errorf("failed to create ECS client: %w", err)
	}

	// 创建重启请求
	request := ecs.CreateRebootInstanceRequest()
	request.InstanceId = instanceID
	request.ForceStop = "false"

	// 发送请求
	response, err := client.RebootInstance(request)
	if err != nil {
		return fmt.Errorf("failed to reboot instance: %w", err)
	}

	if !response.IsSuccess() {
		return fmt.Errorf("reboot request failed: %s", response.GetHttpContentString())
	}

	return nil
}

// RebootLightweightInstance 重启轻量云实例（预留接口）
func RebootLightweightInstance(accessKeyID, accessKeySecret, regionID, instanceID string) error {
	// TODO: 实现轻量云实例重启
	// 阿里云轻量云API可能不同，这里预留接口
	return fmt.Errorf("lightweight instance reboot not implemented yet")
}