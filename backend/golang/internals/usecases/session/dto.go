package session

 

type OrchestrationRequest struct {
	Text string `json:"text" validate:"required"`
}

type LlamaResponse struct {
	Result string `json:"result"`
}

type TTSResponse struct {
	Audio      string `json:"audio"`
	SampleRate int    `json:"sample_rate"`
}

type FluxResponse struct {
	GeneratedImage string `json:"generated_image"`
}

type OrchestrationResponse struct {
	Feedback       string `json:"feedback"`
	Audio          string `json:"audio"`
	SampleRate     int    `json:"sample_rate"`
	GeneratedImage string `json:"generated_image"`
}