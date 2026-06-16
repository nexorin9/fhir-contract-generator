"""API Key authentication middleware stub for FHIR Contract Generator API."""
import os
from typing import Optional

from fastapi import HTTPException, Request, status
from fastapi.security import APIKeyHeader

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------
# API keys are loaded from environment variables at startup.
# Format: API_KEYS=key1,key2,key3  (comma-separated list)
# For production, replace with JWT/session-based auth.
_api_keys: set[str] = set()

# Header name for API key authentication
API_KEY_HEADER_NAME = "X-API-Key"

# ---------------------------------------------------------------------------
# Initialisation (called by main.py at startup)
# ---------------------------------------------------------------------------

def init_auth() -> None:
    """Load API keys from environment variable."""
    global _api_keys
    keys_env = os.environ.get("API_KEYS", "")
    if keys_env:
        for k in keys_env.split(","):
            k = k.strip()
            if k:
                _api_keys.add(k)


# ---------------------------------------------------------------------------
# API Key scheme for FastAPI dependency injection
# ---------------------------------------------------------------------------
api_key_header = APIKeyHeader(name=API_KEY_HEADER_NAME, auto_error=False)


async def verify_api_key(api_key: Optional[str] = None) -> str:
    """
    Verify the API key from the X-API-Key header.

    Returns the key string if valid.
    Raises HTTPException 401 if missing or invalid.
    """
    if not api_key:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail={
                "error": "missing_api_key",
                "message": f"Missing '{API_KEY_HEADER_NAME}' header. "
                           "Please provide a valid API key.",
                "www_authenticate": API_KEY_HEADER_NAME,
            },
        )

    if api_key not in _api_keys:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail={
                "error": "invalid_api_key",
                "message": "The provided API key is invalid.",
                "www_authenticate": API_KEY_HEADER_NAME,
            },
        )

    return api_key


async def optional_api_key(request: Request) -> Optional[str]:
    """
    Optional API key verification — allows unauthenticated access
    but records the key if provided.

    Returns the key string if valid, None otherwise.
    Raises HTTPException 403 if the key is invalid (but not if absent).
    """
    api_key = request.headers.get(API_KEY_HEADER_NAME)
    if not api_key:
        return None

    if api_key not in _api_keys:
        raise HTTPException(
            status_code=status.HTTP_403_FORBIDDEN,
            detail={
                "error": "invalid_api_key",
                "message": "The provided API key is invalid. Access denied.",
            },
        )

    return api_key


# ---------------------------------------------------------------------------
# Extension notes (for README / docs)
# ---------------------------------------------------------------------------
AUTH_EXTENSION_NOTES = """
## API 鉴权扩展说明

当前 API Key 鉴权为 **stub 实现**，适用于快速集成与内部测试。

### 当前行为
- 启用方式：设置环境变量 `API_KEYS=key1,key2,...`
- 认证Header：`X-API-Key`
- 无密钥时返回 `401 Missing API Key`
- 密钥无效时返回 `401 Invalid API Key`

### 生产环境扩展建议
1. **JWT 鉴权**：替换 `verify_api_key` 为 JWT decode，验证 signature 与 expiry
2. **OAuth 2.0 / OIDC**：集成身份提供商（Keycloak、Auth0 等），使用 Bearer Token
3. **IP 白名单**：在 middleware 层追加来源 IP 校验（`request.client.host`）
4. **密钥轮转**：将 `API_KEYS` 替换为 Redis/RDBMS 中的动态密钥表，支持主动撤销

### 代码扩展点
- `api/auth.py` — 替换 `verify_api_key` 实现即可升级为 JWT
- `api/main.py` — 在需要鉴权的端点上添加 `Depends(verify_api_key)` 即可保护该端点
"""