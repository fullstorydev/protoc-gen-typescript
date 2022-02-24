package internal

import (
	"embed"
	"io/fs"
)

var (
	//go:embed s
	_assets embed.FS
	Assets, _ = fs.Sub(_assets, "s")
)
