package views

import (
	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/store"
)

func (rs Resource) adminDeleteRecipe(c fuego.ContextNoBody) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (rs Resource) adminRecipes(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) adminOneRecipe(c fuego.ContextWithBody[store.UpdateRecipeParams]) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (rs Resource) editRecipe(c fuego.ContextWithBody[store.UpdateRecipeParams]) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (rs Resource) adminAddRecipes(c fuego.ContextWithBody[store.CreateRecipeParams]) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (rs Resource) adminCreateRecipePage(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}

func (rs Resource) adminAddDosing(c fuego.ContextWithBody[store.CreateDosingParams]) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}
