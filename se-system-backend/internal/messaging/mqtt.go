package messaging

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"smart-home-system/se-system-backend/internal/config"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// MQTTClient 封装 MQTT Broker 连接与在线调试所需的最小能力。
type MQTTClient struct {
	client           mqtt.Client
	brokerURL        string
	connectTimeout   time.Duration
	operationTimeout time.Duration
}

// MQTTMessage 描述一次真实订阅收到的 Broker 消息。
type MQTTMessage struct {
	Topic      string
	Payload    string
	ReceivedAt time.Time
}

// NewMQTTClient 创建 MQTT 客户端；未开启时返回 nil，保持测试和未部署环境可运行。
func NewMQTTClient(cfg config.MQTTConfig) (*MQTTClient, error) {
	if !cfg.Enabled {
		return nil, nil
	}

	options := mqtt.NewClientOptions().
		AddBroker(strings.TrimSpace(cfg.BrokerURL)).
		SetClientID(strings.TrimSpace(cfg.ClientID)).
		SetCleanSession(true).
		SetAutoReconnect(true).
		SetConnectRetry(false).
		SetConnectTimeout(cfg.ConnectTimeout)
	if strings.TrimSpace(cfg.Username) != "" {
		options.SetUsername(cfg.Username)
		options.SetPassword(cfg.Password)
	}

	client := mqtt.NewClient(options)
	token := client.Connect()
	if !token.WaitTimeout(cfg.ConnectTimeout) {
		return nil, fmt.Errorf("连接 MQTT Broker 超时")
	}
	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("连接 MQTT Broker 失败: %w", err)
	}

	return &MQTTClient{
		client:           client,
		brokerURL:        strings.TrimSpace(cfg.BrokerURL),
		connectTimeout:   cfg.ConnectTimeout,
		operationTimeout: cfg.OperationTimeout,
	}, nil
}

// BrokerURL 返回当前后端实际连接的 Broker 地址。
func (c *MQTTClient) BrokerURL() string {
	if c == nil {
		return ""
	}
	return c.brokerURL
}

// Ping 通过真实连接状态与一次受控重连验证 Broker 是否可用。
func (c *MQTTClient) Ping(ctx context.Context) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("MQTT Broker 未配置")
	}
	if c.client.IsConnected() {
		return nil
	}

	done := make(chan error, 1)
	go func() {
		token := c.client.Connect()
		if !token.WaitTimeout(c.connectTimeout) {
			done <- fmt.Errorf("连接 MQTT Broker 超时")
			return
		}
		done <- token.Error()
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("连接 MQTT Broker 已取消: %w", ctx.Err())
	case err := <-done:
		if err != nil {
			return fmt.Errorf("连接 MQTT Broker 失败: %w", err)
		}
		return nil
	}
}

// Publish 向真实 Broker 发布消息，并等待 QoS 1 回执。
func (c *MQTTClient) Publish(ctx context.Context, topic string, payload string) error {
	if err := c.Ping(ctx); err != nil {
		return err
	}

	token := c.client.Publish(strings.TrimSpace(topic), 1, false, payload)
	if !token.WaitTimeout(c.operationTimeout) {
		return fmt.Errorf("MQTT 消息发布超时")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("MQTT 消息发布失败: %w", err)
	}
	return nil
}

// SubscribeOnce 真实订阅指定 Topic，并在限定时间内等待首条消息。
func (c *MQTTClient) SubscribeOnce(ctx context.Context, topic string) (*MQTTMessage, error) {
	if err := c.Ping(ctx); err != nil {
		return nil, err
	}

	messageCh := make(chan MQTTMessage, 1)
	var unsubscribeOnce sync.Once
	unsubscribe := func() {
		unsubscribeOnce.Do(func() {
			token := c.client.Unsubscribe(strings.TrimSpace(topic))
			token.WaitTimeout(c.operationTimeout)
		})
	}
	defer unsubscribe()

	token := c.client.Subscribe(strings.TrimSpace(topic), 1, func(_ mqtt.Client, message mqtt.Message) {
		select {
		case messageCh <- MQTTMessage{Topic: message.Topic(), Payload: string(message.Payload()), ReceivedAt: time.Now()}:
		default:
		}
	})
	if !token.WaitTimeout(c.operationTimeout) {
		return nil, fmt.Errorf("MQTT Topic 订阅超时")
	}
	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("MQTT Topic 订阅失败: %w", err)
	}

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("等待 MQTT 订阅消息失败: %w", ctx.Err())
	case message := <-messageCh:
		return &message, nil
	case <-time.After(c.operationTimeout):
		return nil, fmt.Errorf("订阅成功，但在 %s 内未收到消息", c.operationTimeout)
	}
}

// Close 释放 MQTT 网络连接。
func (c *MQTTClient) Close() {
	if c == nil || c.client == nil {
		return
	}
	c.client.Disconnect(250)
}
