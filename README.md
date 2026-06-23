# envar — Shared Environment Variable Distribution Service

`envar` is a service that distributes shared environment variables cross-service using a TCP socket with a custom binary protocol and secure AES-256-GCM encryption.

---

## How It Works

### 1. Server Encryption Mode (`enc`)

The server reads a raw `.env` file containing secrets. It excludes configuration variables like `PORT` and `SECRET_KEY` from the payload to avoid exposing them to clients. The remaining variables are encrypted using AES-256-GCM with a key derived from the `SECRET_KEY` passphrase and saved to an encrypted file (default: `.envar.encrypted`).

### 2. Server Run Mode (`start`)

The server reads the `SECRET_KEY` from the environment or `.env` file, decrypts the encrypted variables from `.envar.encrypted` into memory, and listens on a TCP port. When a client connects, the server writes the variables over the TCP socket using a custom binary protocol.

### 3. Client Mode (`cli`)

The consumer services run their target command through the CLI client (`envar-cli`).

1. The client loads a local config file (default: `.envar`) defining the environment variable mapping and templates (e.g., `SBE_API_KEY={{envar.API_KEY}}`).
2. The client connects to the `envar` server, fetches the variables, and decodes the custom binary payload.
3. The client parses the mappings and expands the template placeholders with the received values.
4. The client sets the expanded variables in the environment and executes the target service process as a subprocess, or prints them as shell export statements.

---

## Project Structure

- `cmd/server/`: The entry point for the envar server.
- `cmd/cli/`: The entry point for the envar CLI client.
- `examples/server/`: A complete server containerization example.
- `examples/client/`: A Node.js application client containerization example.

---

## Usage Guide & Examples

Below is a step-by-step guide to run and deploy the Envar service using the provided examples.

### 1. Server Setup (`examples/server`)

The server example demonstrates how to configure and run the Envar server.

#### Running Locally
1. Create/Modify your server configuration in [examples/server/.env.example](file:///Users/mukhlisadhe/git/envar/examples/server/.env.example):
   ```ini
   PORT=9000
   SECRET_KEY="encryption-secret-key"
   
   # Shared variables
   DATABASE_URL="postgres://user:password@host:5432/dbname"
   JWT_SECRET="jwt-secret-key"
   ```
2. Build the server binary (if not already built):
   ```bash
   make build
   ```
3. Encrypt the shared environment variables:
   ```bash
   ./bin/server enc -env-file examples/server/.env.example -secret-file examples/server/.envar.encrypted
   ```
4. Start the server:
   ```bash
   ./bin/server start -env-file examples/server/.env.example -secret-file examples/server/.envar.encrypted -port 9000
   ```

#### Running with Docker
A [Dockerfile](file:///Users/mukhlisadhe/git/envar/examples/server/Dockerfile) is provided under `examples/server`.

1. Ensure the encrypted secrets file (`.envar.encrypted`) is generated inside the `examples/server` directory:
   ```bash
   ./bin/server enc -env-file examples/server/.env.example -secret-file examples/server/.envar.encrypted
   ```
2. Build the Docker image:
   ```bash
   docker build -t envar-server ./examples/server
   ```
3. Run the container, passing the `SECRET_KEY` env variable so it can decrypt the secrets at startup:
   ```bash
   docker run -d --name envar-server -p 9000:9000 -e SECRET_KEY="encryption-secret-key" envar-server
   ```

> [!IMPORTANT]
> The `PORT` and `SECRET_KEY` variables are automatically filtered and excluded from the shared environment variable payload. This prevents exposing server-side and infrastructure configurations to client services.

---

### 2. Client Setup (`examples/client`)

The client example shows how a containerized Node.js application uses the `envar-cli` tool (named `client` in the container) to retrieve shared variables from the server and inject them into its process.

#### Configuration Files
- **[.envar](file:///Users/mukhlisadhe/git/envar/examples/client/.envar)**: Defines the mapping configuration.
  ```ini
  DATABASE_URL={{envar.DATABASE_URL}}
  JWT_SECRET={{envar.JWT_SECRET}}
  ```
- **[.env.example](file:///Users/mukhlisadhe/git/envar/examples/client/.env.example)**: Example environment file defining local ports and Envar server address.
  ```ini
  PORT=3000
  ENVAR_ADDR="localhost:9000"
  ```

#### Running Locally
To retrieve the variables and run a command:
```bash
# Display variables fetched from the server
./bin/envar-cli -addr localhost:9000 -config examples/client/.envar

# Run a subprocess with injected variables (e.g. running test.go)
./bin/envar-cli -addr localhost:9000 -config examples/client/.envar go run test.go

# Print variables as shell export statements
./bin/envar-cli -addr localhost:9000 -config examples/client/.envar -export
```

#### Running with Docker
A Node.js alpine [Dockerfile](file:///Users/mukhlisadhe/git/envar/examples/client/Dockerfile) is provided under `examples/client`. It downloads the latest pre-compiled `envar-client` binary from GitHub releases.

1. Build the client Docker image:
   ```bash
   docker build -t envar-client ./examples/client
   ```
2. Run the client container connected to the Envar server network:
   ```bash
   # Using host network for testing
   docker run -d --name envar-client --network=host -e ENVAR_ADDR="localhost:9000" envar-client
   ```

> [!NOTE]
> Make sure your application code is copied or mounted to `/app` when running the Docker container. The default entry point wraps the Node.js application startup command:
> `CMD ["./bin/client", "node", "dist/main.js"]`
