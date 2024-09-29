# Stage 1: Builder Stage
FROM python:alpine3.20 
 
WORKDIR /app
COPY . .
RUN pip install  -r requirements.txt --no-compile --no-cache-dir

EXPOSE 4000

# CMD allows this to be overridden from run launchers or executors that want
# to run other commands against your repository
CMD ["dagster", "api", "grpc", "-h", "0.0.0.0", "-p", "4000", "-f", "main.py"]
# ENTRYPOINT ["dagster", "api", "grpc"]
