package utils

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

// 打印启动仪表盘
func PrintSongDashboard(r *gin.Engine) {
	// 彩色控制（ANSI 颜色）
	cyan := "\033[36m"
	magenta := "\033[35m"
	yellow := "\033[33m"
	green := "\033[32m"
	red := "\033[31m"
	reset := "\033[0m"

	fmt.Println(cyan + "───────────────────────────────────────────────" + reset)
	fmt.Println(magenta + `
   _____                      ____                 
  / ____|                    / __ \                
 | (___   ___  _ __   __ _  | |  | |_ __   ___  ___ 
  \___ \ / _ \| '_ \ / _' | | |  | | '_ \ / _ \/ __|
  ____) | (_) | | | | (_| | | |__| | | | |  __/\__ \
 |_____/ \___/|_| |_|\__, |  \____/|_| |_|\___||___/
                        __/ |                       
                       |___/        
` + reset)
	fmt.Println(cyan + "───────────────────────────────────────────────" + reset)

	// 检查数据库连接
	dbStatus := checkDBConnection()

	// 获取路由数量
	routes := len(r.Routes())

	// 打印系统信息
	now := time.Now().Format("2006-01-02 15:04:05")
	fmt.Println(yellow + "🔥  Song Framework v2.0 启动仪表盘" + reset)
	fmt.Printf("%s🌍  Environment :%s  %s\n", yellow, reset, gin.Mode())
	fmt.Printf("%s📡  Listening   :%s  http://localhost:6001\n", yellow, reset)
	fmt.Printf("%s🕒  Start Time  :%s  %s\n", yellow, reset, now)

	if dbStatus {
		fmt.Printf("%s💾  Database    :%s  %s\n", yellow, reset, green+"✅ Connected (MySQL)"+reset)
	} else {
		fmt.Printf("%s💾  Database    :%s  %s\n", yellow, reset, red+"❌ Connection Failed"+reset)
	}

	fmt.Printf("%s🧭  Routes      :%s  %d total\n", yellow, reset, routes)
	fmt.Println(cyan + "───────────────────────────────────────────────" + reset)

	// 每次输出一句 Song 的随机语录
	quotes := []string{
		"🎵 Keep coding, keep shining. — Song",
		"💡 Build fast, fail fast, learn faster. — Song",
		"🚀 Simplicity is the soul of efficiency. — Song",
		"🔥 Dreams + Discipline = Destiny. — Song",
		"🌈 Code your future, one line at a time. — Song",
	}
	index := time.Now().Unix() % int64(len(quotes))
	fmt.Println(yellow + "🚀  Tip of the Day: " + reset + magenta + quotes[index] + reset)
	fmt.Println(cyan + "───────────────────────────────────────────────" + reset)
}

// 检测数据库连接状态
func checkDBConnection() bool {
	// ⚠️ 这里修改为你的 MySQL 连接配置
	dsn := "root:123456@tcp(127.0.0.1:3306)/firstdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return false
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return false
	}
	return true
}
