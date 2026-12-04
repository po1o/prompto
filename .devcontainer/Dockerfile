# See here for image contents: https://github.com/devcontainers/images/blob/main/src/go/.devcontainer/Dockerfile

# [Choice] Go version: 1, 1.26, 1.25, 1-trixie, 1.26-trixie, 1.25-trixie, 1-bookworm, 1.26-bookworm, 1.25-bookworm
ARG VARIANT=2-1.26-trixie
FROM mcr.microsoft.com/vscode/devcontainers/go:${VARIANT}

ARG PROTOC_VERSION="33.4"

RUN echo 'deb http://download.opensuse.org/repositories/shells:/fish:/release:/4/Debian_13/ /' | tee /etc/apt/sources.list.d/shells:fish:release:4.list; \
    curl -fsSL https://download.opensuse.org/repositories/shells:fish:release:4/Debian_13/Release.key | gpg --dearmor | tee /etc/apt/trusted.gpg.d/shells_fish_release_4.gpg > /dev/null; \
    apt-get update && export DEBIAN_FRONTEND=noninteractive \
    && apt-get install -y --no-install-recommends \
    fish \
    tmux \
    fzf \
    unzip \
    && apt-get clean

ARG USERNAME=vscode

# protoc is verified against the SHA-256 digests GitHub publishes for the release
# assets. Update the digests together with PROTOC_VERSION:
#   gh api repos/protocolbuffers/protobuf/releases/tags/v<ver> -q '.assets[] | "\(.name) \(.digest)"'
RUN set -eu; \
    ARCH="$(dpkg --print-architecture)"; \
    case "${ARCH}" in \
      amd64) PROTOC_ARCHIVE="protoc-${PROTOC_VERSION}-linux-x86_64.zip"; \
             PROTOC_SHA256="c0040ea9aef08fdeb2c74ca609b18d5fdbfc44ea0042fcfbfb38860d35f7dd66" ;; \
      arm64) PROTOC_ARCHIVE="protoc-${PROTOC_VERSION}-linux-aarch_64.zip"; \
             PROTOC_SHA256="15aa988f4a6090636525ec236a8e4b3aab41eef402751bd5bb2df6afd9b7b5a5" ;; \
      *) echo "unsupported architecture: ${ARCH}" && exit 1 ;; \
    esac; \
    mkdir -p /usr/local/protoc; \
    wget -q "https://github.com/protocolbuffers/protobuf/releases/download/v${PROTOC_VERSION}/${PROTOC_ARCHIVE}" -O /tmp/protoc.zip; \
    echo "${PROTOC_SHA256}  /tmp/protoc.zip" | sha256sum -c -; \
    unzip -q /tmp/protoc.zip -d /usr/local/protoc; \
    rm /tmp/protoc.zip

ENV PATH=$PATH:/usr/local/protoc/bin:/home/${USERNAME}/bin

# Lint tools (golangci-lint, modernize, fieldalignment, task) are pinned in
# src/go.mod and run through `go tool`, so nothing else is installed here.
RUN GOBIN=/usr/local/protoc/bin go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11; \
    GOBIN=/usr/local/protoc/bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.1; \
    protoc --version; \
    protoc-gen-go --version; \
    protoc-gen-go-grpc --version

# Deploy prompto prompt to Fish:
COPY config.fish /home/${USERNAME}/.config/fish/config.fish

# Everything runs as root during build time, so we want
# to make sure the vscode user can edit these paths too:
RUN chmod 777 -R /home/${USERNAME}/.config

# Override vscode's own Bash prompt with prompto:
RUN sed -i 's/^__bash_prompt$/#&/' /home/${USERNAME}/.bashrc && \
    echo "eval \"\$(prompto init bash)\"" >> /home/${USERNAME}/.bashrc

# Override vscode's own ZSH prompt with prompto:
RUN echo "eval \"\$(prompto init zsh)\"" >> /home/${USERNAME}/.zshrc

# Set container timezone:
ARG TZ="UTC"
RUN ln -sf /usr/share/zoneinfo/${TZ} /etc/localtime

# [Optional] Uncomment the next line to use go get to install anything else you need
# RUN go get -x github.com/JanDeDobbeleer/battery
