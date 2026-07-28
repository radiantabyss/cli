package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

// SpriteCommand mirrors Commands\SpriteCommand.
func SpriteCommand(options *Options) error {
	spriteSvg()
	_ = support.CopyRecursive("static", "public")
	return nil
}

var reStroke = regexp.MustCompile(`stroke=".*?"`)
var reFill = regexp.MustCompile(`fill=".*?"`)
var reSvgTag = regexp.MustCompile(`<svg.*?>`)
var reSpriteVersion = regexp.MustCompile(`VUE_APP_SPRITE_VERSION=.*?\n`)

func spriteSvg() {
	support.ShellExec("npx svg-sprite-generate -d sprites/svgs -o static/sprites.svg")

	sprites := support.FileGetContents("static/sprites.svg")

	//stroke/fill to currentColor unless the value contains "none"
	sprites = reStroke.ReplaceAllStringFunc(sprites, func(m string) string {
		if strings.Contains(m, "none") {
			return m
		}
		return `stroke="currentColor"`
	})
	sprites = reFill.ReplaceAllStringFunc(sprites, func(m string) string {
		if strings.Contains(m, "none") {
			return m
		}
		return `fill="currentColor"`
	})

	sprites = strings.ReplaceAll(sprites, "fill-static", "fill")
	sprites = strings.ReplaceAll(sprites, "stroke-static", "stroke")

	for _, s := range []string{`<?xml version="1.0" encoding="utf-8"?>`, `</svg>`, `<svg xmlns="http://www.w3.org/2000/svg">`} {
		sprites = strings.ReplaceAll(sprites, s, "")
	}

	sprites = strings.ReplaceAll(sprites, "\n</symbol>", "</symbol>\n")
	sprites = strings.ReplaceAll(sprites, "\r\n</symbol>", "</symbol>\n")
	sprites = strings.TrimSpace(sprites)

	//handle no-fill custom attribute
	entries, _ := os.ReadDir(filepath.Join(support.Cwd(), "sprites/svgs"))
	for _, entry := range entries {
		svg := entry.Name()
		contents := support.FileGetContents("sprites/svgs/" + svg)

		//put back svg's attrs
		match := reSvgTag.FindString(contents)
		if match == "" {
			fmt.Print("\n\nError: File " + svg + " is not formatted correctly. <svg> tag should beging and end on the same row.")
			return
		}

		attrs := strings.NewReplacer("<svg", "", ">", "").Replace(match)

		ignoredAttrs := []string{"xmlns", "xmlns:link", "class", "viewBox", "width", "height", "version", "id"}
		for _, ignoredAttr := range ignoredAttrs {
			attrs = regexp.MustCompile(` `+regexp.QuoteMeta(ignoredAttr)+`=".*?"`).ReplaceAllString(attrs, "")
		}

		id := strings.ReplaceAll(svg, ".svg", "")
		reSymbol := regexp.MustCompile(`<symbol.*?id="` + regexp.QuoteMeta(id) + `".*?>`)

		if symbol := reSymbol.FindString(sprites); symbol != "" {
			sprites = strings.ReplaceAll(sprites, symbol, strings.ReplaceAll(symbol, "symbol", "symbol "+attrs+" "))
		}

		//remove fill
		if strings.Contains(contents, "no-fill") {
			if symbol := reSymbol.FindString(sprites); symbol != "" {
				sprites = strings.ReplaceAll(sprites, symbol, strings.ReplaceAll(symbol, `fill="currentColor" `, ` fill="none" `))
			}
		}
	}

	_ = support.FilePutContents("static/sprites.svg", `<svg xmlns="http://www.w3.org/2000/svg">`+sprites+`</svg>`)

	//update env file
	envContents := support.FileGetContents(".env")
	envContents = reSpriteVersion.ReplaceAllLiteralString(envContents, "VUE_APP_SPRITE_VERSION="+support.RandomString(10)+"\n")
	_ = support.FilePutContents(".env", envContents)
}
