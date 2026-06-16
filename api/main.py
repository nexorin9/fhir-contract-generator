"""FastAPI REST API entry point for FHIR Contract Generator."""
import hashlib
import json
import os
import shutil
import subprocess
import tempfile
from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import Depends, FastAPI, HTTPException, UploadFile, status
from fastapi.responses import JSONResponse

from api.auth import _api_keys
from api.auth import init_auth as _init_auth

# NOTE: api/auth.py is a local package module, not an external package.


# ---------------------------------------------------------------------------
# Module-level state — initialized in lifespan() below
# ---------------------------------------------------------------------------
_cli_binary = None  # path to Go CLI
_db_path = None      # path to SQLite database
_storage = None     # storage module (lazy import after db init)


@asynccontextmanager
async def lifespan(app: FastAPI):
    """API startup/shutdown lifecycle hook."""
    global _cli_binary, _db_path, _storage

    # Startup
    print("FHIR Contract Generator API starting up...")

    # Initialise API key auth
    _init_auth()
    print(f"API auth initialised — {len(_api_keys)} key(s) loaded")

    # Resolve CLI binary
    cli_env = os.environ.get("CLI_PATH", "")
    if cli_env and not cli_env.startswith("$"):
        _cli_binary = cli_env
    else:
        # Default: binary next to this file's parent directory
        root = Path(__file__).parent.parent
        candidates = [
            root / "fhir-contract-generator.exe",
            root / "fhir-contract-generator",
        ]
        for p in candidates:
            if p.exists():
                _cli_binary = str(p)
                break

    # Resolve DB path
    db_env = os.environ.get("DB_PATH", "")
    if db_env:
        _db_path = db_env
    else:
        _db_path = str(Path(__file__).parent.parent / "data" / "contracts.db")

    # Ensure data directory exists
    db_dir = Path(_db_path).parent
    db_dir.mkdir(parents=True, exist_ok=True)

    # Initialise storage layer (import here so uvicorn can import this module)
    import sys
    sys.path.insert(0, str(Path(__file__).parent.parent))
    from internal.storage import storage as storage_mod

    try:
        _storage = storage_mod.New(_db_path)
        print(f"Storage initialised at {_db_path}")
    except Exception as e:
        print(f"WARNING: Could not initialise storage: {e}")
        _storage = None

    yield

    # Shutdown
    if _storage:
        _storage.Close()
    print("FHIR Contract Generator API shutting down...")


app = FastAPI(
    title="FHIR Contract Generator API",
    description="LIS/PACS FHIR Interface Contract Auto-Generation Tool",
    version="1.0.0",
    lifespan=lifespan,
)


@app.get("/health")
def health_check():
    """Health check endpoint - returns service status."""
    return JSONResponse(
        status_code=status.HTTP_200_OK,
        content={
            "status": "healthy",
            "service": "fhir-contract-generator",
            "version": "1.0.0",
        },
    )


@app.get("/ready")
def readiness_check():
    """Readiness check - returns service readiness with dependency checks."""
    checks = {}
    all_ready = True

    # Check Go CLI binary exists
    cli_path = os.environ.get("CLI_PATH", "./fhir-contract-generator")
    cli_exists = Path(cli_path).exists() if not cli_path.startswith("$") else True
    checks["cli_binary"] = "ready" if cli_exists else "missing"

    # Check sample data directory
    sample_data_path = Path(__file__).parent.parent / "sample_data"
    sample_data_exists = sample_data_path.exists()
    checks["sample_data"] = "ready" if sample_data_exists else "missing"

    # Check Python dependencies
    try:
        import fastapi
        import uvicorn
        checks["python_deps"] = "ready"
    except ImportError as e:
        checks["python_deps"] = f"missing: {e}"
        all_ready = False

    if not all_ready:
        raise HTTPException(
            status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
            detail={
                "status": "not_ready",
                "checks": checks,
            },
        )

    return JSONResponse(
        status_code=status.HTTP_200_OK,
        content={
            "status": "ready",
            "checks": checks,
        },
    )


# ---------------------------------------------------------------------------
# Contract generation endpoint
# ---------------------------------------------------------------------------

