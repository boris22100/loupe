package frontend

import "embed"

//go:embed index.html style.css app.js
var Fichiers embed.FS
