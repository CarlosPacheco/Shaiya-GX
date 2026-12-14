package main

import (
	"image"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
)

type clientGraphics interface {
	draw(*app.App, int, int, bool) (image.Image, error)
	drain()
	close()
}
