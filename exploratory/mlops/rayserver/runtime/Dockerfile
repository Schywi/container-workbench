FROM python:3.9-slim

WORKDIR /code

# Copy requirements.txt and install dependencies (caching will work better this way)
COPY ./core/requirements.txt /code/requirements.txt
RUN pip install --upgrade pip
RUN pip install --no-cache-dir --upgrade -r /code/requirements.txt

# Copy your application code AFTER installing requirements
COPY ./core /code/
COPY ./config /code/config
COPY ./runtime/entrypoint.sh /code/entrypoint.sh

# Set the entrypoint script
ENTRYPOINT ["bash", "/code/entrypoint.sh"]
# ENTRYPOINT [ "ray", "start", "--head", "--port=6379", "--redis-shard-ports=6380,6381", "--object-manager-port=22345","--node-manager-port=22346","--dashboard-host=0.0.0.0","--block"]
