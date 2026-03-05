package config

import (
	"log"

	"gopkg.in/ini.v1"
)

type dbCfg struct {
	Ip       string
	Port     string
	Username string
	Password string
	Database string
}

var Cfg dbCfg

func InitConfig() {
	cfg, err := ini.Load("config.ini")
	if err != nil {
		log.Fatal("Fail to read file: ", err)
	}
	ip := cfg.Section("database").Key("ip").String()
	port := cfg.Section("database").Key("port").String()
	username := cfg.Section("database").Key("username").String()
	password := cfg.Section("database").Key("password").String()
	database := cfg.Section("database").Key("database").String()

	Cfg.Ip = ip
	Cfg.Port = port
	Cfg.Username = username
	Cfg.Password = password
	Cfg.Database = database
}
