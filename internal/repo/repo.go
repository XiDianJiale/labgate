package repo

import (
	"labgate/internal/infra"
)

//每个仓储结构体都应该拿到数据库实例。

//type Repo struct {
//	db *infra.Database
//}
//
//func NewRepo(db *infra.Database) *Repo {
//	return &Repo{db: db}
//}

type Repo struct {
	db *infra.Database
}

func NewRepo(database *infra.Database) *Repo {

	return &Repo{db: database}
}
