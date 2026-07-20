package repo

import (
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
