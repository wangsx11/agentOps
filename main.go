package main

import (
	handlers "SuperBizAgent/gin_handlers"
	middleware "SuperBizAgent/gin_middleware"
	"SuperBizAgent/utility/common"

	"github.com/gin-gonic/gin"
)

func initConfig() {
	common.FileDir = "/home/wsx/go_project/oncall/SuperBizAgent-release-2026-01-09/internal/ai/cmd/knowledge_cmd/docs"
}

func main() {
	initConfig()

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.ResponseMiddleware())

	api := r.Group("/api")
	{
		api.POST("/chat", handlers.ChatHandler)
		api.POST("/chat_stream", handlers.ChatStreamHandler)
		api.POST("/upload", handlers.FileUploadHandler)
		api.POST("/ai_ops", handlers.AIOpsHandler)
	}

	r.Run(":6872")
}
