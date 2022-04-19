package internal

import (
	"embed"
	"io/fs"
)

var (
	//go:embed app/build
	_assets   embed.FS
	Assets, _ = fs.Sub(_assets, "app/build")
)
