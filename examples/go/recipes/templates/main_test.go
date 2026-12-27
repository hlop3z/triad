package main

import (
	"html/template"
	"io"
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	for _, c := range []struct {
		page Page
		want string
	}{
		{Page{"A & B", nil}, "<h1>A &amp; B</h1>\n<p>No comments yet.</p>\n"},
		{
			Page{"Hi", []Comment{{"Ada", "<b>"}}},
			"<h1>Hi</h1>\n<ul>\n  <li>Ada: &lt;b&gt;</li>\n</ul>\n",
		},
	} {
		var got strings.Builder
		if err := render(&got, c.page); err != nil || got.String() != c.want {
			t.Errorf("got %q, %v", got.String(), err)
		}
	}
}

// Claims made on the page.
func TestContext(t *testing.T) {
	var got strings.Builder
	tpl := template.Must(template.New("").Parse(`<a href="{{ . }}">`))
	if err := tpl.Execute(&got, "javascript:alert(1)"); err != nil || !strings.Contains(got.String(), "#ZgotmplZ") {
		t.Errorf("got %q, %v", got.String(), err)
	}
	if template.Must(template.New("").Parse("{{ .Nope }}")).Execute(io.Discard, Page{}) == nil {
		t.Error("a missing field should fail")
	}
	got.Reset()
	if err := template.Must(template.New("").Parse("{{ .nope }}")).Execute(&got, map[string]string{}); err != nil {
		t.Error(err)
	}
}
