package main

import (
	"os"
	"text/template"
)

func main() {
	t := template.Must(template.New("t").Parse("Hello, {{.Name}}! You have {{len .Items}} items.\n{{range .Items}}- {{.}}\n{{end}}"))
	t.Execute(os.Stdout, map[string]any{
		"Name":  "Gopher",
		"Items": []string{"book", "pen"},
	})
}
