package assets

import (
	_ "embed"
)

//go:embed openapi.yaml
var Openapiyaml []byte

//go:embed static/logo.svg
var Logo []byte
