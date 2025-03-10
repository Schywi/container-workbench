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
    StatusCompleted  ContainerSessionStatus       = "completed"
	StatusStarted  ContainerSessionStatus = "started"
)




