package main

import (
	"fmt"
	"log"
	"time"

	"taskflow/config"
	"taskflow/handler"
	"taskflow/middleware"
	"taskflow/repository"
	"taskflow/service"
	"taskflow/sse"
	"taskflow/upload"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get underlying sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.Database.GetConnMaxLifetime())

	taskRepo := repository.NewTaskRepository(db)
	if err := taskRepo.AutoMigrate(); err != nil {
		log.Fatalf("failed to auto migrate: %v", err)
	}

	broadcaster := sse.NewBroadcaster()

	storage, err := upload.NewStorage(cfg.Server.UploadDir, "")
	if err != nil {
		log.Fatalf("failed to init upload storage: %v", err)
	}

	taskSvc := service.NewTaskService(taskRepo, storage)
	taskHandler := handler.NewTaskHandler(taskSvc, broadcaster)
	uploadHandler := handler.NewUploadHandler(storage)
	eventsHandler := handler.NewEventsHandler(broadcaster)

	// Daily cleanup: delete tasks older than 1 year and their images
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			n, err := taskSvc.CleanupOldTasks()
			if err != nil {
				log.Printf("cleanup old tasks error: %v", err)
			} else if n > 0 {
				log.Printf("cleanup: deleted %d task(s) older than 1 year", n)
			}
		}
	}()

	r := gin.Default()
	r.Use(middleware.CORS())

	r.Static("/uploads", cfg.Server.UploadDir)

	api := r.Group("/api")
	{
		api.GET("/tasks", taskHandler.ListTasks)
		api.POST("/tasks", taskHandler.CreateTask)
		api.GET("/tasks/:id", taskHandler.GetTask)
		api.PUT("/tasks/:id", taskHandler.UpdateTask)
		api.DELETE("/tasks/:id", taskHandler.DeleteTask)
		api.PATCH("/tasks/:id/status", taskHandler.ChangeStatus)
		api.POST("/upload", uploadHandler.UploadFile)
		api.POST("/upload/base64", uploadHandler.UploadBase64)
		api.GET("/events", eventsHandler.SSE)
	}

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
