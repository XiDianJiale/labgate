package repo

func (r *Repo) CreatePeople(p *People) error {
	return r.db.Gorm().Create(p).Error //这里主要目的是create但是貌似语法上是接受错误函数对吗
}

func (r *Repo) GetPeopleByID(id int64) (*People, error) {
	var p People
	if err := r.db.Gorm().First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) ListPeople() ([]People, error) {
	var list []People
	if err := r.db.Gorm().Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repo) DeactivatePeople(id int64) error {
	return r.db.Gorm().Model(&People{}).Where("id = ?", id).Update("active", false).Error
}
