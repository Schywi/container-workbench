# Stage 1: Modules caching
FROM golang:1.23 as modules
COPY go.mod go.sum /modules/
WORKDIR /modules
RUN go mod download

# Stage 2: Build
FROM golang:1.23 as builder
COPY --from=modules /go/pkg /go/pkg
COPY . /workdir
WORKDIR /workdir
# Install playwright cli with right version for later use
RUN PWGO_VER=$(grep -oE "playwright-go v\S+" /workdir/go.mod | sed 's/playwright-go //g') \
    && go install github.com/playwright-community/playwright-go/cmd/playwright@${PWGO_VER}
# Build your app
# RUN GOOS=linux GOARCH=amd64 go build -o /bin/myapp

RUN mkdir /bin/myapp/ && cp -r /workdir/* /bin/myapp/


# Stage 3: Final
FROM ubuntu:jammy
WORKDIR app
ENV TZ=America/Brazil \
    DEBIAN_FRONTEND=noninteractive
COPY --from=builder /go/bin/playwright /bin/myapp /app/
RUN apt-get update && apt-get install -y ca-certificates tzdata curl vim 
## RUN apt-get install -y  golang-go 
RUN /app/playwright install chromium --with-deps && rm -rf /var/lib/apt/lists/*

# Install Golang
RUN curl -LO https://golang.org/dl/go1.23.1.linux-amd64.tar.gz && \
     rm -rf /usr/local/go && \
    tar -C /usr/local -xzf go1.23.1.linux-amd64.tar.gz 
     # export PATH=$PATH:/usr/local/go/bin && \
   #  go version

ENV PATH="${PATH}:/usr/local/go/bin"

##  --with-deps nodejs
## CMD ["sleep" , "4800"] 
# "-timeout", "120s"
CMD ["go", "test --timeout 120s -v"] 