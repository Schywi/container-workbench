# Stage 1: Builder Stage
FROM python:alpine3.20 
 
WORKDIR /app
COPY . .
RUN pip install  -r requirements.txt --no-compile --no-cache-dir
ENTRYPOINT ["dagster", "api", "grpc"]
