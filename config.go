package zuum

import (
	"context"
	"log"
	"sync"

	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)


var (
	cfg *Config = nil
	cfgOnce sync.Once
)


type Config struct {
	TypesenseURL string `env:"TYPESENSE_URL"`
	TypesenseAPIKey string `env:"TYPESENSE_API_KEY"`
}



func loadConfig(){
	//load env
	if err := godotenv.Load(); err != nil {
		log.Fatalf("[*] godotenv error: %+v", err)
	}

	log.Println("[*] Loading config....")
	c := new(Config)
	if err := envconfig.Process(context.Background(), c); err != nil {
		log.Fatalf("[*] envconfig error: %+v", err)
	}

	log.Println("[*] Config loaded successfully")
	cfg = c;
}


func GetConfig() *Config {
	if cfg == nil {
		cfgOnce.Do(loadConfig)
	}

	return cfg;
}


