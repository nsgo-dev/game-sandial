// Package data embeds the YAML tables that hold every tunable number of the game, so every target reads the same tables without touching the file system.
package data

import "embed"

// FS holds the tables, by file name, the room layouts under rooms/ and the chunks of levels under chunks/.
//
//go:embed *.yaml rooms/*.yaml chunks/*.yaml l10n/*.yaml
var FS embed.FS
