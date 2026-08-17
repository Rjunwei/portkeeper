# PortKeeper release builder: Ubuntu 24.04 (webkit2gtk 4.1) + MinGW for Windows.
FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    GOTOOLCHAIN=local \
    GOPATH=/go \
    GOMODCACHE=/go/pkg/mod \
    GOCACHE=/go/cache \
    PATH=/usr/local/go/bin:/go/bin:/usr/local/bin:$PATH

RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates curl xz-utils git \
        build-essential pkg-config \
        libgtk-3-dev libwebkit2gtk-4.1-dev \
        gcc-mingw-w64-x86-64 nsis \
        dpkg-dev fakeroot file \
    && rm -rf /var/lib/apt/lists/*

RUN apt-get update && apt-get install -y --no-install-recommends \
        libayatana-appindicator3-dev \
    && rm -rf /var/lib/apt/lists/*

ARG GO_VERSION=1.25.12
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -C /usr/local -xz

ARG NODE_VERSION=22.18.0
RUN curl -fsSL "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-x64.tar.xz" \
    | tar -xJ -C /usr/local --strip-components=1 \
    && npm --version && node --version

RUN go install github.com/wailsapp/wails/v2/cmd/wails@v2.14.0 \
    && wails version

WORKDIR /src
