# B阶段：Tushare 基本面数据接入 + AI 深度分析

**日期：** 2026-05-17
**目标：** 在现有技术面推荐引擎基础上，引入 Tushare 基本面数据和 OpenAI LLM 联网搜索，实现"AI 深度分析"能力——用户按需触发，输出技术面+基本面+消息面融合研判。

---

## 模块1：Tushare 数据接入层

### 新建文件

`internal/tushare/client.go` — Tushare HTTP API 客户端

**采集数据范围（免费版可用，Pro 版无缝切换）：**

- 股票列表 `stock_basic` + 行业分类 + 概念板块
- 日线行情 `daily`
- 利润表 `income` / 资产负债表 `balancesheet` / 现金流量表 `cashflow`
- 财务指标 `fina_indicator`（PE/PB/ROE/毛利率/负债率等）
- 估值指标 `daily_basic`（PE_TTM/PB_LF/PS_TTM/总市值等）
- 业绩预告 `forecast` / 业绩快报 `express`
- 十大股东 `top10_holders` / 股东增减持 `stk_holdernumber`
- ST 列表 `stk_managers` / 停复牌 `trade_cal` / 涨跌停 `stk_limit`
- 主营业务构成 `fina_mainbz`

**关键设计：**
- 统一 Token 配置（`TUSHARE_TOKEN` 环境变量），免费版/Pro 版仅 token 不同
- 所有接口带 TTL 缓存（财报类 12h，行情类 5min，基础信息类 24h）
- 返回数据不做裁剪，完整保留原始 JSON

### 修改文件

`internal/datasource/tushare.go` — 当前是桩实现（所有方法 return nil）。改为调用 `internal/tushare/client.go` 的真实实现，实现 `QuoteDataSource`、`KlineDataSource`、`FundamentalDataSource` 三个接口。

---

## 模块2：AI 深度分析引擎

### 新建文件

`internal/advisor/stock_analyst.go` — 编排 LLM 调用流程

**数据聚合层（分析触发时执行）：**
1. Tushare 基本面快照（财务指标 + 估值 + 股东 + 行业分类）
2. 技术面指标（MA/RSI/MACD + 规则引擎 buy/sell 结果）
3. 联网搜索（行业动态 + 近期公告 + 机构研报舆情）

**LLM 推理层（OpenAI gpt-5.5）：**

Prompt 结构：
- 角色：资深 A 股量化分析师
- 输入：股票代码 + Tushare 原始数据 + 技术面指标 + 联网搜索结果
- 任务：判断买卖点（买入/关注/持有/减仓）、给出置信度（0~1）、按维度打分（技术/基本/消息）、列出主要风险
- 输出：严格 JSON Schema

**结果处理：**
- 结构化保存到 `ai_analysis_cache` 表
- 缓存 TTL 4 小时（收盘前不清除，避免盘中重复调）
- 前端展示 "AI 深度研判" 卡片

### 复用现有包

`internal/advisor/` 包已有 `advisor.go`（Prompt 模板引擎 + 5 分钟缓存）、`openai.go`（OpenAI API 调用）。AI 分析引擎在现有基础上扩展，新增 `stock_analyst.go` 编排数据聚合 + Prompt 构建 + 结果解析。

---

## 模块3：数据库扩展

### 修改文件

`internal/db/sqlite.go` — 新增 3 张表到 schema：

```sql
CREATE TABLE IF NOT EXISTS stock_basic_info (
    symbol        TEXT NOT NULL PRIMARY KEY,
    name          TEXT NOT NULL,
    market        TEXT NOT NULL DEFAULT '',
    industry_lv1  TEXT DEFAULT '',
    industry_lv2  TEXT DEFAULT '',
    concept_tags  TEXT DEFAULT '[]',
    list_date     TEXT DEFAULT '',
    is_st         INTEGER DEFAULT 0,
    is_suspended  INTEGER DEFAULT 0,
    updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS financial_reports (
    symbol           TEXT NOT NULL,
    report_period    TEXT NOT NULL,
    disclosure_date  TEXT DEFAULT '',
    revenue          REAL DEFAULT 0,
    net_profit       REAL DEFAULT 0,
    roe              REAL DEFAULT 0,
    gross_margin     REAL DEFAULT 0,
    eps              REAL DEFAULT 0,
    bps              REAL DEFAULT 0,
    cfps             REAL DEFAULT 0,
    debt_ratio       REAL DEFAULT 0,
    current_ratio    REAL DEFAULT 0,
    pe_ttm           REAL DEFAULT 0,
    pb_lf            REAL DEFAULT 0,
    ps_ttm           REAL DEFAULT 0,
    total_mv         REAL DEFAULT 0,
    top10_shareholders TEXT DEFAULT '[]',
    raw_data         TEXT DEFAULT '{}',
    updated_at       TEXT NOT NULL,
    PRIMARY KEY (symbol, report_period)
);

CREATE TABLE IF NOT EXISTS ai_analysis_cache (
    symbol              TEXT NOT NULL PRIMARY KEY,
    analysis_json       TEXT NOT NULL DEFAULT '{}',
    data_snapshot_hash  TEXT DEFAULT '',
    model_version       TEXT DEFAULT 'gpt-5.5',
    created_at          TEXT NOT NULL,
    expires_at          TEXT NOT NULL
);
```

`financial_reports.raw_data` 保留 Tushare 原始 JSON，LLM 调用时直接传入，不丢失任何字段。

---

## 模块4：前端 AI 分析面板

### 新建/修改文件

- `web/js/ai-analysis.js` — AI 分析组件
- `web/js/api.js` — 新增 AI 分析 API 方法
- `web/js/app.js` — 初始化 AI 分析组件
- `web/css/style.css` — AI 分析面板样式
- `web/index.html` — 加载 ai-analysis.js

**交互流程：**
1. 用户点击推荐卡片左侧的 [AI 分析] 按钮
2. 按钮变为 loading 态，显示进度（拉取基本面 → 搜索新闻 → 生成研判）
3. 完成后展示 AI 研判卡片（综合评分 + 三维打分 + 买卖建议 + 风险提示）
4. 若 4 小时内已缓存，直接展示并标注 "缓存"
5. 失败回退：保留规则引擎解释，toast 通知错误

---

## 分步实施顺序

### 第一步（本次）：模块1 + 模块3
- 新建 `internal/tushare/client.go`
- 改写 `internal/datasource/tushare.go`（从桩变为真实实现）
- 修改 `internal/db/sqlite.go`（新增 3 张表）
- 更新 `internal/config/config.go`（新增 `TUSHARE_TOKEN` 配置项）
- 可验证产出：go test 通过，Tushare 数据能写入 SQLite

### 第二步（后续）：模块2 + 模块4
- 新建 `internal/advisor/stock_analyst.go`
- 新建 `web/js/ai-analysis.js`
- 修改前端页面集成 AI 分析面板
- 可验证产出：点击 AI 分析按钮 → LLM 返回研判 JSON → 前端渲染

---

## 环境变量新增

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `TUSHARE_TOKEN` | Tushare API token（免费版注册即得） | 空（不启用） |
| `OPENAI_API_KEY` | OpenAI API key（已有 advisor_config 表） | 空 |
| `AI_ANALYSIS_CACHE_TTL` | AI 分析缓存时长 | 4h |
