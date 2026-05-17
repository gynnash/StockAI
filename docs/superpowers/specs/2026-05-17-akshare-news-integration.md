# AKShare News/Announcement Data Integration

**日期:** 2026-05-17
**目标:** 为AI分析引擎接入真实新闻/公告/研报数据，让消息面评分有据可依。

---

## 模块1: AKShare Python 微服务

### 新建 `services/akshare_server/`

| 文件 | 用途 |
|------|------|
| `main.py` | FastAPI app, `/health` `/news/{symbol}` `/announcements/{symbol}` `/research/{symbol}` |
| `requirements.txt` | akshare, fastapi, uvicorn |
| `cache.py` | 内存 TTL 缓存 (新闻15min, 公告30min, 研报1h) |

### symbol 映射
`SH:600519` → `600519`, `SZ:000001` → `000001`

### 启动方式
`make run-akshare` 或 `python main.py --port 8500`

---

## 模块2: Go 侧集成

### 新建 `internal/akshare/client.go`
轻量 HTTP 客户端，调用 Python 微服务

### 修改 `internal/advisor/stock_analyst.go`
- 新增 `gatherNews()` 方法
- `Analyze` 中 `buildPrompt` 数据从2维变3维(基本面+技术面+消息面)
- `NewStockAnalyst` 构造函数增加 `akshareClient` 参数

### 修改 `cmd/server/main.go`
- 创建 akshareClient，传入 StockAnalyst
- 环境变量 `AKSHARE_SERVICE_URL`

---

## 涉及文件

| 文件 | 操作 |
|------|------|
| `services/akshare_server/main.py` | 新建 |
| `services/akshare_server/requirements.txt` | 新建 |
| `services/akshare_server/cache.py` | 新建 |
| `internal/akshare/client.go` | 新建 |
| `internal/advisor/stock_analyst.go` | 修改 |
| `cmd/server/main.go` | 修改 |
| `Makefile` | 修改 (新增 run-akshare) |
| `.env.example` | 修改 (新增 AKSHARE_SERVICE_URL) |
