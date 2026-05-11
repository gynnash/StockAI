# StockAI 量化平台重构设计

## 概述

将现有单用户股票盯盘工具重构为量化交易平台。删除登录注册多用户体系，新增插件化量化策略引擎、股票筛选推荐、AI 买卖建议。采用 Go + Python Sidecar 架构，Python 负责量化算法，Go 负责数据中枢和前端服务。

## 一、架构总览

```
浏览器 (Vanilla JS)
 ├── 实时盯盘 (WebSocket)
 ├── K线图表 + 买卖建议 (REST)
 └── 策略管理面板 (REST)
        │
Go 主进程 — 数据中枢
 ├── WebSocket Hub — 实时推送行情/信号
 ├── HTTP Handlers — REST API
 ├── StrategyManager — 管理 Python 策略进程生命周期，JSON-RPC 通信
 ├── StrategyEngine + SignalBus — 调度执行 + 信号分发（推送/存储/AI解读）
 ├── AIAdvisor — AI 解读买卖信号（OpenAI/Claude/Ollama 多 Provider 支持）
 ├── DataSourceRouter — 可插拔数据源路由
 │   ├── QOS (实时行情 + K线)
 │   ├── EastMoney (基本面)
 │   ├── Tushare (行情+基本面)
 │   ├── Yahoo Finance (历史K线)
 │   └── Wind/Choice (付费数据源，预留接口)
 └── SQLite — 配置/信号历史/流水线定义/参数模板持久化
        │  stdin/stdout JSON-RPC 2.0
Python 策略进程池
 ├── 趋势跟踪进程 (MACD金叉/死叉, MA突破, 布林带突破)
 ├── 均值回归进程 (RSI超买超卖, KDJ底部, 布林带回调)
 ├── 多因子进程 (价值/成长/动量/质量因子打分)
 └── 形态识别进程 (头肩顶底, 双顶底, 三角形突破)
```

## 二、需删除的模块

- `internal/handler/auth.go` — 登录注册
- `internal/middleware/auth.go` — JWT 认证中间件
- `internal/handler/admin.go` — 管理员邀请码管理
- `internal/model/user.go` — 用户/邀请码模型
- `internal/repo/user.go` — 用户仓库
- `internal/repo/invite_code.go` — 邀请码仓库
- SQLite `users` / `invite_codes` 表
- `web/login.html` / `web/admin.html` / `web/js/auth.js` / `web/js/admin.js`
- `mobile/` Flutter 目录（本次重构不包含移动端）
- `server/` 旧 Node.js 后端
- `public/` 目录（与 web/ 重复）

## 三、目录结构

```
StockAI/
├── cmd/
│   └── server/main.go            # 启动入口
├── internal/
│   ├── config/config.go          # 配置加载（移除JWT/Admin相关）
│   ├── db/sqlite.go              # 数据库 schema + 初始化
│   ├── model/                    # 领域模型
│   │   ├── quote.go              # Quote, KlineBar
│   │   ├── signal.go             # Signal, StrategyMeta
│   │   ├── financial.go          # FinancialData
│   │   └── config.go             # 策略配置、数据源配置、流水线定义
│   ├── repo/                     # 数据访问层
│   │   ├── watchlist.go
│   │   ├── signal.go             # 信号历史 CRUD
│   │   ├── strategy_config.go    # 策略启用/参数/模板
│   │   └── pipeline.go           # 流水线定义存储
│   ├── handler/                   # HTTP 处理器
│   │   ├── watchlist.go
│   │   ├── quote.go
│   │   ├── kline.go
│   │   ├── signal.go             # 信号查询/手动触发
│   │   ├── strategy.go           # 策略管理 CRUD
│   │   ├── pipeline.go           # 流水线 CRUD
│   │   ├── datasource.go         # 数据源配置管理
│   │   └── advisor.go            # AI 顾问配置管理
│   ├── datasource/               # 数据源插件
│   │   ├── interface.go          # QuoteDataSource, KlineDataSource, FundamentalDataSource
│   │   ├── router.go             # DataSourceRouter
│   │   ├── qos.go                # QOS WebSocket 行情 + K线
│   │   ├── eastmoney.go          # 东方财富基本面
│   │   ├── tushare.go            # Tushare 行情+基本面
│   │   ├── yahoo.go              # Yahoo Finance K线
│   │   └── wind.go               # Wind (预留)
│   ├── strategy/                 # Go 侧策略管理
│   │   ├── manager.go            # 进程管理、JSON-RPC 客户端
│   │   ├── process.go            # 单个 Python 子进程封装
│   │   └── jsonrpc.go            # JSON-RPC 2.0 编解码
│   ├── engine/                   # 策略引擎
│   │   ├── engine.go             # 调度器（行情驱动/定时/手动）
│   │   └── signal_bus.go         # 信号总线（推送+存储+AI解读）
│   ├── advisor/                   # AI 买卖建议
│   │   ├── advisor.go            # AIAdvisor 主逻辑
│   │   └── providers/
│   │       ├── openai.go         # OpenAI / 通义千问 / DeepSeek
│   │       ├── claude.go         # Claude API
│   │       └── ollama.go         # 本地 Ollama
│   ├── screener/                  # 股票筛选引擎
│   │   └── screener.go           # 多因子过滤/排序
│   └── ws/                        # WebSocket Hub
│       └── hub.go                # 移除 JWT 验证，简化连接管理
├── strategies/                    # Python 策略包
│   ├── requirements.txt           # pandas, numpy, ta-lib, scipy
│   ├── main.py                    # 入口，JSON-RPC server (stdin/stdout)
│   ├── base.py                    # BaseStrategy + StrategyMeta + Signal
│   ├── trend/
│   │   ├── macd_cross.py          # MACD 金叉/死叉
│   │   ├── ma_breakout.py         # 均线突破
│   │   └── bollinger_break.py     # 布林带突破
│   ├── reversal/
│   │   ├── rsi_oversold.py        # RSI 超买超卖
│   │   ├── kdj_bottom.py          # KDJ 底部
│   │   └── bollinger_revert.py    # 布林带均值回归
│   ├── multifactor/
│   │   ├── value_factor.py        # 价值因子 (PE/PB/股息率)
│   │   ├── growth_factor.py       # 成长因子 (营收/利润增速)
│   │   ├── momentum_factor.py     # 动量因子 (相对强弱)
│   │   └── quality_factor.py      # 质量因子 (ROE/毛利率)
│   └── pattern/
│       ├── head_shoulders.py      # 头肩顶/底
│       ├── double_top_bottom.py   # 双顶/底
│       └── triangle.py            # 三角形突破
├── web/                            # 前端
│   ├── index.html                 # 主页面（移除登录跳转）
│   ├── css/style.css
│   └── js/
│       ├── api.js                  # ApiClient（移除 auth headers）
│       ├── app.js                  # 启动入口
│       ├── watchlist.js            # 自选股组件
│       ├── kline.js                # K线图组件
│       ├── indicators.js           # 技术指标计算
│       ├── signal.js               # 信号列表组件
│       ├── strategy-manager.js     # 策略管理面板（启用/禁用/调参）
│       ├── strategy-pipeline.js    # 流水线编排 DAG 编辑器 (Canvas)
│       ├── settings.js             # 设置面板（数据源/Provider 配置）
│       └── utils.js                # 通用工具函数
├── Makefile
├── go.mod
└── .env.example
```

