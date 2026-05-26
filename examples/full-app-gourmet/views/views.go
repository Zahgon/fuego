package views

import (
	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/option"
	"github.com/go-fuego/fuego/param"
)

var optionPagination = option.Group(
	option.QueryInt("page", "Page number", param.Default(1), param.Example("1st page", 1), param.Example("42nd page", 42)),
	option.QueryInt("perPage", "Number of items per page", param.Default(20)),
)

func (rs Resource) Routes(s *fuego.Server) {
	_ = "STUB: not implemented"
	// Public Pages
	return
}

// Public Chunks

// Admin Pages