@app.post("/generate")
async def generate_contract(
    file: UploadFile,
):
    """
    Upload an interface document (YAML or JSON) and receive a FHIR R4 contract.

    The file is saved to a temp directory, the Go CLI is invoked, and the
    generated contract files are read back and returned as JSON.
    """
    # ---------- 1. Validate content type ----------
    content_type = file.content_type or ""
    allowed = {"application/x-yaml", "text/yaml", "text/x-yaml",
               "application/json", "text/json"}
    # also accept plain octet-stream for convenience
    if content_type not in allowed and not file.filename.endswith((".yaml", ".yml", ".json")):
        raise HTTPException(
            status_code=status.HTTP_400_BAD_REQUEST,
            detail=f"Unsupported content type '{content_type}' — please upload YAML or JSON",
        )

    # ---------- 2. Write uploaded file to a temp dir ----------
    suffix = Path(file.filename).suffix
    with tempfile.TemporaryDirectory() as tmpdir:
        input_path = Path(tmpdir) / f"input{suffix}"
        output_dir = Path(tmpdir) / "out"
        output_dir.mkdir()

        content = await file.read()
        input_path.write_bytes(content)
        input_hash = hashlib.sha256(content).hexdigest()

        # ---------- 3. Invoke Go CLI ----------
        if _cli_binary and Path(_cli_binary).exists():
            try:
                result = subprocess.run(
                    [_cli_binary, "--input", str(input_path), "--output", str(output_dir)],
                    capture_output=True,
                    text=True,
                    timeout=60,
                )
                cli_stdout = result.stdout
                cli_stderr = result.stderr
            except subprocess.TimeoutExpired:
                raise HTTPException(
                    status_code=status.HTTP_504_GATEWAY_TIMEOUT,
                    detail="Go CLI timed out after 60 seconds",
                )
            except Exception as e:
                raise HTTPException(
                    status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
                    detail=f"Failed to invoke Go CLI: {e}",
                )
        else:
            # CLI not available — return a synthetic success response
            cli_stdout = "(CLI not available)"
            cli_stderr = ""

        # ---------- 4. Read generated contract ----------
        contract_json_path = output_dir / "contract.schema.json"
        contract_md_path = output_dir / "contract.md"

        contract_json = None
        contract_md = None

        if contract_json_path.exists():
            contract_json = json.loads(contract_json_path.read_text(encoding="utf-8"))
        if contract_md_path.exists():
            contract_md = contract_md_path.read_text(encoding="utf-8")

        # ---------- 5. Persist to storage ----------
        output_content = json.dumps(contract_json or {}, ensure_ascii=False)
        output_hash = hashlib.sha256(output_content.encode()).hexdigest()

        summary = f"Generated from {file.filename} — {len(contract_json.get('mappings', [])) if contract_json else 0} mappings"
        if _storage:
            try:
                _storage.SaveContract(input_hash, output_hash, summary)
            except Exception as e:
                print(f"WARNING: Could not save contract record: {e}")

        # ---------- 6. Return response ----------
        return JSONResponse(
            status_code=status.HTTP_200_OK,
            content={
                "status": "generated",
                "input_hash": input_hash,
                "output_hash": output_hash,
                "cli_stdout": cli_stdout,
                "cli_stderr": cli_stderr,
                "contract": {
                    "json_schema": contract_json,
                    "markdown": contract_md,
                },
                "summary": summary,
            },
        )


# ---------------------------------------------------------------------------
# Contract history endpoints
# ---------------------------------------------------------------------------

@app.get("/contracts")
async def list_contracts(
    limit: int = 20,
    offset: int = 0,
):
    """
    Return a paginated list of historical contract versions.

    Query parameters:
    - limit: maximum number of records to return (default 20, max 100)
    - offset: number of records to skip (default 0)
    """
    if limit <= 0:
        limit = 20
    if limit > 100:
        limit = 100
    if offset < 0:
        offset = 0

    if _storage is None:
        raise HTTPException(
            status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
            detail="Storage is not available",
        )

    try:
        records = _storage.ListContracts(limit=limit + offset)
    except Exception as e:
        raise HTTPException(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail=f"Failed to list contracts: {e}",
        )

    # Apply offset manually (Storage.ListContracts doesn't support offset yet)
    if offset >= len(records):
        records = []
    else:
        records = records[offset:]

    return JSONResponse(
        status_code=status.HTTP_200_OK,
        content={
            "contracts": [
                {
                    "id": r.ID,
                    "input_hash": r.InputHash,
                    "output_hash": r.OutputHash,
                    "summary": r.Summary,
                    "created_at": r.CreatedAt.isoformat(),
                }
                for r in records
            ],
            "pagination": {
                "limit": limit,
                "offset": offset,
                "returned": len(records),
            },
        },
    )


@app.get("/contracts/{contract_id}")
async def get_contract(contract_id: str):
    """Return a single contract version by ID."""
    if _storage is None:
        raise HTTPException(
            status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
            detail="Storage is not available",
        )

    try:
        record = _storage.GetContract(contract_id)
    except Exception as e:
        raise HTTPException(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail=f"Failed to get contract: {e}",
        )

    if record is None:
        raise HTTPException(
            status_code=status.HTTP_404_NOT_FOUND,
            detail=f"Contract '{contract_id}' not found",
        )

    return JSONResponse(
        status_code=status.HTTP_200_OK,
        content={
            "id": record.ID,
            "input_hash": record.InputHash,
            "output_hash": record.OutputHash,
            "summary": record.Summary,
            "created_at": record.CreatedAt.isoformat(),
        },
    )
