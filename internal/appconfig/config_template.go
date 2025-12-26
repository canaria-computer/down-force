package appconfig

import _ "embed"

//go:embed config.template.yaml
var ConfigTemplate string
