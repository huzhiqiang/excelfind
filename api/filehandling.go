package api

import (
	"encoding/json"
	"fmt"
	"go_file/dao"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type ExcelData struct {
	Headers []string
	Rows    [][]string
	FileID  string
}

// 之后存储到mysql读取   暂时用
var uploadedData map[string]ExcelData = make(map[string]ExcelData)

// 清洗列名生成合法字段名
func sanitizeColumnName(name string) string {
	// 替换非字母数字字符为下划线
	reg := regexp.MustCompile("[^a-zA-Z0-9]+")
	safe := reg.ReplaceAllString(name, "_")
	// 转换为小写并去除首尾下划线
	safe = strings.ToLower(strings.Trim(safe, "_"))
	// 避免字段名为空
	if safe == "" {
		safe = "column"
	}
	return safe
}

// 主页
func GetHomePage(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("templates/homepage.html")
	tmpl.Execute(w, nil)
}

// 文件列表
func GetListPage(w http.ResponseWriter, r *http.Request) {
	//获取数据库所有表名
	data := struct {
		Tables []string
		Title  string
	}{
		Title: "文件列表",
	}
	data.Tables, _ = dao.DB.Migrator().GetTables() //获取所有表名

	fmt.Println(data.Tables)
	tmpl := template.Must(template.ParseFiles("templates/list.html")) // 加载HTML模板文件

	tmpl.Execute(w, data) // 执行模板，传递表名数据到HTML页面
}

// 获取详细内容
func GetTableDetail(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("name")
	fmt.Println("获取详细内容 tableName=", tableName)
	http.Redirect(w, r, "/display?file="+tableName, http.StatusSeeOther)
}

// 获取上传页面
func GetUploadPage(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.ParseFiles("templates/fileupload.html")
	tmpl.Execute(w, nil)
}

// 上传文件
func UploadFile(w http.ResponseWriter, r *http.Request) {
	// 解析上传的文件

	//r.ParseMultipartForm(10 << 20) // 10MB限制
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "获取文件失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 保存文件到本地
	uploadDir := "./uploads"
	os.MkdirAll(uploadDir, os.ModePerm)
	filePath := filepath.Join(uploadDir, header.Filename)
	outFile, _ := os.Create(filePath)
	io.Copy(outFile, file)
	outFile.Close()

	//filePath := filepath.Join("./uploads", "example.xlsx") // replace with the actual file path
	// 解析Excel内容
	excelFile, err := excelize.OpenFile(filePath)
	fmt.Println(filePath)
	if err != nil {
		http.Error(w, "解析Excel失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer excelFile.Close()

	// 提取数据
	rows, err := excelFile.GetRows("Sheet1")
	if err != nil {
		fmt.Println(err)
		return
	}

	//内存存储
	// if len(sheet.Rows) > 0 {
	// 	for _, cell := range sheet.Rows[0].Cells {
	// 		data.Headers = append(data.Headers, cell.String())
	// 	}
	// }
	// for _, row := range sheet.Rows[1:] {
	// 	var rowData []string
	// 	for _, cell := range row.Cells {
	// 		rowData = append(rowData, cell.String())
	// 	}
	// 	data.Rows = append(data.Rows, rowData)
	// }
	// data.FileID = header.Filename
	// fmt.Println("data = ", data)
	// fmt.Println("data.Rows = ", data.Rows)
	// fmt.Println("data.Headers = ", data.Headers)
	// //存储数据（示例用内存)
	// uploadedData[data.FileID] = data
	// var header multipart.FileHeader
	// header.Filename = "example.xlsx"

	//mysql存储
	//提取字段名
	var tableName string
	err = dao.DB.Transaction(func(db *gorm.DB) error {
		rows0 := rows[0]
		headers := make([]string, len(rows0))
		for i, _ := range rows0 {
			//fmt.Println(cell)
			//columns[i] = sanitizeColumnName(cell)
			headers[i] = "cell" + strconv.Itoa(i)
		}

		// 生成唯一表名+纳秒（避免重复）
		tableName = fmt.Sprintf("%s%d", sanitizeColumnName(header.Filename), time.Now().UnixNano())

		//fmt.Println("tableName = ", data)
		// 动态建表（所有字段为 TEXT 类型）

		createTableSQL := fmt.Sprintf("CREATE TABLE %s (", tableName)
		for _, col := range headers {
			createTableSQL += fmt.Sprintf("`%s` TEXT,", col)
		}
		createTableSQL = strings.TrimSuffix(createTableSQL, ",")
		createTableSQL += ")"
		//fmt.Println("createTableSQL = ", createTableSQL)
		err = db.Exec(createTableSQL).Error
		if err != nil {
			http.Error(w, "建表失败: "+err.Error(), http.StatusInternalServerError)
			return err
		}

		// 插入数据
		var temp []string
		for _, row := range rows[1:] {
			var rowData []string
			for i, cell := range row {
				if i >= len(headers) {
					continue
				}
				rowData = append(rowData, fmt.Sprintf(`"%s"`, cell))
			}
			//fmt.Println(rowData)
			if len(rowData) < len(headers) {
				//fmt.Println(len(headers) - len(rowData))
				count := len(headers) - len(rowData)
				for i := 0; i < count; i++ {
					rowData = append(rowData, "NULL")
				}
			}
			//.Println("headers = ", headers)
			//fmt.Println("rowData = ", rowData)
			if len(rowData) != len(headers) {
				http.Error(w, "数据格式错误", http.StatusBadRequest)
				return err
			}
			temp = append(temp, fmt.Sprintf("(%s)", strings.Join(rowData, ",")))
		}

		//fmt.Println("temp = ", temp)
		insertSQL := fmt.Sprintf("INSERT INTO %s (%s) VALUES %s",
			tableName,
			strings.Join(headers, ", "),
			strings.Join(temp, ","),
		)
		err = db.Exec(insertSQL).Error
		//fmt.Println("insertSQL = ", insertSQL)
		if err != nil {
			http.Error(w, "插入失败: "+err.Error(), http.StatusInternalServerError)
			return err
		}
		return nil
	})
	// 跳转到展示页面
	http.Redirect(w, r, "/display?file="+tableName, http.StatusSeeOther)
}

// display
// func Display(w http.ResponseWriter, r *http.Request) {
// 	fileID := r.URL.Query().Get("file")
// 	data, exists := uploadedData[fileID]
// 	if !exists {
// 		http.Error(w, "文件不存在或已过期", http.StatusNotFound)
// 		return
// 	}

// 	// 处理搜索请求
// 	searchKeyword := strings.TrimSpace(r.URL.Query().Get("search"))
// 	filteredRows := data.Rows
// 	if searchKeyword != "" {
// 		filteredRows = [][]string{}
// 		for _, row := range data.Rows {
// 			for _, cell := range row {
// 				if strings.Contains(cell, searchKeyword) {
// 					filteredRows = append(filteredRows, row)
// 					break
// 				}
// 			}
// 		}
// 	}

// 	// 渲染展示页面
// 	tmpl, _ := template.ParseFiles("templates/display.html")
// 	tmpl.Execute(w, struct {
// 		Headers []string
// 		Rows    [][]string
// 		Search  string
// 		FileID  string
// 	}{
// 		Headers: data.Headers,
// 		Rows:    filteredRows,
// 		Search:  searchKeyword,
// 		FileID:  data.FileID,
// 	})
// }

// 列信息结构体
type ColumnInfo struct {
	Field   string `gorm:"column:Field"`   // 列名
	Type    string `gorm:"column:Type"`    // 数据类型
	Null    string `gorm:"column:Null"`    // 是否允许NULL
	Key     string `gorm:"column:Key"`     // 索引类型
	Default string `gorm:"column:Default"` // 默认值
	Extra   string `gorm:"column:Extra"`   // 额外信息
}

// 获取表列名
func getTableColumns(tableName string) []string {
	var columns []string
	var columnsinfo []ColumnInfo

	dao.DB.Raw(fmt.Sprintf("SHOW COLUMNS FROM %s", tableName)).Scan(&columnsinfo)
	// 	col =  {id text YES   }
	// col =  {username text YES   }
	// col =  {age text YES   }
	for i := 0; i < len(columnsinfo); i++ {
		columns = append(columns, columnsinfo[i].Field)
	}
	fmt.Println("columns =", columns)
	return columns
}

func getTableColumns1(tableName string) []string {
	var results []map[string]interface{}
	var headers []string
	dao.DB.Table(tableName).Select("*").Limit(1).Find(&results)
	for k, _ := range results[0] {
		headers = append(headers, k)
	}
	return headers
}

// mysql
func Display(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("file")
	var results []map[string]interface{}
	fmt.Println("tableName = ", tableName)

	var data ExcelData
	data.Headers = getTableColumns(tableName)

	query := dao.DB.Table(tableName).Select("*")

	// 处理搜索请求
	searchKeyword := strings.TrimSpace(r.URL.Query().Get("search"))
	fmt.Println("searchKeyword = ", searchKeyword)
	if searchKeyword != "" {
		keys := strings.Split(searchKeyword, " ")
		for _, key := range keys {
			if strings.TrimSpace(key) == "" {
				continue
			}
			for _, column := range data.Headers {
				query.Or(" "+column+" like ?", "%"+strings.TrimSpace(key)+"%")
			}
		}
	} else {
		query.Limit(1000)
	}
	query.Find(&results)

	for i := 0; i < len(results); i++ {
		var rowData []string
		for j := 0; j < len(data.Headers); j++ {
			// fmt.Println("Headers = ", data.Headers[j])
			// fmt.Println("results = ", results[i][data.Headers[j]])
			//fmt.Println(data.Headers[j])
			str, _ := results[i][data.Headers[j]].(string)
			rowData = append(rowData, str)
		}

		data.Rows = append(data.Rows, rowData)
	}

	data.FileID = tableName

	// 渲染展示页面
	tmpl, _ := template.ParseFiles("templates/display.html")
	tmpl.Execute(w, struct {
		Headers []string
		Rows    [][]string
		Search  string
		FileID  string
	}{
		Headers: data.Headers,
		Rows:    data.Rows,
		Search:  searchKeyword,
		FileID:  data.FileID,
	})
}

// 查询数据库
func Index(w http.ResponseWriter, r *http.Request) {

	userList := []dao.UserTest{}
	dao.DB.Find((&userList))
	fmt.Println(userList)
	//var shoudata []byte

	// for k, v := range userList {
	// 	fmt.Println("==============Index=========")
	// 	fmt.Println("k=", k, "v=", v)

	// 	shoudata = append(shoudata, byte(k))
	// }
	w.Header().Set("Content-Type", "application/json")
	//w.Write(shoudata)
	err := json.NewEncoder(w).Encode(userList)
	if err != nil {
		http.Error(w, "JSON 编码失败", http.StatusInternalServerError)
	}
}
