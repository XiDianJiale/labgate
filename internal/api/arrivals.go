package api

import (
	"labgate/internal/repo"
	"labgate/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterArrivalsRouter(r *gin.Engine, arrivalSvc *service.ArrivalService) {
	group := r.Group("/arrivals")

	group.GET("/today", func(c *gin.Context) {
		arrs, err := arrivalSvc.ListToday()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, arrs)
	})

	// POST /arrivals → 管理员添加签到（需PIN）
	group.POST("", func(c *gin.Context) {
		var req struct {
			Pin      string `json:"pin"`
			PeopleID int64  `json:"people_id"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}
		err := arrivalSvc.AddArrivals(req.Pin, &repo.Arrival{PeopleID: req.PeopleID})
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "arrival added"})
	})

	// TODO 导出CSV日志

}
