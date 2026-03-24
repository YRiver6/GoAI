package main

import (
	"GoAI/common/myredis"
	"GoAI/common/mysql"
	"GoAI/router"
	"fmt"
	"github.com/spf13/viper"
	"log"
)

func main() {
	// 1. 加载配置与基础组件
	if err := initAll(); err != nil {
		log.Fatalf("System init failed: %v", err)
	}

	// 2. 获取服务运行参数
	host := viper.GetString("server.host")
	port := viper.GetInt("server.port")

	// 3. 启动 HTTP 服务
	if err := StartServer(host, port); err != nil {
		log.Fatalf("Server start failed: %v", err)
	}
}

// StartServer 保持简洁
func StartServer(addr string, port int) error {
	r := router.InitRouter()
	fullAddr := fmt.Sprintf("%s:%d", addr, port)
	log.Printf("Server is running on %s", fullAddr)
	return r.Run(fullAddr)
}

// 将所有初始化逻辑收纳于此
func initAll() error {
	// --- Viper 配置 ---
	viper.AddConfigPath("./config")      // 相对路径更稳健
	viper.AddConfigPath("./GoAI/config") // 兼容不同目录启动
	viper.SetConfigName("application")
	viper.SetConfigType("yml")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("viper read config failed: %w", err)
	}
	log.Println("Viper config loaded success")

	// --- MySQL 初始化 ---
	if err := mysql.InitMysql(); err != nil {
		return fmt.Errorf("mysql init failed: %w", err)
	}
	log.Println("MySQL init success")

	// --- Redis 初始化 ---
	// 假设你的 myredis.Init() 没有返回 error，建议重构为返回 error
	myredis.Init()
	log.Println("Redis init success")

	// --- 其他组件 (如 RabbitMQ) ---
	// rabbitmq.Init()

	return nil
}

// 从数据库加载消息并初始化 AIHelperManager
//func readDataFromDB() error {
//	manager := aihelper.GetGlobalManager()
//	// 从数据库读取所有消息
//	msgs, err := message.GetAllMessages()
//	if err != nil {
//		return err
//	}
//	// 遍历数据库消息
//	for i := range msgs {
//		m := &msgs[i]
//		//默认openai模型
//		modelType := "1"
//		config := make(map[string]interface{})
//
//		// 创建对应的 AIHelper
//		helper, err := manager.GetOrCreateAIHelper(m.UserName, m.SessionID, modelType, config)
//		if err != nil {
//			log.Printf("[readDataFromDB] failed to create helper for user=%s session=%s: %v", m.UserName, m.SessionID, err)
//			continue
//		}
//		log.Println("readDataFromDB init:  ", helper.SessionID)
//		// 添加消息到内存中(不开启存储功能)
//		helper.AddMessage(m.Content, m.UserName, m.IsUser, false)
//	}
//
//	log.Println("AIHelperManager init success ")
//	return nil
//}
