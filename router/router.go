package router

import (
	"go_file/api"
	"net/http"
)

func InitRouter() {
	// 静态文件服务
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	// 上传页面
	http.HandleFunc("/", api.GetHomePage)
	http.HandleFunc("/list", api.GetListPage)
	http.HandleFunc("/table", api.GetTableDetail)
	// 上传页面
	http.HandleFunc("/uploadpage", api.GetUploadPage)

	// 处理文件上传
	http.HandleFunc("/upload", api.UploadFile)

	// 展示Excel数据并提供搜索
	http.HandleFunc("/display", api.Display)

	http.HandleFunc("/Index", api.Index)

	// 初始化
	//http.HandleFunc("/init", api.Init)
}
