package routes

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/seno/soal1-football-api/internal/config"
	"github.com/seno/soal1-football-api/internal/handlers"
	"github.com/seno/soal1-football-api/internal/middleware"
	"gorm.io/gorm"
)

func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	}
}

func Register(db *gorm.DB, cfg config.Config) *gin.Engine {
	gin.SetMode(cfg.GinMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), securityHeaders())
	r.MaxMultipartMemory = 2 << 20

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "time": time.Now().UTC().Format(time.RFC3339)})
	})

	authH := &handlers.AuthHandler{DB: db, Cfg: cfg}
	teamH := &handlers.TeamHandler{DB: db}
	playerH := &handlers.PlayerHandler{DB: db}
	matchH := &handlers.MatchHandler{DB: db}
	resultH := &handlers.ResultHandler{DB: db}
	reportH := &handlers.ReportHandler{DB: db}

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", authH.Login)

		pub := v1.Group("")
		{
			pub.GET("/teams", teamH.List)
			pub.GET("/teams/:id", teamH.Get)
			pub.GET("/teams/:teamId/players", playerH.ListByTeam)
			pub.GET("/players/:id", playerH.Get)
			pub.GET("/matches", matchH.List)
			pub.GET("/matches/:id", matchH.Get)
			pub.GET("/matches/:id/report", reportH.MatchReport)
		}

		adm := v1.Group("")
		adm.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			adm.POST("/teams", teamH.Create)
			adm.PUT("/teams/:id", teamH.Update)
			adm.DELETE("/teams/:id", teamH.Delete)

			adm.POST("/teams/:teamId/players", playerH.Create)
			adm.PUT("/players/:id", playerH.Update)
			adm.DELETE("/players/:id", playerH.Delete)

			adm.POST("/matches", matchH.Create)
			adm.PUT("/matches/:id", matchH.Update)
			adm.DELETE("/matches/:id", matchH.Delete)

			adm.POST("/matches/:id/result", resultH.PostResult)
			adm.PUT("/matches/:id/result", resultH.PutResult)
			adm.DELETE("/matches/:id/result", resultH.DeleteResult)
		}
	}

	return r
}
