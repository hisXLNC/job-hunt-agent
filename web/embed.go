// Package web holds the pages, built into the program.
package web

import "embed"

//go:embed *.html *.css *.js *.svg pages/*.js phone/* fonts/*
var FS embed.FS
