package capacitor

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeJDK makes a folder with a bin/java in it.
func fakeJDK(t *testing.T) string {
	t.Helper()

	home := t.TempDir()
	name := "java"
	if runtime.GOOS == "windows" {
		name = "java.exe"
	}

	if err := os.MkdirAll(filepath.Join(home, "bin"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(home, "bin", name), nil, 0755); err != nil {
		t.Fatal(err)
	}

	return home
}

func TestFindJava(t *testing.T) {
	configured, studio, env, empty := fakeJDK(t), fakeJDK(t), fakeJDK(t), t.TempDir()

	original := studioJavaHome
	defer func() { studioJavaHome = original }()

	for _, test := range []struct {
		name, configured, studio, env, want, err string
	}{
		{"configured wins", configured, studio, env, configured, ""},
		{"wrong configured is an error", empty, studio, env, "", "ANDROID_JAVA_HOME"},
		{"studio before JAVA_HOME", "", studio, env, studio, ""},
		{"JAVA_HOME without studio", "", empty, env, env, ""},
		{"none", "", empty, empty, "", "Java is missing"},
	} {
		t.Run(test.name, func(t *testing.T) {
			studioJavaHome = test.studio
			t.Setenv("ANDROID_JAVA_HOME", test.configured)
			t.Setenv("JAVA_HOME", test.env)
			t.Setenv("PATH", empty)

			_, home, err := FindJava()
			if home != test.want {
				t.Errorf("home = %q, want %q", home, test.want)
			}

			if (err != nil) != (test.err != "") || (err != nil && !strings.Contains(err.Error(), test.err)) {
				t.Errorf("err = %v, want %q", err, test.err)
			}
		})
	}
}
