package controller

import (
	"context"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/store"
)

type dosingResource struct {
	Queries DosingRepository
}

func (rs dosingResource) MountRoutes(s *fuego.Server) { _ = "STUB: not implemented"; return }

func (rs dosingResource) newDosing(c fuego.ContextWithBody[store.CreateDosingParams]) (store.Dosing, error) {
	_ = "STUB: not implemented"
	return *new(store.Dosing), nil
}

type DosingRepository interface {
	CreateDosing(ctx context.Context, arg store.CreateDosingParams) (store.Dosing, error)
	GetDosings(ctx context.Context) ([]store.Dosing, error)
}

var _ DosingRepository = (*store.Queries)(nil)
