FROM python:3.9-slim-buster

WORKDIR /app

COPY core/requirements.txt ./requirements.txt

# Install build dependencies required for some Python packages (like blis)
# build-essential includes gcc, g++, make, etc.
# libblas-dev and liblapack-dev are often needed for numerical libraries
RUN apt-get update && \
    apt-get install -y --no-install-recommends build-essential  libblas-dev liblapack-dev && \
    rm -rf /var/lib/apt/lists/*

# Upgrade pip
ENV BLIS_ARCH="generic"
RUN pip install --upgrade pip
RUN  pip install spacy --no-binary blis
# Install Python dependencies
RUN pip install setuptools wheel blis -r requirements.txt  --no-cache-dir
# Fixed typo RUn -> RUN and added --no-cache-dir for consistency and smaller image
RUN pip install -q kokoro soundfile --no-cache-dir
# Fixed typo RUn -> RUN and added --no-cache-dir
RUN pip install -U diffusers minio --no-cache-dir

# Install espeak-ng (needed for the original command)
RUN apt-get update && \
    apt-get -qq -y install espeak-ng && \
    rm -rf /var/lib/apt/lists/*

COPY core/example.py ./example.py

# CMD ["uvicorn", "server_kserve:app", "--host", "0.0.0.0", "--port", "8081"]

# Expose the port that KServe will listen on
ENV PORT=8081
EXPOSE 8081

# Set the entrypoint to run the KServe model server
CMD ["python", "example.py"]
