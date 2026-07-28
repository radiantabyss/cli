// Package console mirrors src/Console.php — colored CLI output.
package console

import "fmt"

var foregroundColors = map[string]string{
	"bold": "1", "dim": "2",
	"black": "0;30", "dark_gray": "1;30",
	"blue": "0;34", "light_blue": "1;34",
	"green": "0;32", "light_green": "1;32",
	"cyan": "0;36", "light_cyan": "1;36",
	"red": "0;31", "light_red": "1;31",
	"purple": "0;35", "light_purple": "1;35",
	"brown": "0;33", "yellow": "1;33",
	"light_gray": "0;37", "white": "1;37",
	"normal": "0;39", "grey": "1;30",
}

// Colorize wraps a string in the ANSI code for the given color name.
func Colorize(color, str string) string {
	code, ok := foregroundColors[color]
	if !ok {
		code = foregroundColors["normal"]
	}

	return "\033[" + code + "m" + str + "\033[0m"
}

func Normal(str string) string      { return Colorize("normal", str) }
func Green(str string) string       { return Colorize("green", str) }
func Red(str string) string         { return Colorize("red", str) }
func Yellow(str string) string      { return Colorize("yellow", str) }
func Grey(str string) string        { return Colorize("grey", str) }
func LightPurple(str string) string { return Colorize("light_purple", str) }
func LightCyan(str string) string   { return Colorize("light_cyan", str) }

// Log prints a colored line, like Console::log().
func Log(str string, color ...string) {
	c := "normal"
	if len(color) > 0 {
		c = color[0]
	}

	fmt.Print(Colorize(c, str+"\n"))
}

// Error prints "Error: <message>", like Console::error().
func Error(err string) {
	fmt.Print(Colorize("red", "Error: "))
	Log(err)
}
