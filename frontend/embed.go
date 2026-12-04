package frontend

import "embed"

//go:embed index.html admin.html statut.html style.css app.js admin.js statut.js favicon.svg logo.svg
var Fichiers embed.FS
