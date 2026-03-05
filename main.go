package main

import (
	"fmt"
	"go_file/config"
	"go_file/dao"
	"go_file/router"
	"log"
	"net/http"
)

func main() {
	config.InitConfig()
	router.InitRouter()
	dao.InitMqsql()
	fmt.Println("服务器启动，监听端口 8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Printf("service start failed, err:%v\n", err)
		return
	}
}
