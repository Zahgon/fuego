package views

import (
	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/store"
)

func (rs Resource) adminOneIngredient(c fuego.ContextWithBody[store.UpdateIngredientParams]) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (rs Resource) adminIngredientCreationPage(c fuego.ContextWithBody[store.CreateIngredientParams]) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (rs Resource) adminCreateIngredient(c fuego.ContextWithBody[store.CreateIngredientParams]) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (rs Resource) adminIngredients(c fuego.ContextNoBody) (fuego.Templ, error) {
	_ = "STUB: not implemented"
	return *new(fuego.Templ), nil
}
