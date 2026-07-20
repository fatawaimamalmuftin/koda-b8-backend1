package di

import (
	"log"

	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/database"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/handler"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/repo"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/svc"
)

type Container struct {
	UserHandler *handler.UserHandler
}

func NewContainer() *Container {

	db, err := database.NewDB()
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repo.NewUserRepo(db)

	userSvc := svc.NewUserService(*userRepo)

	userHendler := handler.NewUserHandler(userSvc)

	return &Container{UserHandler: userHendler}
}
