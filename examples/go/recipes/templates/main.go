package main

import (
	"fmt"
	"html/template" // not text/template, which doesn't escape
	"io"
	"os"
)

const page = `<h1>{{ .Title }}</h1>
{{- if .Comments }}
<ul>
  {{- range .Comments }}
  <li>{{ .Author }}: {{ .Text }}</li>
  {{- end }}
</ul>
{{- else }}
<p>No comments yet.</p>
{{- end }}
`

type Comment struct{ Author, Text string }

type Page struct {
	Title    string
	Comments []Comment
}

// Parsed once. To load a folder, use template.ParseGlob("templates/*.html").
var pages = template.Must(template.New("page.html").Parse(page))

func render(w io.Writer, p Page) error {
	return pages.ExecuteTemplate(w, "page.html", p)
}

func main() {
	p := Page{"Hello", []Comment{{"Ada", "<script>alert(1)</script>"}}}
	if err := render(os.Stdout, p); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
