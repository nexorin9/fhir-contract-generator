# FHIR Contract Generator

Automated LIS/PACS FHIR interface contract generation tool.

## Target Users

- Information Center (Interface Documentation Administrator)
- Medical Insurance Office (Reconciliation Reference)
- Health Commission Evaluation Liaison

## Trigger Scenarios

- New LIS/PACS subsystem integration
- Before Health Commission interoperability evaluation
- During vendor handover

## Product Overview

Input: Desensitized YAML/JSON interface documentation (containing 20 LIS fields + 10 PACS fields)

Output: FHIR R4 mapping draft (Markdown + JSON Schema) → Manual review → Submit for evaluation

## Tech Stack

- **Go CLI** (Core mapping engine)
- **Python OpenAI SDK** (LLM assistance, non-core decision chain)
- **React SPA** (Frontend interface)
- **FastAPI** (REST API layer)
- **SQLite** (Contract version history)
- **config.yaml** (Configuration file)

## Core Module Directory Structure

```
fhir-contract-generator/
├── cmd/generator/          # Go CLI entry point
├── internal/
│   ├── config/             # Configuration loading
│   ├── parser/             # YAML/JSON parser
│   ├── mapper/            # FHIR R4 mapping engine (core differentiator)
│   ├── llm/               # LLM assistance module (Python binding)
│   ├── contract/          # Contract document generator
│   └── storage/           # SQLite version history
├── api/                    # FastAPI REST API
├── web/                    # React SPA frontend
├── scripts/                # Python helper scripts
├── sample_data/            # Sample data
└── Dockerfile / docker-compose.yml
```

## Deployment

### Local Build

```bash
# Go CLI
go build -o fhir-contract-generator ./cmd/generator

# Python dependencies
pip install -r scripts/requirements.txt

# Frontend
cd web && npm install && npm run build
```

### Docker Deployment

```bash
docker-compose up --build
```

### Configuration

1. Copy `.env.example` to `.env`, fill in `OPENAI_API_KEY`
2. Modify thresholds, paths, and FHIR version in `config.yaml`

## Usage

### CLI

```bash
./fhir-contract-generator --input sample_data/lis_fields.yaml --output ./output
```

### REST API

```bash
curl -X POST http://127.0.0.1:8080/generate -F "file=@sample_data/lis_fields.yaml"
```

### API Authentication

Current API Key authentication is a **stub implementation**, suitable for quick integration and internal testing.

#### Current Behavior
- Enable by setting environment variable `API_KEYS=key1,key2,...`
- Authentication Header: `X-API-Key`
- Returns `401 Missing API Key` when no key is provided
- Returns `401 Invalid API Key` when key is invalid

#### Production Environment Extension Suggestions
1. **JWT Authentication**: Replace `verify_api_key` with JWT decode, verify signature and expiry
2. **OAuth 2.0 / OIDC**: Integrate identity provider (Keycloak, Auth0, etc.), use Bearer Token
3. **IP Whitelist**: Add source IP validation in middleware layer
4. **Key Rotation**: Replace `API_KEYS` with dynamic key table in Redis/RDBMS, support active revocation

#### Code Extension Points
- `api/auth.py` — Replace `verify_api_key` implementation to upgrade to JWT
- `api/main.py` — Add `Depends(verify_api_key)` to endpoints requiring authentication to protect them

### Web UI

Visit `http://127.0.0.1:3000` to use the frontend interface for uploading interface documentation.

## Installation

### Go CLI Local Build

```bash
git clone <repository>
cd fhir-contract-generator
go build -o fhir-contract-generator ./cmd/generator
```

### Python Dependencies

```bash
pip install -r scripts/requirements.txt
```

### Frontend

```bash
cd web && npm install && npm run build
```

### Docker

```bash
docker build -t fhir-contract-generator .
docker-compose up --build
```

## Configuration

### .env.example

```bash
cp .env.example .env
# Edit .env, fill in OPENAI_API_KEY (optional, LLM assistance degrades to pure rule engine if not set)
```

### config.yaml

```yaml
fhir_version: R4
mapper:
  confidence_thresholds:
    high: 0.9
    medium: 0.6
    low: 0.3
  chain_depth: 3
  timeout: 30
output:
  markdown: true
  json_schema: true
  html: true
```

## Core Differentiator

FHIR R4 mapping engine (rule engine driven):

- Covers field mapping rules for all FHIR R4 resource types, including edge case exceptions
- Synthesizes 30 benchmark comparisons between LLM-assisted vs. pure rule engine
- Full 100-field mapping within 3 seconds

## FAQ

**Q: Is the LLM assistance module required?**  
A: No. When `OPENAI_API_KEY` is not configured, the system automatically degrades to a pure rule engine; functionality is unaffected.

**Q: Which FHIR versions are supported?**  
A: Currently defaults to FHIR R4; can be configured via `fhir_version` in config.yaml.

**Q: How to manually review mapping results?**  
A: In CLI mode, use `--review` to enter interactive review, confirming or modifying each field. In API/Web mode, view confidence labels (high/medium/low) and prioritize low-confidence mappings.

**Q: What file formats are supported for batch processing?**  
A: Supports `.yaml` and `.json`; use `--batch <directory>` for bulk import, results packaged as ZIP.

**Q: How is data persisted after Docker deployment?**  
A: `docker-compose.yml` configures a `data/` volume; SQLite database and sample data are persisted to the host machine.

**Q: What observability metrics does the mapping engine provide?**  
A: Structured logging (logrus) and Prometheus metrics (`mapper_mapping_total`, `mapper_mapping_success`, `mapper_mapping_duration_seconds`), accessible via the `GET /metrics` endpoint.

**Q: How to extend API authentication for production environments?**  
A: Currently a stub API Key implementation; extension suggestions are detailed in the "API Authentication" section above. Recommend replacing with JWT or OAuth 2.0.

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
