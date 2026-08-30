package commands

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// LangCommand mirrors Commands\LangCommand.
func LangCommand(options *Options) error {
	langFilesPath := "static/lang"
	if os.Getenv("PROJECT_TYPE") == "laravel" {
		langFilesPath = "lang"
	}

	terms := langTerms()
	langs := langLangs(langFilesPath)

	translate := options.Has("translate")
	translateApiKey := os.Getenv("DEEPL_KEY")

	if translate && translateApiKey == "" {
		console.Log("Warning! DEEPL API key missing.", "yellow")
	}

	for _, lang := range langs {
		if lang == "en" {
			continue
		}

		contents := support.NewOrderedMap()
		if !options.Has("force") {
			contents = support.ParseOrderedJSON(support.FileGetContents(langFilesPath + "/" + lang + ".json"))
		}

		for _, term := range terms {
			if !contents.Has(term) {
				contents.Set(term, term)
			}
		}

		if translate {
			langTranslate(contents, lang, translateApiKey)
		}

		_ = support.FilePutContents(langFilesPath+"/"+lang+".json", contents.PrettyJSON())

		//check if there are any untranslated terms
		if options.Has("check") {
			var untranslated []string
			for _, term := range contents.Keys() {
				if term == contents.Get(term) {
					untranslated = append(untranslated, term)
				}
			}

			console.Log(lang + ": " + strconv.Itoa(len(untranslated)))
			for _, term := range untranslated {
				console.Log(term)
			}
		}
	}

	if translate && os.Getenv("PROJECT_TYPE") != "laravel" {
		_ = StaticCommand(NewOptions())
	}

	return nil
}

var reLangScss = regexp.MustCompile(`\.scss`)
var reLangCurly = regexp.MustCompile(`\{\{`)
var reLangTag = regexp.MustCompile(`(?s)<t>(.*?)</t>`)              // <t> tags
var reLangPureLiteral = regexp.MustCompile(`^'((?:\\.|[^'\\])*)'$`) // a first arg that is a single quoted string literal

func langTerms() []string {
	files := support.GetFilesRecursive("app")

	var terms []string
	seen := map[string]bool{}

	add := func(term string) {
		//ignore terms with double curly braces
		if reLangCurly.MatchString(term) {
			return
		}
		if !seen[term] {
			seen[term] = true
			terms = append(terms, term)
		}
	}

	for _, file := range files {
		//ignore scss files
		if reLangScss.MatchString(file) {
			continue
		}

		contents, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		src := string(contents)

		//__() calls: capture the whole first argument. if it's a single quoted
		//literal use its unescaped inner text (keeping existing keys stable);
		//otherwise (concatenations, function calls) keep the expression verbatim.
		for _, arg := range langFirstArgs(src) {
			if m := reLangPureLiteral.FindStringSubmatch(arg); m != nil {
				add(strings.ReplaceAll(m[1], "\\'", "'"))
			} else {
				add(arg)
			}
		}

		//<t> tags
		for _, match := range reLangTag.FindAllStringSubmatch(src, -1) {
			add(strings.ReplaceAll(match[1], "\\'", "'"))
		}
	}

	return terms
}

// langFirstArgs returns the verbatim first argument of every __( ... ) call in
// src. It is paren- and string-aware, so commas inside nested calls or string
// literals don't terminate the argument.
func langFirstArgs(src string) []string {
	var args []string

	for i := 0; i+3 <= len(src); i++ {
		if src[i] != '_' || src[i+1] != '_' || src[i+2] != '(' {
			continue
		}

		//require a word boundary before __ so we don't match the tail of a
		//longer identifier (e.g. foo__().
		if i > 0 && isLangWordByte(src[i-1]) {
			continue
		}

		if arg, ok := langScanArg(src, i+3); ok {
			args = append(args, strings.TrimSpace(arg))
		}
	}

	return args
}

// langScanArg scans from pos (just after "__(") and returns the first argument
// text, up to the top-level comma or the closing paren.
func langScanArg(src string, pos int) (string, bool) {
	start := pos
	depth := 0

	for pos < len(src) {
		switch src[pos] {
		case '\'':
			pos = langSkipString(src, pos, '\'')
			continue
		case '"':
			pos = langSkipString(src, pos, '"')
			continue
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return src[start:pos], true
			}
			depth--
		case ',':
			if depth == 0 {
				return src[start:pos], true
			}
		}
		pos++
	}

	return "", false
}

// langSkipString returns the index just past a quote-delimited string beginning
// at src[pos] (the opening quote), honoring backslash escapes.
func langSkipString(src string, pos int, quote byte) int {
	pos++ //opening quote

	for pos < len(src) {
		if src[pos] == '\\' {
			pos += 2
			continue
		}
		if src[pos] == quote {
			return pos + 1
		}
		pos++
	}

	return pos
}

func isLangWordByte(b byte) bool {
	return b == '_' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func langLangs(langFilesPath string) []string {
	entries, _ := os.ReadDir(filepath.Join(support.Cwd(), langFilesPath))

	var langs []string
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".json") {
			langs = append(langs, strings.ReplaceAll(entry.Name(), ".json", ""))
		}
	}

	return langs
}

func langTranslate(contents *support.OrderedMap, lang, apiKey string) {
	if apiKey == "" {
		return
	}

	//batch untranslated terms in chunks (mirrors the PHP 51-term batching)
	var chunks [][]string
	i := 0
	for _, term := range contents.Keys() {
		//check if the key was already translated
		if term != contents.Get(term) {
			continue
		}

		if i > 50 {
			i = 0
		}

		if i == 0 {
			chunks = append(chunks, []string{})
		}

		chunks[len(chunks)-1] = append(chunks[len(chunks)-1], term)
		i++
	}

	for _, chunk := range chunks {
		body, _ := json.Marshal(map[string]any{
			"text":        chunk,
			"source_lang": "EN",
			"target_lang": strings.ToUpper(lang),
		})

		req, err := http.NewRequest("POST", "https://api-free.deepl.com/v2/translate", bytes.NewReader(body))
		if err != nil {
			console.Log("Translation Error: " + err.Error())
			return
		}

		req.Header.Set("Authorization", "DeepL-Auth-Key "+apiKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			console.Log("Translation Error: " + err.Error())
			return
		}

		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			console.Log("Translation Error: " + err.Error())
			return
		}

		var result struct {
			Translations []struct {
				Text string `json:"text"`
			} `json:"translations"`
		}

		if err := json.Unmarshal(data, &result); err != nil {
			continue
		}

		for i, translation := range result.Translations {
			if i < len(chunk) {
				contents.Set(chunk[i], translation.Text)
			}
		}
	}
}
