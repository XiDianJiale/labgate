package main

import (
	"fmt"
	"labgate/internal/api"
	"labgate/internal/infra"
	"labgate/internal/repo"
	"labgate/internal/service"
	"log"
)

func main() {
	// 加载配置
	cfg := infra.LoadCfg()
	log.Printf("Loaded config: timezone=%s, encoding=%s", cfg.Timezone, cfg.Encoding)

	// 初始化数据库
	db, err := infra.NewDatabase(cfg)
	if err != nil {
		panic(fmt.Sprintf("db init error: %v", err))
	}
	// 初始化repo层
	rp := repo.NewRepo(db)
	// 初始化service层
	auth := service.NewAdminAuth()
	exportDir := "./logs"
	arrivalSvc := service.NewArrivalService(rp, auth, exportDir)
	peopleSvc := service.NewPeopleService(rp, auth)

	//初始化router
	r := api.NewRouter(cfg, db, peopleSvc, arrivalSvc)

	//启动服务器
	addr := fmt.Sprintf(":%d", cfg.Port)
	if err := r.Run(addr); err != nil {
		panic(err)
	}
}
