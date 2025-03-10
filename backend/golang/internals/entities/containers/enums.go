package containers

type ContainerAvailabilityStatus = string
const (
    StatusInUse  ContainerAvailabilityStatus       = "in-use"
    StatusAvailable ContainerAvailabilityStatus = "available"
	StatusDeleteFailed ContainerAvailabilityStatus = "delete-failed"
	StatusDeleted ContainerAvailabilityStatus = "deleted"
)


type ContainerSessionStatus = string

const (
    StatusCompleted  ContainerSessionStatus   = "completed"
	StatusStarted  ContainerSessionStatus = "started"
)

// Validator defines an interface for validation operations
type Validator interface {
    Struct(s interface{}) error
    // Add other validation methods you need
    StructPartial(s interface{}, fields ...string) error
    Var(field interface{}, tag string) error
     
}




