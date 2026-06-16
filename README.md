# FHIR Contract Generator

LIS/PACS FHIR 接口契约自动生成工具。

## 目标岗位

- 信息科（接口文档管理员）
- 医保办（对账参考）
- 卫健委评测对接人

## 触发场景

- 新接入 LIS/PACS 子系统
- 卫健委互联互通评测前
- 厂商交接时

## 产品概述

输入：脱敏 YAML/JSON 接口文档（含 20 条 LIS + 10 条 PACS 字段）

输出：FHIR R4 映射草稿（Markdown + JSON Schema）→ 人工审核 → 提交评测

## 技术栈

- **Go CLI**（核心映射引擎）
- **Python OpenAI SDK**（LLM 辅助，非核心判别链）
- **React SPA**（前端界面）
- **FastAPI**（REST API 层）
- **SQLite**（契约版本历史）
- **config.yaml**（配置文件）

## 核心模块目录结构

```
fhir-contract-generator/
├── cmd/generator/          # Go CLI 入口
├── internal/
│   ├── config/             # 配置加载
│   ├── parser/             # YAML/JSON 解析器
│   ├── mapper/            # FHIR R4 映射引擎（核心差异化）
│   ├── llm/               # LLM 辅助模块（Python binding）
│   ├── contract/          # 契约文档生成器
│   └── storage/           # SQLite 版本历史
├── api/                    # FastAPI REST API
├── web/                    # React SPA 前端
├── scripts/                # Python 辅助脚本
├── sample_data/            # 样例数据
└── Dockerfile / docker-compose.yml
```

## 部署说明

### 本地构建

```bash
# Go CLI
go build -o fhir-contract-generator ./cmd/generator

# Python 依赖
pip install -r scripts/requirements.txt

# 前端
cd web && npm install && npm run build
```

### Docker 部署

```bash
docker-compose up --build
```

### 配置

1. 复制 `.env.example` 为 `.env`，填入 `OPENAI_API_KEY`
2. 修改 `config.yaml` 中的阈值、路径、FHIR 版本

## 使用方式

### CLI

```bash
./fhir-contract-generator --input sample_data/lis_fields.yaml --output ./output
```

### REST API

```bash
curl -X POST http://127.0.0.1:8080/generate -F "file=@sample_data/lis_fields.yaml"
```

### API 鉴权

当前 API Key 鉴权为 **stub 实现**，适用于快速集成与内部测试。

#### 当前行为
- 启用方式：设置环境变量 `API_KEYS=key1,key2,...`
- 认证 Header：`X-API-Key`
- 无密钥时返回 `401 Missing API Key`
- 密钥无效时返回 `401 Invalid API Key`

#### 生产环境扩展建议
1. **JWT 鉴权**：替换 `verify_api_key` 为 JWT decode，验证 signature 与 expiry
2. **OAuth 2.0 / OIDC**：集成身份提供商（Keycloak、Auth0 等），使用 Bearer Token
3. **IP 白名单**：在 middleware 层追加来源 IP 校验
4. **密钥轮转**：将 `API_KEYS` 替换为 Redis/RDBMS 中的动态密钥表，支持主动撤销

#### 代码扩展点
- `api/auth.py` — 替换 `verify_api_key` 实现即可升级为 JWT
- `api/main.py` — 在需要鉴权的端点上添加 `Depends(verify_api_key)` 即可保护该端点

### Web UI

访问 `http://127.0.0.1:3000` 使用前端界面上传接口文档。

## 安装

### Go CLI 本地构建

```bash
git clone <repository>
cd fhir-contract-generator
go build -o fhir-contract-generator ./cmd/generator
```

### Python 依赖

```bash
pip install -r scripts/requirements.txt
```

### 前端

```bash
cd web && npm install && npm run build
```

### Docker

```bash
docker build -t fhir-contract-generator .
docker-compose up --build
```

## 配置

### .env.example

```bash
cp .env.example .env
# 编辑 .env，填入 OPENAI_API_KEY（可选，LLM 辅助降级为纯规则引擎）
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

## 核心差异化

FHIR R4 映射引擎（规则引擎主导）：

- 覆盖 FHIR R4 所有资源类型的字段映射规则，含边界异常
- 合成 30 条 benchmark 对比 LLM 辅助 vs 纯规则引擎
- 100 条字段 3 秒内全量映射

## 常见问题（FAQ）

**Q：LLM 辅助模块是否必须？**  
A：不需要。`OPENAI_API_KEY` 未配置时，系统自动降级为纯规则引擎，功能不受影响。

**Q：支持哪些 FHIR 版本？**  
A：当前默认 FHIR R4，config.yaml 中可配置 `fhir_version`。

**Q：映射结果如何人工审核？**  
A：CLI 模式下使用 `--review` 进入交互式审核，逐字段确认或修改。API/Web 模式下查看置信度标签（高/中/低），优先处理低置信度映射。

**Q：批量处理支持哪些文件格式？**  
A：支持 `.yaml` 和 `.json`，通过 `--batch <directory>` 批量导入，结果打包为 ZIP。

**Q：Docker 部署后数据如何持久化？**  
A：`docker-compose.yml` 中配置了 `data/` volume，SQLite 数据库与样例数据持久化到宿主机。

**Q：映射引擎的可观测性指标有哪些？**  
A：结构化日志（logrus）和 Prometheus 指标（`mapper_mapping_total`、`mapper_mapping_success`、`mapper_mapping_duration_seconds`），通过 `GET /metrics` 端点获取。

**Q：API 鉴权如何扩展为生产环境？**  
A：当前为 API Key stub 实现，扩展方案见上方「API 鉴权」小节，建议替换为 JWT 或 OAuth 2.0。

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |