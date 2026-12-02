// Package data embeds the YAML tables that hold every tunable number of the game, so every target reads the same tables without touching the file system.
package data

import "embed"

// FS holds the tables, by file name, and the room layouts under rooms/.
//
//go:embed *.yaml rooms/*.yaml l10n/*.yaml
var FS embed.FS
