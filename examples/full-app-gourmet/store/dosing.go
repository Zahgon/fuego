package store

import (
	"context"

	"github.com/go-fuego/fuego"
)

var _ fuego.InTransformer = (*CreateDosingParams)(nil)

func (d *CreateDosingParams) InTransform(context.Context) error {
	_ = "STUB: not implemented"
	return nil
}
