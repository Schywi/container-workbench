import pytest
import httpx
import json

BASE_URL = "http://localhost:8081"  # Adjust if your service runs on a different host/port

def test_llama_vision_infer():
    payload = {"text": "test image prompt"}
    response = httpx.post(f"{BASE_URL}/llama-vision/infer", json=payload)
    assert response.status_code == 200
    assert "result" in response.json()
    assert "Mocked LlamaVision output for prompt: test image prompt" in response.json()["result"]

def test_kokoro_tts_synthesize():
    payload = {"text": "test speech text"}
    response = httpx.post(f"{BASE_URL}/kokoro_tts/synthesize", json=payload)
    assert response.status_code == 200
    assert "audio" in response.json()
    assert "sample_rate" in response.json()
    # Basic check to ensure audio is a string (base64) and sample rate is an integer
    assert isinstance(response.json()["audio"], str)
    assert isinstance(response.json()["sample_rate"], int)

#def test_flux_t2i_generate():
 #   payload = {"prompt": "test text to image prompt"}
  #  response = httpx.post(f"{BASE_URL}/flux_t2i/generate", json=payload)
   # assert response.status_code == 200
    #assert "generated_image" in response.json()
    # Basic check to ensure generated_image is a base64 string
    #assert isinstance(response.json()["generated_image"], str)

def test_flux_t2i_generate():
    payload = {"prompt": "test text to image prompt"}
    response = httpx.post(f"{BASE_URL}/flux_t2i/generate", json=payload)
    assert response.status_code == 200
    assert "generated_image" in response.json()
    # Check if generated_image is a non-empty string
    assert isinstance(response.json()["generated_image"], str)
    assert len(response.json()["generated_image"]) > 0
    # Attempt to decode the base64 string to verify it's a valid base64
    try:
        base64.b64decode(response.json()["generated_image"])
    except base64.binascii.Error:
        pytest.fail("generated_image is not a valid base64 string")

 
if __name__ == "__main__":
    # To run the tests directly from this file (for development/debugging)
    import os
    # Make sure you have pytest and httpx installed: pip install pytest httpx
    os.system("pytest")