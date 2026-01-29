# gomarket

A production-grade Go Shopping App backend.

## Architecture

- **Go 1.22+**: Using the enhanced `http.ServeMux`.
- **PostgreSQL**: Robust persistence with transactions.
- **JWT Auth**: Stateless authentication.
- **Modular Layout**: Clear boundaries between `catalog`, `auth`, and `order`.
- **Production Ready**: Graceful shutdown, structured logging, and env-based config.

## How to Run

### 1. Requirements
- Go 1.22+
- PostgreSQL

### 2. Setup Database
Run the `schema.sql` against your Postgres database:
```bash
psql -U your_user -d your_db -f schema.sql
```

### 3. Set Environment Variables
```bash
export PORT=8080
export DATABASE_URL="postgres://user:password@localhost:5432/gomarket?sslmode=disable"
```

### 4. Build and Run
```bash
go build -o server ./cmd/server
./server
```

## Testing
Run unit tests:
```bash
go test ./internal/...
```

## API Endpoints

- `GET /health`: Health check.
- `GET /products`: List products.
- `POST /products`: Create product (Requires `admin` role JWT).
- `GET /products/{id}`: Get product details.
