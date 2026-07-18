package containers

type AvailabilityStatus = string

const (
	StatusInUse        AvailabilityStatus = "in-use"
	StatusAvailable    AvailabilityStatus = "available"
	StatusDeleteFailed AvailabilityStatus = "delete-failed"
	StatusDeleted      AvailabilityStatus = "deleted"
)

type SessionStatus = string

const (
	StatusCompleted SessionStatus = "completed"
	StatusStarted   SessionStatus = "started"
)

// Validator defines an interface for validation operations
type Validator interface {
	Struct(s interface{}) error
	// Add other validation methods you need
	StructPartial(s interface{}, fields ...string) error
	Var(field interface{}, tag string) error
}
