package config

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pkg/errors"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// EtcdConfig etcd客户端配置
type EtcdConfig struct {
	Endpoints []string      `json:"endpoints"` // etcd节点地址列表，多个节点用逗号分隔
	Prefix    string        `json:"prefix"`    // etcd前缀，默认值字符串"/api-gateway/config"
	Timeout   time.Duration `json:"timeout"`   // etcd连接超时时间
}

// ETCDClient etcd客户端封装
type EtcdClient struct {
	client  *clientv3.Client // etcd客户端实例
	prefix  string
	timeout time.Duration
}

// NewETcdClient 创建一个新的 etcd 客户端实例
func NewClient(config EtcdConfig) (*EtcdClient, error) {
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   config.Endpoints,
		DialTimeout: config.Timeout,
	})
	if err != nil {
		return nil, err
	}

	return &EtcdClient{
		client:  client,
		prefix:  config.Prefix,
		timeout: config.Timeout,
	}, nil
}

// LoadConfigFromEtcd 从ETCD加载配置
func (e *EtcdClient) LoadConfigFromEtcd() (*Config, error) {
	// 设置超时时间
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	// 从ETCD获取配置
	resp, err := e.client.Get(ctx, e.prefix)
	if err != nil {
		return nil, errors.Wrap(err, "etcd get config failed")
	}

	// 无配置返回空
	if len(resp.Kvs) == 0 {
		return nil, errors.New("config not found in etcd")
	}

	// 解析JSON配置为Config结构体
	var cfg Config
	err = json.Unmarshal(resp.Kvs[0].Value, &cfg)
	if err != nil {
		return nil, errors.Wrap(err, "unmarshal etcd config failed")
	}
	fmt.Printf("从ETCD加载配置: %v\n", cfg)

	return &cfg, nil
}

// WatchConfigChange 监听ETCD配置变化
func (e *EtcdClient) WatchConfigChange(chanCfg chan<- *Config) error {
	// 持续监听配置节点
	watchChan := e.client.Watch(context.Background(), e.prefix)

	// 循环处理监听事件
	for watchResp := range watchChan {
		for _, event := range watchResp.Events {
			// 只处理PUT事件（配置更新）
			if event.Type == clientv3.EventTypePut {
				var newCfg Config
				err := json.Unmarshal(event.Kv.Value, &newCfg)
				if err != nil {
					continue // 解析失败则忽略
				}
				// 将新配置发送到通道
				chanCfg <- &newCfg
			}
		}
	}

	return nil
}

// Close 关闭ETCD客户端
func (e *EtcdClient) Close() error {
	return e.client.Close()
}
