import os
import json
import base64
import io
import logging
import requests

from fastapi import FastAPI, Request, HTTPException
from starlette.responses import JSONResponse
import uvicorn
from kokoro import KPipeline
import soundfile as sf
import torch
from fastapi.middleware.cors import CORSMiddleware

from minio import Minio


logger = logging.getLogger("kserve.mock")
app = FastAPI()

# Configure CORS
origins = [
    "http://localhost:5173",
    "*",
]

app.add_middleware(
    CORSMiddleware,
    allow_origins=origins,
    allow_credentials=True,
    allow_methods=["*"],  # Allows all HTTP methods (GET, POST, PUT, DELETE, etc.)
    allow_headers=["*"],  # Allows all headers
)


# ---------------- Utility Functions ----------------

def upload_to_presigned_url(presigned_url: str, file_bytes: bytes, content_type: str):
    """Upload a file to a MinIO bucket via a presigned URL."""
    try:
        presigned_url = presigned_url.replace("http://localhost:9000", "http://minio:9000")
    
        headers = {"Content-Type": content_type}
        response = requests.put(presigned_url, data=file_bytes, headers=headers)
        response.raise_for_status()
    except requests.exceptions.RequestException as e:
        raise HTTPException(status_code=500, detail=f"Failed to upload file: {str(e)}")


# ---------------- Mock Model Implementations ----------------

class LlamaVisionModel:
    async def predict(self, request: Request) -> dict:
        # Mock logic: Return a dummy text output based on the input prompt.
        data = await request.json()
        text_prompt = data.get("prompt", "default prompt")
        result_text = f"Mocked LlamaVision output for prompt: {text_prompt}"
        return {"result": result_text}


class KokoroTTSModel:
    def __init__(self):
        self.pipeline = KPipeline(lang_code='a')
        self.minio_client = Minio(
            "minio.minio-tenant.svc.cluster.local:9000", # uses docker network
            access_key=os.getenv("MINIO_ACCESS_KEY", "minioadmin"),
            secret_key=os.getenv("MINIO_SECRET_KEY", "minioadmin"),
            secure=False  # Set to True if you configure HTTPS for MinIO
        )
        self.bucket_name = "generated"

    async def predict(self, request: Request) -> dict:
	logger.info("Initializing AudioPredictionModel...")
        data = await request.json()
        text = data.get("prompt", "default text")
        voice = data.get("voice", "af_heart")  # Default voice
        object_name = data.get("name", "generated/session/audio.wav")
        logger.info("Text-to-speech pipeline loaded successfully.")

        generator = self.pipeline(text, voice=voice)
        audio_data = []
        sample_rate = 24000
        logger.info(f" Converting raw audio data to WAV format...")
            
        
        for i, (gs, ps, audio) in enumerate(generator):
            audio_data.extend(audio.tolist())  # Append audio chunks

        # Convert the list of floats to bytes (e.g., using soundfile)
        virtual_file = io.BytesIO()
        sf.write(virtual_file, audio_data, sample_rate, format='WAV')
        audio_bytes = virtual_file.getvalue()

        content_type = "audio/wav"
        
        self.minio_client.put_object(
                self.bucket_name,
                object_name,
                io.BytesIO(audio_bytes),
                len(audio_bytes),
                content_type=content_type
            )
        
        # upload_to_presigned_url(url, audio_bytes, "audio/wav")
        audio_base64 = base64.b64encode(audio_bytes).decode('utf-8')
        logger.info(f"Audio uploaded successfully to Minio")


        return {"audio": audio_base64, "sample_rate": sample_rate}


class FluxTextToImageModel:
    async def predict(self, request: Request) -> dict:
        # Mock logic: Return a dummy base64 string representing an image.
        data = await request.json()
        prompt = data.get("prompt", "default prompt")
        url = data.get("putUrl", "")
        if not url:
            return

        dummy_str = f"Image for prompt: {prompt}"
        dummy_b64 = base64.b64encode(dummy_str.encode("utf-8")).decode("utf-8")
       # upload_to_presigned_url(url, dummy_b64.encode(), "image/png")

        return {"generated_image": dummy_b64}


# ---------------- Endpoints ----------------

# Instantiate mock model services
llama_model = LlamaVisionModel()
kokoro_tts_model = KokoroTTSModel()
flux_t2i_model = FluxTextToImageModel()

@app.post("/llama-vision/infer")
async def llama_vision_infer(request: Request):
    try:
        return JSONResponse(await llama_model.predict(request))
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@app.post("/kokoro_tts/synthesize")
async def kokoro_tts_synthesize(request: Request):
    try:
        return JSONResponse(await kokoro_tts_model.predict(request))
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@app.post("/flux_t2i/generate")
async def flux_t2i_generate(request: Request):
    try:
        return JSONResponse(await flux_t2i_model.predict(request))
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8081)
