
package containers
import (
	"encoding/json"
)

//type ExcalidrawSessionDataRequest struct {
//	SceneData string `form:"sceneData" validate:"required"`
//}
type ExcalidrawSessionDataRequest struct {
	Elements json.RawMessage `json:"elements" validate:"required"` // Accepts array or object
	AppState json.RawMessage `json:"appState" validate:"required"`
}

type ExcalidrawData struct {
    Elements string `validate:"required"`
    State    string `validate:"required"`
}