package api

import (
	"labgate/internal/infra"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterHealthRouter(r *gin.Engine, cfg *infra.Config, db *infra.Database) {
	r.GET("/health", func(c *gin.Context) {
		dbStatus := "ok"
		if err := db.Ping(); err != nil {
			dbStatus = "err:" + err.Error()
		}
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"timezone": cfg.Timezone,
			"encoding": cfg.Encoding,
			"db":       dbStatus,
		})

	})
}
