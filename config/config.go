package config

import (
	"log"

	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}
type MysqlConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}
type ConfigYml struct {
	Server ServerConfig `mapstructure:"server"`
	Mysql  MysqlConfig  `mapstructure:"mysql"`
	Redis  RedisConfig  `mapstructure:"redis"`
}

var Config *ConfigYml

// InitConfig 初始化配置
func InitConfig() {
	// 设置配置文件路径
	viper.SetConfigFile("config/config.yaml")
	// 设置配置类型
	viper.SetConfigType("yaml")

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}

	// 将 yaml 映射到结构体
	Config = &ConfigYml{}
	if err := viper.Unmarshal(Config); err != nil {
		log.Fatalf("配置映射到结构体失败: %v", err)
	}

	log.Println("✅ 配置文件加载并映射成功！")
}
