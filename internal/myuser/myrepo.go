package myuser

import "backend/pkg/db"

type UserRepo struct {
	DataBase *db.Db
}

func NewUserRepo(DataBase *db.Db) *UserRepo {
	return &UserRepo{DataBase: DataBase}
}

func (repo *UserRepo) Create(user *User) (*User, error) {
	result := repo.DataBase.DB.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}
func (repo *UserRepo) FindByEmail(email string) (*User, error) {
	user := &User{}
	result := repo.DataBase.DB.First(&user, "email = ?", email)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}
