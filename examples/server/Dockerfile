# ==============================================================================
# Dockerfile for Envar Server Example
# ==============================================================================

FROM alpine:latest

# Install dependencies and compatibility libraries for the Go binary
RUN apk add --no-cache curl ca-certificates gcompat libc6-compat

WORKDIR /app

# Download the pre-compiled server binary directly from GitHub releases
RUN mkdir -p bin && \
    curl -sSfL -o bin/server "https://github.com/adhemukhlis/envar/releases/download/v0.1.0/envar-server-linux-amd64" && \
    chmod +x bin/server

# Copy the encrypted variables file (required by the server)
COPY .envar.encrypted ./

# Expose default port
EXPOSE 9000

# Set default environment variables
ENV PORT=9000

# Run the server binary. Expects .envar.encrypted to be mounted or present.
ENTRYPOINT ["./bin/server"]


