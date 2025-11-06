package main

import (
	"first-open/config"
	"first-open/models"
	"first-open/router"
	"first-open/utils"
)

func main() {

	r := router.SetUpRouter()

	config.InitDB()
	// 数据迁移
	config.DB.AutoMigrate(
		&models.List{},
		&models.User{},
	)
	// Song 自制仪表盘
	utils.PrintSongDashboard(r)

	r.Run(":6001")
}
