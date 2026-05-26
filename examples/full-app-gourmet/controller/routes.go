package controller

import (
	"time"

	"github.com/go-fuego/fuego"
)

// Resource is the global struct that holds useful sources of information available for the controllers.
// Usually not used directly, but passed to the controllers.
type Resource struct {
	DosingQueries      DosingRepository
	RecipesQueries     RecipeRepository
	IngredientsQueries IngredientRepository

	ExternalAPI interface{}            // External API
	Cache       map[string]interface{} // Some cache
	Now         func() time.Time       // Function to get the current time. Mocked in tests.
	Security    fuego.Security         // Security configuration
}

func (rs Resource) MountRoutes(s *fuego.Server) { _ = "STUB: not implemented"; return }

// Me ! Get the current user information

// Only admin and superadmin can access the routes in this group
// Same as above, but with a regex
