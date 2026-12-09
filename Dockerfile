FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /resb .

# Debian's chromium is built for amd64 and arm64, unlike Google's .deb.
FROM debian:trixie-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends chromium fonts-liberation fonts-noto-color-emoji ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /resb /usr/local/bin/resb
EXPOSE 9000
CMD ["resb", "server"]
