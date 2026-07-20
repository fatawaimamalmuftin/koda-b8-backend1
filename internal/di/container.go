package di

import (
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/handler"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/repo"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/svc"
)

type Container struct {
	UserHandler *handler.UserHandler
}

func NewContainer() *Container {
	userRepo := repo.NewUserRepo()

	userSvc := svc.NewUserService(*userRepo)

	userHendler := handler.NewUserHandler(userSvc)

	return &Container{UserHandler: userHendler}
}
