package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var in = bufio.NewReader(os.Stdin)

// Ask prints a prompt and returns a trimmed line. Empty input keeps def.
func Ask(label, def string) string {
	if def != "" {
		fmt.Printf("%s [%s]: ", label, def)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, err := in.ReadString('\n')
	if err != nil {
		return def
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return line
}

// AskRequired keeps asking until non-empty (or def is non-empty and accepted).
func AskRequired(label, def string) string {
	for {
		v := Ask(label, def)
		if strings.TrimSpace(v) != "" {
			return v
		}
		fmt.Println("value is required")
	}
}

// Confirm asks y/n with a default.
func Confirm(label string, defYes bool) bool {
	def := "y/N"
	if defYes {
		def = "Y/n"
	}
	ans := strings.ToLower(Ask(label+" ("+def+")", ""))
	if ans == "" {
		return defYes
	}
	return ans == "y" || ans == "yes"
}

// AskList asks for a comma-separated list, falling back to def.
func AskList(label string, def []string) []string {
	joined := strings.Join(def, ",")
	raw := Ask(label, joined)
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return def
	}
	return out
}

// ReadLine reads one line from stdin (for interactive CLI mode responses).
func ReadLine(promptText string) (string, error) {
	fmt.Print(promptText)
	line, err := in.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
