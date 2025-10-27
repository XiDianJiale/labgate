package repo

import "time"

/*
需求：增加arr ；列出今日arr ；可选从name或者id查arr
*/
func (r *Repo) AddArrival(a *Arrival) error {
	return r.db.Gorm().Create(a).Error
}

func (r *Repo) GetArrivalByID(pid int64) ([]Arrival, error) {
	var arr []Arrival
	err := r.db.Gorm().Where("people_id = ?", pid).Order("ts_utc asc").Find(&arr).Error
	return arr, err
}

func (r *Repo) GetArrivalsToday() ([]Arrival, error) {
	// 获取当前 UTC 时间的起止范围
	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	var arr []Arrival
	err := r.db.Gorm().
		Where("ts_utc >= ? AND ts_utc < ?", startOfDay, endOfDay).
		Order("ts_utc DESC").
		Find(&arr).Error

	return arr, err
}
