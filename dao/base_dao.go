package dao

import (
	"fmt"
	"go_file/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type UserTest struct {
	Id       int
	Username string
	Age      int
}

func (UserTest) TableName() string {
	return "usertest"
}

var DbDns string

var DB *gorm.DB

func InitMqsql() {
	InitDB()
	//dsn := "root:Flashwire@tcp(127.0.0.1:3306)/excels?charset=utf8mb4&parseTime=True&loc=Local"
	DbDns = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", config.Cfg.Username, config.Cfg.Password, config.Cfg.Ip, config.Cfg.Port, config.Cfg.Database)
	fmt.Println(DbDns)

	var err error
	DB, err = gorm.Open(mysql.Open(DbDns), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	DB.Logger = logger.Default.LogMode(logger.Silent)
}

func InitDB() {
	dbDns := fmt.Sprintf("%s:%s@tcp(%s:%s)/mysql?charset=utf8mb4&parseTime=True&loc=Local", config.Cfg.Username, config.Cfg.Password, config.Cfg.Ip, config.Cfg.Port)
	db, err := gorm.Open(mysql.Open(dbDns), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.Exec("CREATE DATABASE " + config.Cfg.Database + " CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;")
}
