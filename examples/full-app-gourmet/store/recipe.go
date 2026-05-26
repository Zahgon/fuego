package store

import (
	"context"

	"github.com/go-fuego/fuego"
)

var _ fuego.InTransformer = (*CreateRecipeParams)(nil)

// InTransform implements fuego.InTransformer.
func (c *CreateRecipeParams) InTransform(context.Context) error {
	_ = "STUB: not implemented"
	return nil
}
