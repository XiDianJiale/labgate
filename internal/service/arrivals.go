package service

import (
	"labgate/internal/repo"
)

/*
	输出展示今日的arr list
	admin权限可以插入arr
	把每日的arr日志自动保存在数据卷中
	web前端提供下载数据卷中日志按钮
*/

type ArrivalService struct {
	repo       *repo.Repo
	auth       *AdminAuth
	exportPath string
}

func NewArrivalService(r *repo.Repo, a *AdminAuth, exportPath string) *ArrivalService {
	return &ArrivalService{
		repo:       r,
		auth:       a,
		exportPath: exportPath,
	}
}

// list today's arrivals
func (s *ArrivalService) ListToday() ([]repo.Arrival, error) {
	return s.repo.GetArrivalsToday()
}

// Add arrivals for admin
func (s *ArrivalService) AddArrivals(pin string, a *repo.Arrival) error {
	if err := s.auth.Verify(pin); err != nil {
		return err
	}
	// TODO 这里想自定义加，那不应该传入本地抓取的时间吧
	//a.TSUTC = time.Now().UTC()
	return s.repo.AddArrival(a)
}

// Export CSV
// TODO 导出所有保存的日志文件

// scheduler
