package api

import (
	"labgate/internal/infra"
	"labgate/internal/service"

	"github.com/gin-gonic/gin"
)

// infra.Config的意思是来自 infra 包的type struct Config 类型
func NewRouter(cfg *infra.Config, db *infra.Database,
	peopleSvc *service.PeopleService,
	arrivalSvc *service.ArrivalService) *gin.Engine {

	r := gin.Default()

	RegisterHealthRouter(r, cfg, db)

	RegisterPeopleRouter(r, peopleSvc)
	RegisterArrivalsRouter(r, arrivalSvc)

	return r

}
