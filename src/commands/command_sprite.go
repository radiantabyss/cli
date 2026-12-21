package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

// SpriteCommand mirrors Commands\SpriteCommand.
func SpriteCommand(options *Options) error {
	spritePng()
	spriteSvg()
	return nil
}

var reStroke = regexp.MustCompile(`stroke=".*?"`)
var reFill = regexp.MustCompile(`fill=".*?"`)
var reSvgTag = regexp.MustCompile(`<svg.*?>`)
var reSpriteVersion = regexp.MustCompile(`VUE_APP_SPRITE_VERSION=.*?\n`)

func spriteSvg() {
	sprites := buildSvgSprite()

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
		if entry.IsDir() || !strings.HasSuffix(svg, ".svg") {
			continue
		}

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

	finalSprite := dedupeSvgAttrs(`<svg xmlns="http://www.w3.org/2000/svg">` + sprites + `</svg>`)
	_ = support.FilePutContents("public/sprites.svg", finalSprite)

	//update env file
	envContents := support.FileGetContents(".env")
	envContents = reSpriteVersion.ReplaceAllLiteralString(envContents, "VUE_APP_SPRITE_VERSION="+support.RandomString(10)+"\n")
	_ = support.FilePutContents(".env", envContents)
}

var reSvgOpen = regexp.MustCompile(`<svg[^>]*>`)
var reSvgViewBox = regexp.MustCompile(`viewBox="([^"]*)"`)
var reSvgWidth = regexp.MustCompile(`width="([0-9.]+)`)
var reSvgHeight = regexp.MustCompile(`height="([0-9.]+)`)
var reSvgCloseTrail = regexp.MustCompile(`(?s)</svg>\s*$`)
var reSvgComment = regexp.MustCompile(`(?s)<!--.*?-->`)

// buildSvgSprite combines sprites/svgs/*.svg into one <symbol> sprite natively
// (replaces the svg-sprite-generate tool). It produces the same intermediate the
// post-processing in spriteSvg expects: each source's inner markup wrapped in a
// <symbol id="<file>" viewBox="..."> element, inside an xmlns'd <svg> wrapper.
func buildSvgSprite() string {
	entries, _ := os.ReadDir(filepath.Join(support.Cwd(), "sprites/svgs"))

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".svg") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	var symbols strings.Builder
	for _, name := range names {
		contents := support.FileGetContents("sprites/svgs/" + name)

		//opening <svg ...> tag (single line, like the sources)
		open := reSvgOpen.FindString(contents)
		if open == "" {
			continue
		}

		//viewBox, falling back to width/height
		viewBox := ""
		if m := reSvgViewBox.FindStringSubmatch(open); m != nil {
			viewBox = m[1]
		} else if w := reSvgWidth.FindStringSubmatch(open); w != nil {
			if h := reSvgHeight.FindStringSubmatch(open); h != nil {
				viewBox = "0 0 " + w[1] + " " + h[1]
			}
		}

		//inner markup: between the opening tag and the closing </svg>, minus comments
		inner := contents[strings.Index(contents, open)+len(open):]
		inner = reSvgCloseTrail.ReplaceAllString(inner, "")
		inner = reSvgComment.ReplaceAllString(inner, "")
		inner = strings.TrimSpace(inner)

		id := strings.TrimSuffix(name, ".svg")
		symbols.WriteString(`<symbol id="` + id + `"`)
		if viewBox != "" {
			symbols.WriteString(` viewBox="` + viewBox + `"`)
		}
		symbols.WriteString(`>` + inner + `</symbol>` + "\n")
	}

	return `<?xml version="1.0" encoding="utf-8"?>` + "\n" +
		`<svg xmlns="http://www.w3.org/2000/svg">` + "\n" +
		symbols.String() +
		`</svg>`
}

// an element open/self-closing tag: `<name ...attrs...>`; quoted values are
// consumed whole so a `>` inside an attribute value doesn't end the match early.
var reSvgElement = regexp.MustCompile(`<[a-zA-Z][\w:.-]*(?:"[^"]*"|'[^']*'|[^>"'])*>`)

// a single name="value" / name='value' attribute.
var reSvgAttr = regexp.MustCompile(`[\w:.-]+\s*=\s*(?:"[^"]*"|'[^']*')`)
var reSvgAttrName = regexp.MustCompile(`^[\w:.-]+`)

// dedupeSvgAttrs removes duplicate attributes (keeping the first, as an HTML
// parser would) from every element tag in the sprite. A repeated attribute is a
// fatal XML error, and the sprite is served as an external file parsed as strict
// XML by `<use href="sprites.svg#id">`, so one duplicate in any source icon would
// drop every symbol after it. Messy source SVGs — and the fill/stroke ->
// currentColor rewrite collapsing two colors into two identical values — can
// produce e.g. stroke="currentColor" twice; this keeps the output valid XML.
func dedupeSvgAttrs(svg string) string {
	return reSvgElement.ReplaceAllStringFunc(svg, func(tag string) string {
		seen := map[string]bool{}

		return reSvgAttr.ReplaceAllStringFunc(tag, func(attr string) string {
			name := reSvgAttrName.FindString(attr)
			if seen[name] {
				return "" //drop the repeat
			}

			seen[name] = true
			return attr
		})
	})
}
