package controller

import (
	"context"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/store"
)

type ingredientResource struct {
	IngredientRepository IngredientRepository
}

func (rs ingredientResource) MountRoutes(s *fuego.Server) { _ = "STUB: not implemented"; return }

func (rs ingredientResource) getAllIngredients(c fuego.ContextNoBody) ([]store.Ingredient, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type CreateIngredient struct {
	Name        string `json:"name" validate:"required,min=3,max=20"`
	Description string `json:"description"`
}

func (ci *CreateIngredient) InTransform(context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (rs ingredientResource) newIngredient(c fuego.ContextWithBody[CreateIngredient]) (store.Ingredient, error) {
	_ = "STUB: not implemented"
	return *new(store.Ingredient), nil
}

type IngredientRepository interface {
	CreateIngredient(ctx context.Context, arg store.CreateIngredientParams) (store.Ingredient, error)
	GetIngredient(ctx context.Context, id string) (store.Ingredient, error)
	GetIngredients(ctx context.Context) ([]store.Ingredient, error)
	GetIngredientsOfRecipe(ctx context.Context, recipeID string) ([]store.GetIngredientsOfRecipeRow, error)
}

var _ IngredientRepository = (*store.Queries)(nil)
