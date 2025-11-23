package config

import (
	"os"
	"log"
	"flag"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct 
{
	Env string `yaml:"env"`
	StoragePath string `yaml:"storage_path"`
	HttpServer struct 
	{
		Addr string `yaml:"address"`
	} `yaml:"http_server"`
}



func MustLoad() *Config
{
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")

	if configPath == ""
	{
		flags := flag.String("config", "", "config file path")
		flag.Parse()
		configPath = *flags

		if configPath == ""
		{
			log.Fatal("config file path not provided")
		}
	}

	if _ , err := os.Stat(configPath); os.IsNotExist(err)
	{
		log.Fatalf("config file does not exist: %s", configPath)
	}

	var cfg Config

	cleanenv.ReadConfig(configPath, &cfg)

	if err != nil 
	{
		log.Fatalf("failed to load config: %s", err.Error())
	}

	return &cfg

}