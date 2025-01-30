# Stage 1: Builder Stage
FROM python:alpine3.18
## FROM python:3.12-bookworm 
WORKDIR /app
COPY . .
#RUN apk add curl && curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
RUN pip install -U pip && pip install  -r requirements.txt --no-compile --no-cache-dir

EXPOSE 3030

# CMD allows this to be overridden from run launchers or executors that want
# to run other commands against your repository
CMD ["dagster", "api", "grpc", "-h", "0.0.0.0", "-p", "3030", "-f", "main.py"]
# ENTRYPOINT ["dagster", "api", "grpc"]
