package router

import (
	"backend-gin/controllers"
	_ "backend-gin/docs"
	"backend-gin/middleware"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

type ipVisitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func rateLimitMiddleware(rps rate.Limit, burst int) gin.HandlerFunc {
	var mu sync.Mutex
	visitors := make(map[string]*ipVisitor)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		if len(visitors) > 1000 {
			for k, v := range visitors {
				if time.Since(v.lastSeen) > 5*time.Minute {
					delete(visitors, k)
				}
			}
		}

		v, exists := visitors[ip]
		if !exists {
			v = &ipVisitor{limiter: rate.NewLimiter(rps, burst)}
			visitors[ip] = v
		}
		v.lastSeen = time.Now()
		mu.Unlock()

		if !v.limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Terlalu banyak permintaan. Silakan coba beberapa saat lagi.",
			})
			return
		}
		c.Next()
	}
}

func SetupRouter(db *gorm.DB) *gin.Engine {
	if os.Getenv("VERCEL") == "1" || os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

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

	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
		c.Next()
	})

	allowedOrigins := []string{
		"http://localhost:5173",
		"http://localhost:3000",
		"https://smartresto-ai.vercel.app",
	}
	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		allowedOrigins = append(allowedOrigins, frontendURL)
	}

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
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

	r.Use(rateLimitMiddleware(rate.Limit(1), 20))

	strictLimit := rateLimitMiddleware(rate.Every(6*time.Second), 5)

	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "disconnected",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"database": "connected",
		})
	})

	if gin.Mode() != gin.ReleaseMode {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	auth := r.Group("/auth")
	{
		auth.POST("/login", strictLimit, controllers.Login(db))
	}

	r.GET("/menu", controllers.GetMenu(db))
	r.GET("/meja", controllers.GetMeja(db))
	r.POST("/pesanan", controllers.BuatPesanan(db))
	r.GET("/pesanan/:id/qr", controllers.GenerateQRPesanan(db))
	r.GET("/pesanan/track/:kode", controllers.TrackPesanan(db))

	ai := r.Group("/ai")
	ai.Use(strictLimit)
	{
		ai.POST("/rekomendasi", controllers.RekomendasiMenuAI(db))
		ai.POST("/upsell", controllers.UpsellMenuAI(db))
	}

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/pesanan", middleware.RequireRole("admin", "kasir", "dapur"), controllers.GetPesanan(db))
		protected.GET("/pesanan/:id", middleware.RequireRole("admin", "kasir", "dapur"), controllers.GetPesananByID(db))
		protected.PATCH("/pesanan/:id/status", middleware.RequireRole("admin", "dapur"), controllers.UpdateStatusPesanan(db))
		protected.PATCH("/pesanan/:id/bayar", middleware.RequireRole("admin", "kasir"), controllers.BayarPesanan(db))

		adminOnly := protected.Group("/")
		adminOnly.Use(middleware.RequireRole("admin"))
		{
			adminOnly.POST("/auth/register", controllers.Register(db))
			adminOnly.POST("/menu", controllers.TambahMenu(db))
			adminOnly.PUT("/menu/:id", controllers.UbahMenu(db))
			adminOnly.DELETE("/menu/:id", controllers.HapusMenu(db))
			adminOnly.POST("/ai/deskripsi", controllers.GenerateDeskripsiAI())
			adminOnly.POST("/meja", controllers.TambahMeja(db))
			adminOnly.GET("/meja/:id/qr", controllers.GenerateQRMeja(db))
		}
	}

	return r
}
