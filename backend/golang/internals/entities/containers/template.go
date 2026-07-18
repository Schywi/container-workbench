package containers

import (
	"html/template"
	"net/http"
)

type SessionViewData struct {
	SessionURL string
}

type Template interface {
	RenderSessionInline(w http.ResponseWriter, data *SessionViewData) error
}

type tmpl struct{}

func NewTemplate() *tmpl {
	return &tmpl{}
}

func (t *tmpl) RenderSessionInline(w http.ResponseWriter, data *SessionViewData) error {
	const inlineTemplate = `
		<iframe
			id="childFrame"
			src="{{ .SessionURL }}"
			style="width: 100%; height: 100%; border: none;"
			title="Session"
			allow="accelerometer; camera; encrypted-media; geolocation; gyroscope; microphone; midi">
		</iframe>
	`
	tmpl, err := template.New("session").Parse(inlineTemplate)
	if err != nil {
		return err
	}
	return tmpl.Execute(w, data)
}
