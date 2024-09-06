FROM python:3.8-slim

WORKDIR /app
# Install Dagster and other dependencies
RUN pip install dagster dagster-k8s && pip install python-dotenv

# Copy your Dagster code
COPY . .

# Set the entrypoint
ENTRYPOINT ["dagster", "api", "grpc"]
