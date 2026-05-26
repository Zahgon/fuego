package store

import (
	"context"

	"github.com/go-fuego/fuego"
)

var _ fuego.InTransformer = (*CreateIngredientParams)(nil)

func (c *CreateIngredientParams) InTransform(context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (i Ingredient) Months() string { _ = "STUB: not implemented"; return "" }