## 四、JSON-RPC 2.0 通信协议

Go 和 Python 之间通过 stdin/stdout 通信，一行一个 JSON 对象。

### 4.1 Go → Python

```json
{"jsonrpc":"2.0","method":"on_quote","params":{...},"id":null}
{"jsonrpc":"2.0","method":"run_screening","params":{...},"id":1}
{"jsonrpc":"2.0","method":"set_params","params":{...},"id":2}
{"jsonrpc":"2.0","method":"ping","id":3}
{"jsonrpc":"2.0","method":"get_status","id":4}
```

### 4.2 Python → Go

```json
{"jsonrpc":"2.0","method":"signal","params":{...},"id":null}
{"jsonrpc":"2.0","result":{...}}
{"jsonrpc":"2.0","error":{"code":-1,"message":"..."}}
```

## 五、Python Strategy 基类

```python
class BaseStrategy(ABC):
    @abstractmethod
    def meta(self) -> StrategyMeta: ...
    @abstractmethod
    def on_quote(self, quote: dict) -> Optional[Signal]: ...
    @abstractmethod
    def on_bars(self, bars: list[dict]) -> Optional[Signal]: ...
    def set_params(self, params: dict): ...
```

关键设计：
- `StrategyMeta` 声明策略名称、类别、可调参数 schema、显示名
- `on_quote` 每笔行情 tick 调用，`on_bars` 收到 K 线数组时调用
- `set_params` 运行时热更新参数（用户在 UI 上调参后即时生效）
- 返回 `None` 表示无信号，返回 `Signal` 对象触发信号流

## 六、Go StrategyManager

- 每个策略类别（trend/reversal/multifactor/pattern）可运行独立 Python 进程
- `StrategyManager` 管理进程池：Start/Stop/Restart/SendQuote/SendBars/SetParams
- 进程崩溃自动重启（3 次重试，退避策略）
- 通过 `os/exec` 启动 Python 子进程，stdin/stdout 管道通信

## 七、信号总线 (SignalBus)

收到 Python 策略信号后的处理链：

1. **冷却检查** — 同一策略+股票在 5 分钟内不重复推送
2. **WebSocket 推送** — `hub.BroadcastSignal()` 实时推送到浏览器
3. **SQLite 持久化** — 信号历史记录（用于回溯和统计）
4. **AI 解读** — 异步调用 AIAdvisor 生成解读文本

## 八、AI 买卖建议顾问 (AIAdvisor)

- `LLMProvider` 接口：`Chat(messages []Message) (string, error)`
- 内置 Provider：OpenAI / Claude / Ollama（本地）
- System Prompt 角色：中文量化分析师，2-3 句解读信号
- 缓存：同策略+股票+价格 5 分钟内复用已有解读
- 前端可配置 Provider、API Key、自定义 prompt 模板

