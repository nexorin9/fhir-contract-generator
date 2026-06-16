"""Tests for API endpoints."""
import sys
from pathlib import Path
import os

# Ensure this project's api dir is on path first
PROJECT_ROOT = Path(__file__).parent.parent
sys.path.insert(0, str(PROJECT_ROOT))

# Use importlib to load main.py from this specific api/ dir, not any other api package
import importlib.util

api_main_path = Path(__file__).parent / "main.py"
spec = importlib.util.spec_from_file_location("api_main_module", api_main_path)
api_main_module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(api_main_module)

app = api_main_module.app

from fastapi.testclient import TestClient

client = TestClient(app)


def test_health_check_returns_200():
    """Test that /health returns 200 OK."""
    response = client.get("/health")
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "healthy"
    assert data["service"] == "fhir-contract-generator"
    assert "version" in data


def test_health_check_response_structure():
    """Test /health response has required fields."""
    response = client.get("/health")
    data = response.json()
    assert "status" in data
    assert "service" in data
    assert "version" in data


def test_ready_check_returns_200_or_503():
    """Test /ready returns 200 or 503 depending on environment."""
    response = client.get("/ready")
    assert response.status_code in [200, 503]


def test_ready_check_response_structure():
    """Test /ready response has checks object when ready."""
    response = client.get("/ready")
    if response.status_code == 200:
        data = response.json()
        assert "status" in data
        assert "checks" in data


def test_health_check_content_type():
    """Test /health returns application/json."""
    response = client.get("/health")
    assert "application/json" in response.headers["content-type"]


def test_ready_check_content_type():
    """Test /ready returns application/json."""
    response = client.get("/ready")
    assert "application/json" in response.headers["content-type"]


def test_health_check_no_auth_required():
    """Test /health endpoint does not require authentication."""
    response = client.get("/health")
    assert response.status_code == 200


def test_ready_check_no_auth_required():
    """Test /ready endpoint does not require authentication."""
    response = client.get("/ready")
    assert response.status_code in [200, 503]


def test_nonexistent_endpoint_returns_404():
    """Test that nonexistent endpoints return 404."""
    response = client.get("/nonexistent")
    assert response.status_code == 404


def test_health_check_version_format():
    """Test version in health response is valid semver format."""
    response = client.get("/health")
    data = response.json()
    version = data["version"]
    parts = version.split(".")
    assert len(parts) == 3
    for part in parts:
        assert part.isdigit()
