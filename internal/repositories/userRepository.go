package repositories

import (
	"context"
	"errors"

	"go-lambda/internal/database"
	"go-lambda/internal/schemas"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type UserRepo struct {
	db database.Provider
}

func NewUserRepo(db database.Provider) *UserRepo {
	return &UserRepo{
		db: db,
	}
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*schemas.User, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	var user schemas.User
	err = db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil

}
