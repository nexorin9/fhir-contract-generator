"""Tests for API Key authentication middleware."""
import os
import sys
from pathlib import Path
from unittest.mock import patch

import pytest

PROJECT_ROOT = Path(__file__).parent.parent
sys.path.insert(0, str(PROJECT_ROOT))

import importlib.util

api_main_path = Path(__file__).parent / "main.py"
spec = importlib.util.spec_from_file_location("api_main_module", api_main_path)
api_main_module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(api_main_module)

app = api_main_module.app

from fastapi.testclient import TestClient
from fastapi import HTTPException

import api.auth as auth_mod


# ---------------------------------------------------------------------------
# Helper: reset module-level state between tests
# ---------------------------------------------------------------------------

def _reset_auth():
    auth_mod._api_keys = set()


# ---------------------------------------------------------------------------
# Test client (recreated after each env change)
# ---------------------------------------------------------------------------

def _client():
    # Reload main to pick up new auth state
    import importlib
    import api.main as main_mod
    importlib.reload(main_mod)
    return TestClient(main_mod.app)


# ---------------------------------------------------------------------------
# init_auth tests
# ---------------------------------------------------------------------------

def test_init_auth_loads_single_key():
    """A single API key is loaded from API_KEYS env var."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": "secret-key-1"}):
        auth_mod.init_auth()
        assert "secret-key-1" in auth_mod._api_keys


def test_init_auth_loads_multiple_keys():
    """Multiple comma-separated keys are all loaded."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": "key1,key2,key3"}):
        auth_mod.init_auth()
        assert auth_mod._api_keys == {"key1", "key2", "key3"}


def test_init_auth_strips_whitespace():
    """Keys with surrounding whitespace are trimmed."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": " key1 , key2 "}):
        auth_mod.init_auth()
        assert auth_mod._api_keys == {"key1", "key2"}


def test_init_auth_empty_env_var():
    """When API_KEYS is empty, no keys are loaded (no error)."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": ""}):
        auth_mod.init_auth()
        assert len(auth_mod._api_keys) == 0


# ---------------------------------------------------------------------------
# verify_api_key tests
# ---------------------------------------------------------------------------

def test_verify_api_key_missing_raises_401():
    """Missing API key raises HTTPException 401 with correct detail."""
    _reset_auth()
    auth_mod.init_auth()
    with pytest.raises(HTTPException) as exc_info:
        import asyncio
        asyncio.run(auth_mod.verify_api_key(None))
    assert exc_info.value.status_code == 401
    assert "missing_api_key" in exc_info.value.detail["error"]


def test_verify_api_key_invalid_raises_401():
    """Invalid API key raises HTTPException 401 with correct detail."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": "valid-key"}):
        auth_mod.init_auth()
    with pytest.raises(HTTPException) as exc_info:
        import asyncio
        asyncio.run(auth_mod.verify_api_key("invalid-key"))
    assert exc_info.value.status_code == 401
    assert "invalid_api_key" in exc_info.value.detail["error"]


def test_verify_api_key_valid_returns_key():
    """A valid API key is returned without error."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": "my-secret-key"}):
        auth_mod.init_auth()
    import asyncio
    result = asyncio.run(auth_mod.verify_api_key("my-secret-key"))
    assert result == "my-secret-key"


# ---------------------------------------------------------------------------
# optional_api_key tests
# ---------------------------------------------------------------------------

def test_optional_api_key_absent_returns_none():
    """When no API key header is present, None is returned (no error)."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": ""}):
        auth_mod.init_auth()

    class FakeRequest:
        @property
        def headers(self):
            class Headers:
                def get(self, key, default=None):
                    return default
            return Headers()

    import asyncio
    result = asyncio.run(auth_mod.optional_api_key(FakeRequest()))
    assert result is None


def test_optional_api_key_invalid_raises_403():
    """Present but invalid API key raises HTTPException 403."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": "valid-key"}):
        auth_mod.init_auth()

    class FakeRequest:
        @property
        def headers(self):
            class Headers:
                def get(self, key, default=None):
                    if key == "X-API-Key":
                        return "bad-key"
                    return default
            return Headers()

    with pytest.raises(HTTPException) as exc_info:
        import asyncio
        asyncio.run(auth_mod.optional_api_key(FakeRequest()))
    assert exc_info.value.status_code == 403
    assert "invalid_api_key" in exc_info.value.detail["error"]


def test_optional_api_key_valid_returns_key():
    """A valid optional API key is returned."""
    _reset_auth()
    with patch.dict(os.environ, {"API_KEYS": "valid-key"}):
        auth_mod.init_auth()

    class FakeRequest:
        @property
        def headers(self):
            class Headers:
                def get(self, key, default=None):
                    if key == "X-API-Key":
                        return "valid-key"
                    return default
            return Headers()

    import asyncio
    result = asyncio.run(auth_mod.optional_api_key(FakeRequest()))
    assert result == "valid-key"


# ---------------------------------------------------------------------------
# OpenAPI /docs availability tests
# ---------------------------------------------------------------------------

def test_openapi_schema_available():
    """GET /openapi.json returns a valid OpenAPI schema."""
    client = _client()
    response = client.get("/openapi.json")
    assert response.status_code == 200
    data = response.json()
    assert "openapi" in data
    assert data["openapi"].startswith("3.")


def test_docs_endpoint_available():
    """GET /docs returns the Swagger UI HTML."""
    client = _client()
    response = client.get("/docs")
    assert response.status_code == 200
    assert "text/html" in response.headers["content-type"]


def test_redoc_endpoint_available():
    """GET /redoc returns the ReDoc HTML."""
    client = _client()
    response = client.get("/redoc")
    assert response.status_code == 200
    assert "text/html" in response.headers["content-type"]


# ---------------------------------------------------------------------------
# Auth extension notes content check
# ---------------------------------------------------------------------------

def test_auth_extension_notes_contains_key_sections():
    """AUTH_EXTENSION_NOTES contains key documentation sections."""
    notes = auth_mod.AUTH_EXTENSION_NOTES
    assert "API Key" in notes
    assert "JWT" in notes
    assert "生产环境扩展" in notes or "production" in notes.lower()
    assert "www_authenticate" in notes or "X-API-Key" in notes