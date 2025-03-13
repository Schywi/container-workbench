package knative

type PrefixName string

// Define constants for the status messages
// Should be used when calling GenerateKnativeServiceName to generate the ContainerID 
// from ContainerAvailability model
const (
	Artisy PrefixName = "artisy"
	User   PrefixName = "user"
	API    PrefixName = "api"

	ArtPod  PrefixName = "artpod"  //"krita" or excalidraw
	MLPod   PrefixName = "mlpod"
)