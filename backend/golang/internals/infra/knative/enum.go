package knative

type PrefixName string

// Define constants for the status messages
// Should be used when calling GenerateKnativeServiceName to generate the service name
// for the resource lifecycle model.
const (
	Containers PrefixName = "containers"
	User       PrefixName = "user"
	API        PrefixName = "api"

	ContainerPod PrefixName = "container-pod"
	MLPod        PrefixName = "mlpod"
)
