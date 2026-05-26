package controller

import (
	"image"
	"image/color"
	"net/http"

	"github.com/golang/freetype/truetype"
)

var (
	Title         = "Ewen's Notes"
	SubtitleColor = color.RGBA{200, 200, 200, 0xff}
	TitleColor    = color.RGBA{255, 255, 255, 0xff}
	LineColor     = color.RGBA{0x3D, 0xAE, 0xE3, 0xff}

	Font     *truetype.Font = nil
	FontFile                = "./Raleway-Regular.ttf"

	width  = 400
	height = 200
	lineY  = 120
	startX = 32
)

func OpenGraphHandler(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Set color for each pixel.

func addLabel(img *image.RGBA, x, y int, size float64, label string, color color.RGBA) {
	_ = "STUB: not implemented"
	return
}
