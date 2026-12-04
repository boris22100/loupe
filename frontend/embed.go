package frontend

import "embed"

//go:embed index.html admin.html style.css app.js admin.js favicon.svg logo.svg
var Fichiers embed.FS
