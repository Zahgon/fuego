package controller

import (
	"context"
	"net/http"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/store"
)

type recipeResource struct {
	RecipeRepository     RecipeRepository
	IngredientRepository IngredientRepository
}

func (rs recipeResource) MountRoutes(s *fuego.Server) { _ = "STUB: not implemented"; return }

func (rs recipeResource) getAllRecipesStandardWithHelpers(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (rs recipeResource) getAllRecipes(c fuego.ContextNoBody) ([]store.Recipe, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs recipeResource) newRecipe(c fuego.ContextWithBody[store.CreateRecipeParams]) (store.Recipe, error) {
	_ = "STUB: not implemented"
	return *new(store.Recipe), nil
}

func (rs recipeResource) getRecipeWithIngredients(c fuego.ContextNoBody) ([]store.GetIngredientsOfRecipeRow, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type RecipeRepository interface {
	CreateRecipe(ctx context.Context, arg store.CreateRecipeParams) (store.Recipe, error)
	DeleteRecipe(ctx context.Context, id string) error
	GetRecipe(ctx context.Context, id string) (store.Recipe, error)
	GetRecipes(ctx context.Context) ([]store.Recipe, error)
	SearchRecipes(ctx context.Context, args store.SearchRecipesParams) ([]store.Recipe, error)
}

var _ RecipeRepository = (*store.Queries)(nil)
