package newEntity

import (
	"github.com/go-fuego/fuego"
)

type NewEntityResources struct {
	// TODO add resources
	NewEntityService NewEntityService
}

func (rs NewEntityResources) Routes(s *fuego.Server) { _ = "STUB: not implemented"; return }

func (rs NewEntityResources) getAllNewEntity(c fuego.ContextNoBody) ([]NewEntity, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs NewEntityResources) postNewEntity(c fuego.ContextWithBody[NewEntityCreate]) (NewEntity, error) {
	_ = "STUB: not implemented"
	return *new(NewEntity), nil
}

func (rs NewEntityResources) getNewEntity(c fuego.ContextNoBody) (NewEntity, error) {
	_ = "STUB: not implemented"
	return *new(NewEntity), nil
}

func (rs NewEntityResources) putNewEntity(c fuego.ContextWithBody[NewEntityUpdate]) (NewEntity, error) {
	_ = "STUB: not implemented"
	return *new(NewEntity), nil
}

func (rs NewEntityResources) deleteNewEntity(c fuego.ContextNoBody) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}
