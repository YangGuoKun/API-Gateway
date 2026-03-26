package main

import (
	"log"

	"github.com/gkyang/api-gateway/internal/config"
	"github.com/gkyang/api-gateway/internal/server"
)

func main() {
	//1. 加载配置文件
	cfg, err := config.LoadConfig("configs/gateway.yaml")
	if err != nil {
		log.Fatalf("❌ Load config failed: %v", err)
	}

	// 2. 从ETCD加载配置（优先级高于本地）
	var finalCfg *config.Config
	if len(cfg.Etcd.Endpoints) > 0 {
		etcdClient, err := config.NewClient(cfg.Etcd)
		if err != nil {
			log.Printf("⚠️  Load from ETCD failed, use local config: %v", err)
			// finalCfg = cfg
		} else {
			finalCfg, err = etcdClient.LoadConfigFromEtcd()
			if err != nil {
				log.Printf("⚠️  Load from ETCD failed, use local config: %v", err)
				// finalCfg = cfg
			}
			defer etcdClient.Close()
		}
	} else {
		finalCfg = cfg
	}

	//2. 启动网关服务
	server.Run(finalCfg)
}
