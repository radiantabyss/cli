package capacitor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFrontScript(t *testing.T) {
	for _, test := range []struct {
		name, scripts, mode, want string
		fails                     bool
	}{
		{"mobile build", `{"build":"","build-mobile":""}`, "", "build-mobile", false},
		{"mobile release", `{"build:release":"","build-mobile":"","build-mobile:release":""}`, "release", "build-mobile:release", false},
		{"mobile without a release never falls back to web", `{"build:release":"","build-mobile":""}`, "release", "", true},
		{"web build", `{"build":"","build:release":""}`, "", "build", false},
		{"web release", `{"build":"","build:release":""}`, "release", "build:release", false},
		{"build without a release isn't used for one", `{"build":""}`, "release", "", false},
		{"no scripts", `{}`, "", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := frontScript(`{"scripts":`+test.scripts+`}`, test.mode)
			if got != test.want || (err != nil) != test.fails {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
}

func TestInjectApp(t *testing.T) {
	www := t.TempDir()
	index := filepath.Join(www, "index.html")
	page := `<head>
    <script type="module" crossorigin src="/assets/index-$1.js"></script>
</head>`
	want := `<head>
    <script>window.VUE_SCRIPT_URL = "/assets/index-$1.js";</script>
    <script type="module" src="capacitor-app.js"></script>
</head>`

	if err := os.WriteFile(index, []byte(page), 0644); err != nil {
		t.Fatal(err)
	}

	for _, rewrote := range []bool{true, false} {
		if got, err := injectApp(www); got != rewrote || err != nil {
			t.Fatalf("got %v, %v, want %v", got, err, rewrote)
		}

		if got, _ := os.ReadFile(index); string(got) != want {
			t.Fatalf("got %s", got)
		}
	}

	_ = os.WriteFile(index, []byte("<head></head>"), 0644)
	if _, err := injectApp(www); err == nil {
		t.Error("no script tag should be an error")
	}
}

func TestPickTarget(t *testing.T) {
	for _, test := range []struct {
		name, output, want string
		phone, fails       bool
	}{
		{"phone", `[{"id":"emulator-5554","name":"x"},{"id":"Pixel","name":"Pixel (emulator)"},{"id":"R5","name":"SM"}]`, "R5", true, false},
		{"emulator", "\n[{\"id\":\"Pixel\",\"name\":\"Pixel (emulator)\"}]\n", "Pixel", false, false},
		{"none", `[]`, "", false, true},
	} {
		id, phone, err := pickTarget([]byte(test.output))
		if id != test.want || phone != test.phone || (err != nil) != test.fails {
			t.Errorf("%s: got %q, %v, %v", test.name, id, phone, err)
		}
	}
}
