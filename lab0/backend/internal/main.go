package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	InitLogger()

	if err := godotenv.Load(); err != nil {
		Log.Warn(".env файл не найден, используются переменные окружения")
	}

	db, err := NewPostgresConnection()
	if err != nil {
		Log.Fatal("Ошибка подключения к БД: ", err)
	}
	Log.Info("Успешно осуществлено подключение к БД")

	err = RunMigrations(db)
	if err != nil {
		Log.Fatal("Ошибка применения миграций: ", err)
	}
	Log.Info("Миграции успешно применены")

	handler := NewHandler(db)

	port := os.Getenv("PORT")

	// Идентификатор инстанса — чтобы за балансировщиком было видно, кто ответил.
	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		instanceID = "backend:" + port
	}

	r := NewRouter(handler, instanceID, port)

	Log.Info("Сервер запущен на порту :" + port)

	// timer := time.NewTimer(time.Minute)

	// go func() {
	// 	<-timer.C
	// 	panic("Запланированная паника")
	// }()

	if err := r.Run(":" + port); err != nil {
		Log.Error(err)
	}
}

// NewRouter собирает все маршруты. Вынесено из main, чтобы тестировать HTTP-слой без БД.
func NewRouter(handler *Handler, instanceID, port string) *gin.Engine {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("X-Instance-Id", instanceID)
		c.Next()
	})

	api := r.Group("/api")
	{
		api.GET("/whoami", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"instance": instanceID, "port": port})
		})
		api.GET("/tasks", handler.GetTasks)
		api.POST("/task", handler.PostTask)
		api.DELETE("/tasks", handler.DeleteTasks)
	}

	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	return r
}
