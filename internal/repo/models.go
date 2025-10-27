package repo

import "time"

type People struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	Name      string    `gorm:"column:name;size:128;not null"`
	Active    bool      `gorm:"column:active;default:true"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

type Arrival struct {
	ID         int64     `gorm:"primaryKey;autoIncrement"`
	PeopleID   int64     `gorm:"column:people_id;not null"`
	PeopleName string    `gorm:"column:people_name"`
	TSUTC      time.Time `gorm:"column:ts_utc;autoCreateTime"`
	//IP
	//UserAgent
}
