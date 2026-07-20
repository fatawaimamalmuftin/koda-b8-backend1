package repo

import (
	"errors"
	"time"

	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/model"
)

type UserRepo struct {
	data []model.User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

func (r *UserRepo) Create(data *model.CreateUserRequest) (*model.User, error) {
	id := len(r.data) + 1

	user := model.User{
		ID:        id,
		Email:     data.Email,
		Pass:      data.Pass,
		CreatedAt: time.Now(),
		UpdateAt:  time.Now(),
	}

	r.data = append(r.data, user)

	return &user, nil
}

func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	for _, user := range r.data {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, errors.New("User ga ada . . .")
}
