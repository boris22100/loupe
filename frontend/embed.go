package frontend

import "embed"

//go:embed index.html admin.html style.css app.js admin.js
var Fichiers embed.FS
