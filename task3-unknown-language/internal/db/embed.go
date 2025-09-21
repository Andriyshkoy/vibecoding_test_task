// Package db hosts database connectivity helpers and embedded migrations.
package db

import "embed"

// Migrations holds SQLite migration files.
//
//go:embed migrations/*.sql
var Migrations embed.FS
