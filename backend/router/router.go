package router

import (
	"backend-gin/controllers"
	_ "backend-gin/docs"
	"backend-gin/middleware"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.Request.URL.Path = strings.TrimPrefix(c.Request.URL.Path, "/api")
			if c.Request.URL.Path == "" {
				c.Request.URL.Path = "/"
			}
			r.HandleContext(c)
			c.Abort()
			return
		}
		c.Next()
	})

	allowedOrigins := []string{"http://localhost:5173", "http://localhost:3000"}
	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		allowedOrigins = append(allowedOrigins, frontendURL)
	}

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if strings.HasSuffix(origin, ".vercel.app") {
				return true
			}
			for _, allowed := range allowedOrigins {
				if origin == allowed {
					return true
				}
			}
			return false
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := r.Group("/auth")
	{
		auth.POST("/login", controllers.Login(db))
	}

	r.GET("/menu", controllers.GetMenu(db))
	r.GET("/meja", controllers.GetMeja(db))
	r.GET("/meja/:id/qr", controllers.GenerateQRMeja(db))
	r.POST("/pesanan", controllers.BuatPesanan(db))
	r.GET("/pesanan/:id/qr", controllers.GenerateQRPesanan(db))
	r.GET("/pesanan/track/:kode", controllers.TrackPesanan(db))

	ai := r.Group("/ai")
	{
		ai.POST("/rekomendasi", controllers.RekomendasiMenuAI(db))
		ai.POST("/upsell", controllers.UpsellMenuAI(db))
	}

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/auth/register", controllers.Register(db))
		protected.POST("/menu", controllers.TambahMenu(db))
		protected.PUT("/menu/:id", controllers.UbahMenu(db))
		protected.DELETE("/menu/:id", controllers.HapusMenu(db))
		protected.POST("/ai/deskripsi", controllers.GenerateDeskripsiAI())
		protected.POST("/meja", controllers.TambahMeja(db))
		protected.GET("/pesanan", controllers.GetPesanan(db))
		protected.GET("/pesanan/:id", controllers.GetPesananByID(db))
		protected.PATCH("/pesanan/:id/status", controllers.UpdateStatusPesanan(db))
		protected.PATCH("/pesanan/:id/bayar", controllers.BayarPesanan(db))
	}

	return r
}
