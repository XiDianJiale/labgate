package api

import (
	"labgate/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterPeopleRouter(r *gin.Engine, peopleSvc *service.PeopleService) {
	group := r.Group("/people")

	group.GET("", func(c *gin.Context) {
		list, err := peopleSvc.List()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, list)
	})

	group.POST("", func(c *gin.Context) {
		var req struct {
			Pin  string `json:"pin"`
			Name string `json:"name"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}
		if err := peopleSvc.Add(req.Pin, req.Name); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "person added"})
	})
}
