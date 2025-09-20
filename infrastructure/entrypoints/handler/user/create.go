package user

import (
	"context"
	"net/http"

	"github.com/sirupsen/logrus"
)

type UseCase interface {
	Execute(ctx context.Context, req *CreateUserRequest) (*User, error)
}

type Create struct {
	useCase UseCase
}

func NewHandler(useCase UseCase) *Create {
	return &Create{useCase: useCase}
}

func (h *Create) Handle(w http.ResponseWriter, r *http.Request) error {
	ctx := log.WithContext(r.Context(), logrus.String("flow", "create_user"))

	req, err := models.Parse(r)
	if err != nil {
		return errors.toweb
	}
}
