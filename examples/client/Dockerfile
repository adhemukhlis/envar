# ==============================================================================
# Dockerfile for Envar Client Example (Node Runtime)
# ==============================================================================

# Use node alpine image for the Node.js runtime
FROM node:24.11.0-alpine

# Install curl, ca-certificates, and libc compatibility libraries for the Go binary
RUN apk add --no-cache curl ca-certificates gcompat libc6-compat

WORKDIR /app

# Download the pre-compiled client binary directly from GitHub releases
RUN mkdir -p bin && \
    curl -sSfL -o bin/client "https://github.com/adhemukhlis/envar/releases/download/v0.1.0/envar-client-linux-amd64" && \
    chmod +x bin/client

# Copy the client mapping configuration file (required by the client)
COPY .envar ./

# Set default environment variables
# ENVAR_ADDR is the address of the envar server
ENV ENVAR_ADDR="envar-server:9000"
ENV PORT=3000

# Expose default application port
EXPOSE 3000

# Run the client binary wrapping the Node.js application startup command.
# Note: For this to work, package.json and your source code must be copied/mounted.
# If you just want to test/print variables, you can use: CMD ["./bin/client"]
CMD ["./bin/client", "node", "dist/main.js"]
