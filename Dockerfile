# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install Go dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the Go CLI binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o fhir-contract-generator ./cmd/generator

# Python runtime for LLM assist
FROM python:3.11-slim

WORKDIR /app

# Install Python dependencies
COPY scripts/requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

# Copy Go binary
COPY --from=builder /app/fhir-contract-generator /app/fhir-contract-generator

# Copy scripts
COPY scripts/ /app/scripts/

# Copy sample data
COPY sample_data/ /app/sample_data/

# Copy config
COPY config.yaml /app/config.yaml
COPY .env.example /app/.env.example

# Create data directory for SQLite
RUN mkdir -p /app/data

ENV PATH="/app:${PATH}"
ENV PYTHONUNBUFFERED=1

# Default: run CLI
ENTRYPOINT ["/app/fhir-contract-generator"]
CMD ["--help"]