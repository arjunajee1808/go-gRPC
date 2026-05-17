# go-grpc-gateway

A production-ready Go service with:
- **gRPC** server (`UserService`)
- **Echo** REST gateway (HTTP → gRPC)
- **JWT** auth middleware (HS256, role-based)
- **zerolog** structured logging

---

## Project structure

```
.
├── cmd/server/main.go          # Entrypoint — wires everything together
├── internal/
│   ├── auth/jwt.go             # JWT config, GenerateToken, Middleware, RequireRole
│   ├── handler/
│   │   ├── grpc_user.go        # gRPC server implementation
│   │   ├── http_auth.go        # POST /api/v1/auth/login
│   │   └── http_user.go        # GET/POST /api/v1/users  (REST → gRPC bridge)
│   └── logger/logger.go        # zerolog init & accessor
├── pb/user.pb.go               # gRPC stubs (regenerate with `make proto`)
├── proto/user/user.proto       # Protobuf schema
├── Makefile
└── .env.example
```

---

## Quickstart

```bash
# 1. Clone & install deps
git clone https://github.com/arjun/go-gRPC
cd go-grpc-gateway
go mod tidy

# 2. Configure env
cp .env.example .env
# edit .env and set JWT_SECRET

# 3. Run
make run
```

Server listens on `:8080` (HTTP) and `:50051` (gRPC).

---

## API reference

### Health
```
GET /health
→ {"status":"ok"}
```

### Auth
```bash
# Login → get token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"arjun@example.com","password":"secret"}'

# Response
{"token":"eyJ..."}
```

### Users (JWT required)

```bash
TOKEN="eyJ..."

# List users
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN"

# Get user by ID
curl http://localhost:8080/api/v1/users/usr_1 \
  -H "Authorization: Bearer $TOKEN"

# Create user (admin role required)
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane","email":"jane@example.com","role":"editor"}'
```

---

## Regenerate protobuf stubs

```bash
# Install tools (once)
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

make proto
```

---

## Environment variables

| Variable     | Default          | Description                    |
|-------------|-----------------|-------------------------------|
| `GRPC_ADDR` | `:50051`        | gRPC listen address           |
| `HTTP_ADDR` | `:8080`         | HTTP gateway listen address   |
| `JWT_SECRET`| `change-me...`  | HS256 signing secret          |
| `LOG_PRETTY`| `true`          | Pretty console logs (dev)     |
