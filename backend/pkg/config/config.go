package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Kubernetes KubernetesConfig `mapstructure:"kubernetes"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type KubernetesConfig struct {
	InCluster  bool   `mapstructure:"inCluster"`
	KubeConfig string `mapstructure:"kubeConfig"`
	// 限制可访问的命名空间，空列表表示全部
	AllowedNamespaces []string `mapstructure:"allowedNamespaces"`
}

var cfg *Config

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// 设置默认值
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("kubernetes.inCluster", false)
	viper.SetDefault("kubernetes.kubeConfig", "")
	// 设置默认值为空列表
	viper.SetDefault("kubernetes.allowedNamespaces", []string{})

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	cfg = &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func Get() *Config {
	return cfg
}
