package newEntity

import (
	"sync"
)

type NewEntityServiceImpl struct {
	newEntityRepository map[string]NewEntity
	mu                  sync.RWMutex
}

var _ NewEntityService = &NewEntityServiceImpl{}

func NewNewEntityService() NewEntityService {
	_ = "STUB: not implemented"
	return *new(NewEntityService)
}

func (bs *NewEntityServiceImpl) GetNewEntity(id string) (NewEntity, error) {
	_ = "STUB: not implemented"
	return *new(NewEntity), nil
}

func (bs *NewEntityServiceImpl) CreateNewEntity(input NewEntityCreate) (NewEntity, error) {
	_ = "STUB: not implemented"
	return *new(NewEntity), nil
}

func (bs *NewEntityServiceImpl) GetAllNewEntity() ([]NewEntity, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (bs *NewEntityServiceImpl) UpdateNewEntity(id string, input NewEntityUpdate) (NewEntity, error) {
	_ = "STUB: not implemented"
	return *new(NewEntity), nil
}

func (bs *NewEntityServiceImpl) DeleteNewEntity(id string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}
