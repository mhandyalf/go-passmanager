package routers

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/mhandyalf/go-passmanager/database"
	handlers "github.com/mhandyalf/go-passmanager/handlers"
	middleware "github.com/mhandyalf/go-passmanager/middleware"
	"github.com/mhandyalf/go-passmanager/repository"
)

func SetupRouter() *gin.Engine {
	database.ConnectDB()
	// initialize repositories and wire to handlers
	pwdRepo := repository.NewPasswordRepository(database.DB)
	handlers.InitHandlers(pwdRepo)
	r := gin.Default()
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}
	authProxy, err := handlers.NewAuthProxy(authServiceURL)
	if err != nil {
		panic("invalid AUTH_SERVICE_URL: " + err.Error())
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins(),
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Length", "Content-Type", "Authorization",
			"X-Requested-With", "Accept", "Accept-Encoding", "Accept-Language",
			"Connection", "Host", "Referer", "User-Agent",
		},
		ExposeHeaders: []string{
			"Content-Length", "Content-Type",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.POST("/api/register", authProxy)
	r.POST("/api/login", authProxy)
	r.POST("/api/forgot-password", authProxy)
	r.POST("/api/reset-password", authProxy)

	// Rute yang butuh otentikasi
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(authServiceURL, nil))
	{
		api.POST("/passwords", handlers.CreatePassword)
		api.GET("/passwords", handlers.GetPasswords)
		api.PUT("/passwords/:id", handlers.UpdatePassword)
		api.DELETE("/passwords/:id", handlers.DeletePassword)
	}

	return r
}

func allowedOrigins() []string {
	value := os.Getenv("CORS_ORIGINS")
	if value == "" {
		value = strings.Join([]string{
			"http://localhost:3000",
			"http://localhost:8081",
			"http://localhost:5173",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:8081",
			"http://127.0.0.1:5173",
			"http://38.47.176.19",
			"http://38.47.176.19:8081",
			"http://38.47.176.19:8080",
			"http://gembolspwmanager.online",
			"https://gembolspwmanager.online",
			"https://pwmanager.handyworks.site",
		}, ",")
	}
	items := strings.Split(value, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		if origin := strings.TrimSpace(item); origin != "" {
			result = append(result, origin)
		}
	}
	return result
}
