package main

import (
	"demo2/config"
	"demo2/db"
	"demo2/handler"
	"log"
	"time"

	"demo2/job"
	"demo2/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化
	config.InitConfig()
	if err := db.InitMySQL(); err != nil {
		log.Fatalf("mysql init failed: %v", err)
	}
	if err := db.InitRedis(); err != nil {
		log.Fatalf("redis init failed: %v", err)
	}

	// 缓存预热
	job.InitCache()

	// 定时同步
	// job.StartSyncJob()

	r := gin.Default()

	queryRateLimit := middleware.QueryRateLimitByIP(5, time.Minute)
	r.GET("/top10", queryRateLimit, handler.GetTop10)
	r.GET("/rank", middleware.RateLimit(db.Rdb), handler.GetRank)
	r.POST("/update", handler.UpdateScore)
	r.POST("/student", handler.CreateStudent)

	r.Run(":8080")
}
