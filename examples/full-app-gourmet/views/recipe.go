package views

import (
	"context"
	"net/http"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/store"
)

// Resource is the struct that holds useful sources of information available for the controllers.
type Resource struct {
	DosingQueries      DosingRepository
	RecipesQueries     RecipeRepository
	IngredientsQueries IngredientRepository
	MetaQueries        MetaRepository
}

func (rs Resource) showRecipesStd(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (rs Resource) robots(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (rs Resource) showIndex(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) showRecipes(c fuego.ContextNoBody) (*fuego.DataOrTemplate[[]store.Recipe], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs Resource) relatedRecipes(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) showSingleRecipes2(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) searchRecipes(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) fastRecipes(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) healthyRecipes(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) showRecipesList(c fuego.ContextNoBody) (fuego.CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *new(fuego.CtxRenderer), nil
}

func (rs Resource) addRecipe(c fuego.ContextWithBody[store.CreateRecipeParams]) (fuego.CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *new(fuego.CtxRenderer), nil
}

func (rs Resource) RecipePage(c fuego.ContextNoBody) (fuego.CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *new(fuego.CtxRenderer), nil
}

type RecipeRepository interface {
	CreateRecipe(ctx context.Context, arg store.CreateRecipeParams) (store.Recipe, error)
	DeleteRecipe(ctx context.Context, id string) error
	GetRecipe(ctx context.Context, id string) (store.Recipe, error)
	UpdateRecipe(ctx context.Context, arg store.UpdateRecipeParams) (store.Recipe, error)
	GetRecipes(ctx context.Context) ([]store.Recipe, error)
	GetRandomRecipes(ctx context.Context) ([]store.Recipe, error)
	SearchRecipes(ctx context.Context, params store.SearchRecipesParams) ([]store.Recipe, error)
}

var _ RecipeRepository = (*store.Queries)(nil)
