import torch
from diffusers import StableDiffusionPipeline
from transformers import AutoTokenizer, AutoModelForCausalLM, AutoFeatureExtractor
 
# This loader preserves the original model experiment layout. Some model
# dependencies were expected to be installed from upstream repositories rather
# than from a locked application environment.
def load_flux_model():
    model_id = "black-forest-labs/FLUX.1-dev"  # The model's Hugging Face ID
    device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
    if device.type == "cuda":
        pipe = StableDiffusionPipeline.from_pretrained(
            model_id, revision="fp16", torch_dtype=torch.float16
        )
    else:
        pipe = StableDiffusionPipeline.from_pretrained(model_id)
    pipe.to(device)
    return pipe


def load_llama_vision_model():
    model_id = "kadirnar/Llama-3.2-1B-Vision"  # Community model ID
    # Load the tokenizer and model
    tokenizer = AutoTokenizer.from_pretrained(model_id)
    model = AutoModelForCausalLM.from_pretrained(model_id)
    # If the model requires image processing, load a feature extractor (if available)
    try:
        feature_extractor = AutoFeatureExtractor.from_pretrained(model_id)
    except Exception:
        feature_extractor = None
    # Move model to CPU (or GPU if available and desired)
    device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
    model.to(device)
    return {"model": model, "tokenizer": tokenizer, "feature_extractor": feature_extractor}
