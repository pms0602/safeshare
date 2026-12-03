package webassets

import "embed"

//go:embed templates/index.html static/*
var Files embed.FS
