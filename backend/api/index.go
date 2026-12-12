package handler

import (
	"backend-gin/config"
	"backend-gin/router"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

var (
	engine *gin.Engine
	once   sync.Once
)

func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		gin.SetMode(gin.ReleaseMode)
		db := config.ConnectDB()
		engine = router.SetupRouter(db)
	})

	if strings.HasPrefix(r.URL.Path, "/api") {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api")
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
	}

	engine.ServeHTTP(w, r)
}
