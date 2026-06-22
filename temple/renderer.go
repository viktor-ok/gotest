// Package temple implements a templating engine.
package temple

import (
	"embed"
	"html/template"
	"io"
)

type Post struct {
	Title       string
	Body        string
	Description string
	Tags        []string
}

//go:embed "templates/*"
var postTemplate embed.FS

type PostRenderer struct {
	templ *template.Template
}

// NewPostRenderer creamos esta func para renderizar la plantilla
// solo una vez para muchas llamadas.
func NewPostRenderer() (*PostRenderer, error) {
	templ, err := template.ParseFS(postTemplate, "templates/*.gotmpl")
	if err != nil {
		return nil, err
	}

	return &PostRenderer{templ: templ}, nil
}

func (r *PostRenderer) Render(wr io.Writer, p Post) error {
	if err := r.templ.ExecuteTemplate(wr, "blog.gotmpl", p); err != nil {
		return err
	}
	return nil
}
