from misaki import en
import os
import json
import numpy as np
from onnxruntime import InferenceSession
from fastapi import FastAPI, Request
from starlette.responses import JSONResponse
from ray import serve
from misaki import en

# Install Misaki in your environment (e.g., in your Dockerfile or requirements)
# !pip install -q misaki[en]


def load_phoneme_mapping(config_path):
    """
    Load phoneme-to-token mapping from the Kokoro config JSON.
    """
    with open(config_path, 'r', encoding='utf-8') as f:
        config = json.load(f)
    return config.get("vocab", {})

def text_to_phonemes(text):
    """
    Convert input text to phonemes using Misaki.
    """
    g2p = en.G2P(trf=False, british=False, fallback=None)  # American English
    phonemes, _ = g2p(text)
    return phonemes.split()

def phonemes_to_token_ids(phonemes, mapping):
    """
    Convert phonemes into token IDs using the Kokoro mapping.
    """
    return [mapping.get(p, 0) for p in phonemes]  # Default to 0 if phoneme not found

def load_kokoro_tts_model():
    """
    Load the Kokoro-82M-v1.0 ONNX model and style vectors.
    """
    model_name = 'model.onnx'  # choose appropriate ONNX model file
    sess = InferenceSession(os.path.join('onnx', model_name))
    voices = np.fromfile('./voices/af.bin', dtype=np.float32).reshape(-1, 1, 256)
    return sess, voices

def infer_kokoro_tts(sess, voices, tokens):
    """
    Run inference on the Kokoro TTS model.
    """
    assert len(tokens) <= 510, f"Token list too long: {len(tokens)}"
    ref_s = voices[len(tokens)]
    input_tokens = [[0] + tokens + [0]]
    speed = np.ones(1, dtype=np.float32)
    audio = sess.run(None, {
        "input_ids": input_tokens,
        "style": ref_s,
        "speed": speed,
    })[0]
    return audio




def convert_text_to_phonemes(text: str) -> str:
    """
    Convert input text to a phoneme string using Misaki.
    This uses American English (trf=False) per the docs.
    """
    g2p = en.G2P(trf=False, british=False, fallback=None)
    phonemes, _ = g2p(text)
    return phonemes

# Example:
# text = "[Misaki](/misˈɑki/) is a G2P engine designed for [Kokoro](/kˈOkəɹO/) models."
# print(convert_text_to_phonemes(text))


def load_phoneme_mapping(config_path: str) -> dict:
    """
    Load the phoneme-to-token mapping from the Kokoro-82M config JSON.
    The mapping is assumed to be under the key "vocab".
    """
    with open(config_path, "r") as f:
        config = json.load(f)
    mapping = config.get("vocab", {})
    return mapping

def phonemes_to_token_ids(phoneme_str: str, mapping: dict) -> list:
    """
    Map each character in the phoneme string to its token ID using the mapping.
    If a character is not found in the mapping, it defaults to 0.
    """
    token_ids = [mapping.get(ch, 0) for ch in phoneme_str]
    return token_ids

def text_to_token_ids(text: str, mapping: dict) -> (list, str):
    """
    Convert input text to a phoneme string and then map it to token IDs.
    
    Returns a tuple of (token_ids, phoneme_str).
    """
    phoneme_str = convert_text_to_phonemes(text)
    token_ids = phonemes_to_token_ids(phoneme_str, mapping)
    return token_ids, phoneme_str

# Example usage:
if __name__ == "__main__":
    sample_text = "[Misaki](/misˈɑki/) is a G2P engine designed for [Kokoro](/kˈOkəɹO/) models."
    mapping = load_phoneme_mapping("./config.json")
    tokens, phonemes = text_to_token_ids(sample_text, mapping)
    print("Phonemes:", phonemes)
    print("Token IDs:", tokens)
