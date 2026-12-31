package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// Bangla holds the Bangla of every text on the student pages, for the words the server draws itself.
//
//go:embed js/lang/bn.ts
var Bangla string
