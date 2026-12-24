package user

import "gorm.io/gorm"

type Repository interface {
	Save(user User) (User, error) // behaviour interface Repository
	FindByEmail(email string) (User, error)
}

type repository struct {
	db *gorm.DB // type data struct repository
}

func NewRepository(db *gorm.DB) *repository { // buat object baru repository struct dan nilai dbnya sesuai param db*gotm.DB
	return &repository{db}
}

func (r *repository) Save(user User) (User, error) {
	err := r.db.Create(&user).Error // buat user check error atau tidak
	if err != nil {                 // jika error
		return user, err
	}

	return user, nil // jika tidak error
}

func (r *repository) FindByEmail(email string) (User, error) {
	var user User

	err := r.db.Where("email = ?", email).Find(&user).Error
	if err != nil {
		return user, err
	}

	return user, nil
}
