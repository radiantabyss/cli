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
var langTermRegexes = []*regexp.Regexp{
	regexp.MustCompile(`__\('(.*?)'\)`),    // __() function
	regexp.MustCompile(`(?s)<t>(.*?)</t>`), // <t> tags
}

func langTerms() []string {
	files := support.GetFilesRecursive("app")

	var terms []string
	seen := map[string]bool{}

	for _, file := range files {
		//ignore scss files
		if reLangScss.MatchString(file) {
			continue
		}

		contents, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		for _, regex := range langTermRegexes {
			for _, match := range regex.FindAllStringSubmatch(string(contents), -1) {
				//ignore terms with double curly braces
				if reLangCurly.MatchString(match[1]) {
					continue
				}

				term := strings.ReplaceAll(match[1], "\\'", "'")
				if !seen[term] {
					seen[term] = true
					terms = append(terms, term)
				}
			}
		}
	}

	return terms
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
