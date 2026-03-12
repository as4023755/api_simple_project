package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type httpserver struct {
	Addr string `yaml:"address"`
}
type Config struct {
	Env          string `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	Storage_path string `yaml:"storage_path" env-required:"true"`
	httpserver   `yaml:"http_sever"`
}

func Mustload() *Config {
	var cpath string
	cpath = os.Getenv("CONFIG_PATH")
	if cpath == "" {
		flags := flag.String("config", "", "path to conf file")
		flag.Parse()
		cpath = *flags
		if cpath == "" {
			log.Fatal("congig path is not set")
		}
	}
	if _, err := os.Stat(cpath); os.IsNotExist(err) {
		log.Fatalf("config path does not exixt:%s", cpath)
	}
	var cfg Config
	err := cleanenv.ReadConfig(cpath, &cfg)
	if err != nil {
		log.Fatalf("cannot rad config file:%s", err.Error())
	}
	return &cfg
}