## 九、数据源可插拔

三种数据源接口：

```go
type QuoteDataSource interface {
    Name() string; Connect() error; Subscribe([]string) error
    OnQuote(func(Quote)); Close() error
}
type KlineDataSource interface {
    Name() string; Fetch(symbol, interval string, count int) ([]KlineBar, error)
}
type FundamentalDataSource interface {
    Name() string; FetchFinancials(symbol string) (*FinancialData, error)
    FetchBatch(symbols []string) (map[string]*FinancialData, error)
}
```

DataSourceRouter 根据 SQLite 配置路由到具体实现。前端设置面板可切换数据源并配置 API Key。

## 十、SQLite 数据库 Schema

```sql
-- 自选股
CREATE TABLE watchlist (symbol TEXT NOT NULL, name TEXT NOT NULL, added_at TEXT NOT NULL, PRIMARY KEY (symbol));

-- 信号历史
CREATE TABLE signals (
    id TEXT PRIMARY KEY, strategy TEXT, category TEXT, symbol TEXT, name TEXT,
    action TEXT, confidence REAL, price REAL, reason TEXT, indicators TEXT,
    ai_comment TEXT, created_at TEXT
);

-- 策略配置（启用状态 + 参数 + 参数模板）
CREATE TABLE strategy_config (
    name TEXT PRIMARY KEY, category TEXT, enabled INTEGER DEFAULT 1,
    params TEXT, template_name TEXT, updated_at TEXT
);

-- 流水线定义
CREATE TABLE pipelines (
    id TEXT PRIMARY KEY, name TEXT, definition TEXT, enabled INTEGER DEFAULT 1,
    created_at TEXT, updated_at TEXT
);

-- 数据源配置
CREATE TABLE datasource_config (
    source_type TEXT NOT NULL,  -- quote / kline / fundamental
    provider TEXT NOT NULL,     -- qos / tushare / eastmoney / yahoo / wind
    api_key TEXT, config TEXT, PRIMARY KEY (source_type)
);

-- AI 配置
CREATE TABLE advisor_config (
    provider TEXT PRIMARY KEY,  -- openai / claude / ollama
    api_key TEXT, model TEXT, base_url TEXT, system_prompt TEXT
);
```

## 十一、前端页面设计

### 主页面

基于现有 `web/index.html` 改造，移除登录跳转逻辑。Tab 页签：

| Tab | 名称 | 功能 |
|-----|------|------|
| 1 | 自选股 | 添加/删除自选股，实时行情卡片，信号标记 |
| 2 | K线 | 大尺寸 K 线图，信号标注，技术指标叠加 |
| 3 | 信号 | 实时信号流列表，筛选（按策略/股票/方向），AI 解读展示 |
| 4 | 策略 | 策略管理面板（见下方详细设计） |
| 5 | 设置 | 数据源/Provider/API Key 配置 |

### 策略管理面板

两个子 Tab：
- **策略列表** — 左侧类别树（趋势/均值/多因子/形态），右侧策略详情（启用开关、参数滑块、信号统计表格）
- **流水线编排** — Canvas DAG 编辑器，拖拽节点连线，可视化构建策略组合

### 流水线编排 DAG 编辑器

Canvas 实现，零外部依赖：
- 节点类型：数据源（行情/K线/基本面）、策略（各算法）、合并器（加权合并）、输出（信号）
- 节点可拖拽移动，连线为贝塞尔曲线
- 双击节点弹出参数配置面板
- 导出/导入 JSON 流水线定义
- 流水线配置存 SQLite

## 十二、API 路由

| Method | Path | 说明 |
|--------|------|------|
| GET/POST/DELETE | `/api/watchlist[/:symbol]` | 自选股 CRUD |
| GET | `/api/quote/:symbol` | 实时报价 |
| GET | `/api/kline/:symbol` | K线数据 |
| GET | `/api/signals` | 信号历史 |
| POST | `/api/signals/scan` | 手动触发全量扫描 |
| GET | `/api/strategies` | 策略列表及元信息 |
| PUT | `/api/strategies/:name` | 更新策略配置 |
| POST | `/api/strategies/:name/run` | 手动运行单策略 |
| GET/POST/PUT/DELETE | `/api/pipelines[/:id]` | 流水线 CRUD |
| GET/PUT | `/api/settings/datasource` | 数据源配置 |
| GET/PUT | `/api/settings/advisor` | AI顾问配置 |
| GET | `/ws` | WebSocket（行情 + 信号 + 连接状态） |
| GET | `/` | 静态主页 (index.html) |

## 十三、非功能需求

- **Python 环境管理**：项目根目录 `requirements.txt`，启动时自动检查依赖并提示安装
- **进程容错**：Python 策略进程崩溃自动重启（3次重试，指数退避），不影响主进程和前端
- **性能**：行情数据不经过 Python 中转，Go 直接推前端；仅策略相关 tick 才转发到 Python 进程
- **日志**：Python 进程 stderr 重定向到 Go 日志输出，统一日志管理
