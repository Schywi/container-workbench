
package containers

type ExcalidrawSessionDataRequest struct {
	//ContainerSessionID int64  `form:"container_session_id" validate:"required"`
	Elements          string `form:"elements" validate:"required"` // Store JSON as string
	State              string `form:"state" validate:"required"`    // Store JSON as string
	ImageBlob          []byte `form:"image_blob" validate:"required"` // Image as byte slice
}
