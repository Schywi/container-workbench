import os
import base64
import logging
import io
import torch
import ray
from PIL import Image

from dotenv import load_dotenv
from fastapi import FastAPI, Request
from starlette.responses import JSONResponse, StreamingResponse
from ray import serve

from models import load_flux_model , load_llama_vision_model
from tts_model import load_kokoro_tts_model, load_phoneme_mapping, text_to_phonemes,phonemes_to_token_ids,infer_kokoro_tts


logger = logging.getLogger("ray.serve")
app = FastAPI()

#  If an image is provided and a feature extractor is available, the code decodes and preprocesses the image before updating the inputs. (In an actual implementation, you would follow the model’s multimodal input conventions.)
@serve.deployment(name="LlamaVisionDeployment")
@serve.ingress(app)
class LlamaVisionDeployment:
    def __init__(self):
        self.model_data = load_llama_vision_model()
        self.model = self.model_data["model"]
        self.tokenizer = self.model_data["tokenizer"]
        self.feature_extractor = self.model_data["feature_extractor"]
        self.device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
    
    @app.post("/llama-vision/infer")
    async def infer(self, request: Request):
        data = await request.json()
        text_prompt = data.get("text", "")
        image_b64 = data.get("image", None)
        
        # Prepare text inputs
        inputs = self.tokenizer(text_prompt, return_tensors="pt").to(self.device)
        
        # If an image is provided and a feature extractor exists, process the image
        if image_b64 and self.feature_extractor:
            image_bytes = base64.b64decode(image_b64)
            image = Image.open(io.BytesIO(image_bytes)).convert("RGB")
            # Preprocess the image for the model (this step may differ based on model requirements)
            image_inputs = self.feature_extractor(images=image, return_tensors="pt").to(self.device)
            # For illustration, we simply combine image and text inputs in a dummy way.
            # In practice, consult the model documentation for how to fuse modalities.
            inputs.update(image_inputs)
        
        # Generate output using the model
        outputs = self.model.generate(**inputs)
        result_text = self.tokenizer.decode(outputs[0], skip_special_tokens=True)
        return JSONResponse({"result": result_text})



@serve.deployment(name="KokoroTTSDeployment")
@serve.ingress(app)
class KokoroTTSDeployment:
    def __init__(self):
        self.sess, self.voices = load_kokoro_tts_model()
        self.mapping = load_phoneme_mapping('./config.json')
    
    @app.post("/synthesize")
    async def synthesize(self, request: Request):
        data = await request.json()
        text = data.get("text", "")
        phonemes = text_to_phonemes(text)
        tokens = phonemes_to_token_ids(phonemes, self.mapping)
        audio = infer_kokoro_tts(self.sess, self.voices, tokens)
        return JSONResponse({"audio": audio.tolist()})

 
@serve.deployment(name="FluxTextToImageDeployment")
@serve.ingress(app)
class FluxTextToImageDeployment:
    # Generating Multiple Images:
# To generate multiple images from a single prompt, you can utilize the num_images_per_prompt parameter in the FluxPipeline. This parameter specifies how many images to generate for each prompt.
# images = pipe(prompt, num_images_per_prompt=3).images
# In this example, pipe is your FluxPipeline instance, and setting num_images_per_prompt=3 will generate three images for the given prompt.
# 2. Setting Image Dimensions:
# You can specify the desired height and width of the generated images using the height and width parameters.
# image = pipe(prompt, height=512, width=512).images[0]
# result = pipe(prompt, num_images_per_prompt=1, height=256, width=256)

    def __init__(self):
        # Load the FLUX model when the deployment starts
        self.pipe = load_flux_model()

    @app.post("/flux/generate")
    async def generate_image(self, request: Request):
        data = await request.json()
        prompt = data.get("prompt", "")
        
        # Generate an image from the prompt
        result = self.pipe(prompt)
        image = result.images[0]  # A PIL Image
        
        # Encode the PIL image to a base64 string
        buffered = io.BytesIO()
        image.save(buffered, format="PNG")
        img_b64 = base64.b64encode(buffered.getvalue()).decode("utf-8")
        
        return JSONResponse({"generated_image": img_b64})



# Orchestrator to combine the above models
@serve.deployment(name="OrchestratorDeployment")
@serve.ingress(app)
class OrchestratorDeployment:
    def __init__(self):
        self.gpt4_handle = LlamaVisionDeployment.get_handle()
        self.tts_handle = KokoroTTSDeployment.get_handle()
        self.text2img_handle = FluxTextToImageDeployment.get_handle()

    @app.post("/orchestrate")
    async def orchestrate(self, request: Request):
        data = await request.json()
        image_b64 = data.get("image", "")
        # Call miniGPT-4 to get feedback
        feedback_resp = await self.gpt4_handle.get_feedback.remote(request)
        feedback = (await feedback_resp)["feedback"]
        # Synthesize audio from feedback
        tts_resp = await self.tts_handle.synthesize.remote(Request({"text": feedback}))
        audio = (await tts_resp)["audio"]
        # Generate an image from the feedback prompt
        text2img_resp = await self.text2img_handle.generate_image.remote(Request({"prompt": feedback}))
        generated_image = (await text2img_resp)["generated_image"]
        return JSONResponse({
            "feedback": feedback,
            "audio": audio,
            "generated_image": generated_image
        })


 
# Deploy all services
if __name__ == "__main__":
    env_var  = os.environ.get("ENVIRONMENT")  # Get environment variable
    if env_var is None:  
        load_dotenv()  # Load from .env if not set
        env_var = os.environ.get("ENVIRONMENT")  # Try again after loading
        print(f"ENVIRONMENT: {env_var}")

    if env_var == "local":
        ray.init(address="ray://ray-head:10001")  # Connect to Docker Compose Ray
        serve.start(detached=True, http_options={"host": "0.0.0.0"})  # Start Serve
        print("Running in local mode.") # Print to know the mode.
    else:  # dev or prod or any other non-local
        ray.init(ignore_reinit_error=True)  # Kubernetes mode
        serve.start() # Start Serve
        print(f"Running in {env_var or 'Kubernetes'} mode.") # Print to know the mode.

    LlamaVisionDeployment.deploy()
    KokoroTTSDeployment.deploy()
    FluxTextToImageDeployment.deploy()
    OrchestratorDeployment.deploy()

    routes = {  # Define ALL routes here
        "/llama_vision": LlamaVisionDeployment.get_handle(),  # Add route for LlamaVision
        "/kokoro_tts": KokoroTTSDeployment.get_handle(),
        "/flux_t2i": FluxTextToImageDeployment.get_handle(),  # Add route for Flux
        "/orchestrate": OrchestratorDeployment.get_handle(),  # Add route for Orchestrator
    }

    serve.run(routes)  # Run with all routes configured


    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
