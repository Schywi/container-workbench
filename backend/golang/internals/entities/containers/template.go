package containers

import (
	"html/template"
	"net/http"
)

// ContainerData holds the dynamic data for the iframe.
type ContainerData struct {
	ContainerURL string
}

// Template defines the interface for rendering HTML.
type Template interface {
	RenderContainerInline(w http.ResponseWriter, data *ContainerData) error
}

type tmpl struct{}

func NewTemplate() *tmpl {
	return &tmpl{}
}

// RenderContainerInline renders an inline HTML template that contains an iframe.
func (t *tmpl) RenderContainerInline(w http.ResponseWriter, data *ContainerData) error {
	const inlineTemplate = `
		<iframe 
			id="childFrame"
			src="{{ .ContainerURL }}" 
			style="width: 100%; height: 100%; border: none;" 
			title="Excalidraw Session"
			allow="accelerometer; camera; encrypted-media; geolocation; gyroscope; microphone; midi">
		</iframe>
	`
	tmpl, err := template.New("container").Parse(inlineTemplate)
	if err != nil {
		return err
	}
	return tmpl.Execute(w, data)
}
