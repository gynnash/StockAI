# 基于 gynnash/StockAI 构建以股票推荐为核心的网站产品技术文档

## 执行摘要

已启用连接器只有 **github**，本次先通过 GitHub connector 审阅 **gynnash/StockAI**，再补充外部权威资料。检视结果表明，`StockAI` 当前是一个以 **QOS 行情接入 + 浏览器端盯盘** 为核心的轻量原型：依赖极少，入口为 `server/index.js`，前端为原生 HTML/CSS/JS，已具备自选股、K 线、持仓、预警、技术面买卖分析等能力，但数据持久化仍是本地 JSON，同步文件读写、单进程路由装配、客户端侧评分逻辑，都明显偏向单机原型而不是面向多用户订阅型荐股网站的生产架构。fileciteturn9file0L3-L3 fileciteturn14file0L3-L3 fileciteturn19file0L3-L3 fileciteturn25file0L3-L3

从产品方向看，仓库已经给出了一个非常好的“低成本起点”：QOS 适配、K 线请求、实时快照广播、买卖信号解释、持仓盈亏与价格预警都可以直接复用；但若目标升级为 **“面向中国 A 股、以股票推荐为核心的网站产品”**，必须把能力中心从“盯盘”迁移到“推荐引擎 + 数据平台 + 订阅权限 + 可解释风控”。建议目标用户分为三层：一是高频查看推荐榜和个股解释的个人投资者；二是需要多因子、消息面、行业链路解释的研究型用户；三是负责策略上线、订阅运营、数据和模型健康度的内部运营/管理员。QOS 官方资料确认其提供 A 股、港股、美股等多市场的 WebSocket/REST 实时行情、实时 K 线和历史 K 线；巨潮资讯明确提供法定信息披露、F10、数据 API 与企业图谱入口；Tushare 和 AKShare 适合作为财务、分钟线、特色因子与回溯补数层；上交所官网则可作为规则、公告与市场数据的官方补充入口。citeturn3view0turn27view0turn3view1turn6view2turn25view0turn26view0turn11view1

**建议的核心价值主张** 是：以“**技术面 + 基本面 + 消息面 + 行业链路**”融合评分驱动推荐，输出 **可执行、可解释、可风控、可订阅** 的买入/观察/减仓建议，而不是仅显示行情或单一技术指标。当前仓库前端已经有分析页、预警页、持仓页，这意味着开发上不必推倒重来，而应采用“**保留现有交互骨架，重构数据和推荐中台**”的路线。fileciteturn25file0L3-L3 fileciteturn29file0L3-L3 fileciteturn30file0L3-L3

在并发、预算、部署环境未指定的情况下，建议按三档方案规划：

| 方案 | 适用场景 | 推荐部署 | 典型组成 |
|---|---|---|---|
| 轻量 MVP | 小团队验证、内测、< 100 同时在线 | 单机或 2 台 Docker Compose | Node BFF、Python 模型服务、PostgreSQL、Redis |
| 标准生产 | 付费订阅、数百并发、分钟级重算 | 3 节点 K8s 或托管容器 | API Gateway、Collector、ETL Worker、Model Serving、PG/Timescale、Redis、对象存储 |
| 数据密集型 | 大规模推荐榜、回测与报表重 | K8s + 托管数仓 | 上述组件 + ClickHouse 分析层 + 独立训练集群 |

## StockAI 基线评估

`StockAI` 的工程基线可以概括为：**Node.js + Express 单体后端，QOS 作为行情源，浏览器端原生前端，JSON 文件持久化，技术面分析主要在前端执行**。`server/index.js` 负责挂载 `watchlist`、`alerts`、`holdings`、`quote`、`kline` 路由，并且把 QOS 客户端、WebSocket 广播器和预警引擎直接串在同一进程中；`README` 与 `package.json` 也清楚表明这是一个“个人股票盯盘工具”而非完整订阅产品。fileciteturn14file0L3-L3 fileciteturn8file0L3-L3 fileciteturn9file0L3-L3

### 当前代码基线与建议动作

| 当前模块 | 仓库实现现状 | 可保留价值 | 主要问题 | 建议动作 |
|---|---|---|---|---|
| 行情接入 | `server/qos-client.js` 负责 WebSocket 连接、订阅、重连、心跳、快照与历史 K 线请求 | 可直接作为第一版市场数据适配器 | 仅单源，未形成 source abstraction | **保留并抽象为 `MarketDataAdapter`** |
| WebSocket 广播 | `server/ws-handler.js` 缓存最新报价并向浏览器广播 | 很适合作为实时快照缓存原型 | 无鉴权、无 topic 分层、无多租户 | **重构为 Realtime Hub** |
| 预警 | `server/alert-engine.js` 支持阈值触发与 30 分钟去重 | 业务逻辑已成形 | 每次报价都从磁盘重载 alerts，扩展性差 | **改为 Redis/DB 驱动** |
| 存储 | `server/storage.js` + `data/*.json` | 便于本地演示 | 同步文件读写、全局共享、无用户隔离 | **替换为 PG/Timescale + ORM** |
| 技术分析 | `public/js/indicators.js`、`analysis.js` 具备 MA/RSI/MACD/背离/量价规则 | 可作为规则基线与解释器 | 前端执行、只覆盖技术面 | **下沉到服务端并扩展基本面/消息面** |
| 前端界面 | `index.html` 已有自选、K 线、持仓、预警、分析页 | 可复用交互骨架 | 推荐中心不是首页主视图 | **改为推荐优先的信息架构** |
| 权限体系 | 前端已有 `login.html`、`admin.html`、`auth.js`、`admin.js` | 说明产品已有“账号/管理”意图 | 后端入口未挂载 auth/admin 路由，WebSocket 也未校验 token | **补全 Auth/RBAC，或在 MVP 先移除假入口** |

上表对应的代码依据分别来自 QOS 接入、路由装配、WebSocket 广播、预警逻辑、JSON 存储、分析页和权限相关前端文件。尤其值得注意的是：仓库前端已经实现了 `/api/auth/login`、`/api/auth/register`、`/api/admin/invite-codes` 的调用逻辑，并在 WebSocket 连接中附带 `token`，但 `server/index.js` 实际只挂载了 watchlist、alerts、holdings、quote、kline 相关路由，`WsHandler` 也没有对 token 进行验证；这说明当前权限体系处于“前端意图已出现、后端尚未闭环”的状态。fileciteturn16file0L3-L3 fileciteturn17file0L3-L3 fileciteturn18file0L3-L3 fileciteturn19file0L3-L3 fileciteturn27file0L3-L3 fileciteturn34file0L3-L3 fileciteturn35file0L3-L3 fileciteturn36file0L3-L3

另一个关键事实是，当前推荐能力本质上仍是 **“客户端技术面打分器”**：`analysis.js` 会为每只股票拉取最近 100 根日 K，计算 MA/RSI/MACD，并基于 8 个卖出信号和 10 个买入信号给出百分制指数；`indicators.js` 明确写死了权重体系，例如卖出侧的 RSI/MACD 顶背离、MA5 死叉 MA20、成交量死叉等，买入侧的金叉、底背离、放量突破、多头排列等。这个基础非常适合当作 **推荐系统的规则基线、解释模板和 cold-start 方案**，但不足以支撑财报、公告、新闻和行业关系融合。fileciteturn29file0L3-L3 fileciteturn30file0L3-L3 fileciteturn8file0L3-L3

再补充一个很有价值的基线能力：`qos-client.js` 已经实现了断线重连、指数退避、15 秒心跳、快照请求 `RS`、历史 K 线请求 `RH`、订阅 `S`/取消订阅 `SC`；这与 QOS 官方 WebSocket 文档中的心跳、订阅快照、实时快照请求、K 线历史请求和 10-30 秒心跳要求是对得上的，因此 **现有 QOS 接入可以直接保留为生产版第一阶段的主行情适配器**。fileciteturn16file0L3-L3 citeturn28view0turn28view1turn28view2turn28view3

## 功能需求

从“盯盘工具”升级为“推荐网站”后，功能中心应当从 **实时看盘** 转为 **推荐、解释、订阅、复盘**。当前 UI 已有“自选股、K 线、持仓、预警、分析”五个主要 tab，因此最稳妥的策略不是彻底重写，而是把“分析”扩展成真正的“推荐中心”，并让推荐榜单、个股解释、风控提示成为首页主视图。fileciteturn25file0L3-L3

### 模块化功能清单

| 模块 | MVP 必做 | 后续增强 | 输入 | 输出 |
|---|---|---|---|---|
| 数据采集 | 实时行情、历史 K 线、财报、公告、官方新闻、基础行业分类 | 舆情、产业链、龙虎榜、资金流、机构调研 | QOS / Tushare / CNINFO / SSE / AKShare | 标准化原始事件流 |
| 数据存储 | ODS 原始层、DWD 标准层、用户表、推荐表 | ClickHouse 分析层、向量检索层 | 行情、财报、新闻、图谱、用户行为 | 可查询、可审计数据集 |
| 特征工程 | 技术指标、估值、成长、质量、波动率、事件标签 | 图特征、关系传播、主题热度、用户画像特征 | 标准化数据层 | Feature Store |
| 模型与推荐引擎 | 技术/基本/消息三路融合评分；短线/波段/中线模型 | 图网络、个性化重排、行业轮动模型 | Feature Store、模型版本 | 买入/观察/减仓建议 |
| 用户界面与交互 | 推荐中心、个股详情、自选、持仓、告警、登录/订阅页 | 复盘页、条件选股器、策略对比页 | 推荐 API、行情 API | 可解释榜单与个股页 |
| 权限与订阅 | 匿名/免费/付费/管理员四类角色 | 企业版、研究员角色、邀请码后台 | 用户、订单、权益 | 页面/接口/频率控制 |
| 告警与推送 | 站内提醒、Email/企业微信/钉钉 | App Push、短信、Webhook | 推荐结果、价格事件 | 多通道通知 |
| 日志与监控 | 请求日志、任务日志、行情延迟、模型版本监控 | 数据质量告警、成本监控、A/B 实验看板 | API、任务、模型 | SLA/SLO 与告警 |

### 目标用户与页面目标

| 用户 | 核心诉求 | 首页看到什么 | 付费点 |
|---|---|---|---|
| 普通投资者 | 快速知道今天看哪些票 | 推荐榜、热度、风险等级、三条解释 | 更多推荐位、更多历史解释、更多告警 |
| 研究型用户 | 想知道“为什么推荐” | 因子拆解、新闻情绪、财报摘要、同板块对比 | 回测、模型解释、筛选器、导出 |
| 管理员/运营 | 看数据/模型是否稳定 | ETL 作业、源延迟、付费用户、投诉反馈 | 内部能力，不对外售卖 |

## 系统架构设计

推荐产品的目标架构应当是：**保留 StockAI 的 WebSocket 看盘体验，但把数据采集、ETL、特征工程、模型训练、在线推理、订阅与告警拆成可独立演进的组件**。QOS 文档确认它同时支持 WebSocket 与 REST 接入，支持 A 股市场代码、K 线枚举值、实时快照和 K 线历史请求；Qlib 则提供了从数据处理、模型训练、回测、风险建模到在线服务的完整量化研究链路。把两者结合，最合适的路线就是：**Node 保实时接口与 BFF，Python 保特征、训练、推理与回测**。citeturn27view0turn28view0turn28view1turn23view0turn23view1

```mermaid
flowchart LR
    subgraph Client
        Web[Web 前端]
        Admin[管理后台]
    end

    subgraph Access
        Gateway[API Gateway / BFF]
        Auth[Auth & Subscription]
        WS[Realtime Hub]
    end

    subgraph DataSources
        QOS[QOS WS/REST]
        CNINFO[CNINFO / WebAPI]
        SSE[SSE / SZSE 官方入口]
        TS[Tushare]
        AK[AKShare]
    end

    subgraph DataPlane
        Collector[Collectors]
        ETL[ETL & Data Quality]
        Stream[Redis Streams]
    end

    subgraph Storage
        PG[(PostgreSQL / Timescale)]
        CH[(ClickHouse)]
        OBJ[(Object Storage)]
    end

    subgraph Intelligence
        Feature[Feature Store]
        Train[Training Pipeline]
        Registry[Model Registry]
        Serve[Model Serving]
        Reco[Recommendation Engine]
        Backtest[Backtest / Qlib]
    end

    Web --> Gateway
    Admin --> Gateway
    Web --> WS

    Gateway --> Auth
    Gateway --> Reco
    WS --> Stream

    QOS --> Collector
    CNINFO --> Collector
    SSE --> Collector
    TS --> Collector
    AK --> Collector

    Collector --> ETL
    ETL --> Stream
    ETL --> PG
    ETL --> CH
    ETL --> OBJ

    PG --> Feature
    CH --> Feature
    Feature --> Train
    Train --> Registry
    Registry --> Serve
    Serve --> Reco
    Reco --> Gateway
    Reco --> WS
    Feature --> Backtest
```

### API 设计原则

外部接口建议统一为 `/api/v1`，内部组件之间统一走 **HTTP + Redis Streams 事件流**。现有仓库已经有较清晰的资源划分：`/api/watchlist`、`/api/alerts`、`/api/holdings`、`/api/quote`、`/api/kline`，因此推荐保留当前资源语义，只做版本化与多用户化，而不是重新命名全部接口。fileciteturn20file0L3-L3 fileciteturn21file0L3-L3 fileciteturn22file0L3-L3 fileciteturn23file0L3-L3 fileciteturn24file0L3-L3

建议对外 API 分成五组：

| API 组 | 作用 | 示例 |
|---|---|---|
| 行情 API | 个股详情、K 线、盘口、实时流 | `/api/v1/market/quotes:batch` |
| 推荐 API | 推荐榜、个股推荐解释、模型版本 | `/api/v1/recommendations` |
| 用户 API | 自选、持仓、偏好、历史浏览 | `/api/v1/users/me/watchlist` |
| 告警 API | 策略事件、价格事件、推送订阅 | `/api/v1/alerts` |
| 管理 API | 数据源状态、作业、模型发布、订阅权益 | `/api/v1/admin/jobs` |

### 第三方数据源与更新频率

| 数据源 | 角色定位 | 适合采什么 | 建议频率 |
|---|---|---|---|
| QOS | 实时主行情源 | 实时快照、最新 K 线、历史 K 线、基础信息 | 盘中持续 |
| CNINFO | 官方披露与图谱源 | 公告、F10、公司资料、数据 API、企业图谱 | 5~15 分钟轮询，公告事件驱动 |
| 上交所/深交所 | 官方补充源 | 公告、规则、市场数据、交易统计、监管信息 | 日内轮询 + EOD |
| Tushare | 财务与参考数据源 | 分钟线、日线、财报、股东、停复牌、资金流、技术面因子 | 盘前/盘中批量 + EOD |
| AKShare | 开源补数与快速验证源 | 股票数据、高频数据、NLP、HTTP/Docker 化接入 | 回溯、补数、研发环境 |

这一选型的依据是：QOS 官网与 API 文档明确提供 A 股/港股/美股实时行情、WebSocket、实时快照、历史 K 线和 K 线枚举；巨潮资讯首页列出了 **数据 API、行情中心、企业图谱、个股 F10**，并说明它是 **深交所法定信息披露平台**；上交所官网列出了上市公司信息、每日交易统计、行情信息、规则、法律声明与个人信息保护告知书；Tushare 文档列出了实时/历史分钟线、利润表、资产负债表、现金流、停复牌、ST 列表、技术面因子等；AKShare 文档则明确包含股票、高频、自然语言处理、HTTP 部署和 Docker 部署能力。citeturn3view0turn27view0turn28view0turn28view1turn3view1turn6view2turn11view1turn25view0turn25view1turn25view3turn26view0turn26view3

值得单独指出的是，QOS 对配额的公开描述存在不一致：官网套餐页写的是免费版 **3 只产品、每分钟 5 次批量请求**，而 API 文档说明页又出现“默认 10 个产品、每分钟 10 次请求”和“默认 10 个产品、1 个连接、每条请求至少间隔 1 秒”的表述。生产设计里不要把来源配额硬编码进程序，而应有一张 **`data_source_contracts`** 配置表来维护实际采购套餐、symbol 上限、请求频率、连接数限制和 SLA。citeturn3view0turn27view0turn28view2

### 缓存策略、容错与扩展性

推荐采用四层缓存：

| 缓存层 | 存什么 | TTL | 目的 |
|---|---|---|---|
| L1 进程内缓存 | 最近一次报价、推荐榜快照 | 1~3 秒 | 降低 Redis 压力 |
| L2 Redis | 热门个股详情、推荐榜、会话 | 3~60 秒 | 低延迟读 |
| L3 Timescale 物化查询 | 1m/5m/1d K 线聚合、热点统计 | 5~30 分钟 | 降低明细表扫描 |
| L4 ClickHouse | 大报表、离线分析、特征回溯 | 不设 TTL，由分区管理 | OLAP |

Redis Streams 适合作为实时事件总线，因为它是 append-only log，并支持 consumer groups；Timescale 的 hypertables 适合时间序列分区与实时分析；ClickHouse 适合海量 OLAP 且具备列式存储与 RBAC。citeturn24view1turn24view2turn24view3

容错上，建议实现三类降级：其一，主行情源失败时，前端继续显示最近缓存快照，并打“延迟/已缓存”标记；其二，推荐模型失败时，自动回退到纯规则基线；其三，消息面或图谱面更新失败时，推荐榜仍可输出技术面 + 基本面的子集得分。现有仓库里 `WsHandler` 的最新报价缓存与新连接时回放 snapshot，是一个很值得保留的降级思路。fileciteturn17file0L3-L3

## 数据采集与 ETL

数据采集层的关键目标不是“拿到数据”，而是 **让数据带着时间语义、来源语义、可回溯语义进入模型**。对于荐股产品而言，这一点比单纯展示行情更重要，因为任何未来函数、重复事件、公告时间错位，都会直接污染回测和线上推荐。

```mermaid
flowchart TD
    A[实时行情 QOS] --> L[Landing 原始落地]
    B[财报与参考数据 Tushare] --> L
    C[公告与企业图谱 CNINFO/SSE] --> L
    D[补数与研发 AKShare] --> L

    L --> V[字段校验]
    V --> U[统一代码与时区]
    U --> X[去重与事件哈希]
    X --> G[分钟线/日线聚合]
    G --> ODS[ODS 原始层]
    X --> DWD[DWD 标准层]
    ODS --> PIT[PIT 快照层]
    DWD --> PIT
    PIT --> F[Feature Store]
    F --> R[在线推荐]
    F --> T[离线训练/回测]
```

### 实时行情接入方案

第一阶段建议 **继续以 QOS 为主行情源**，因为仓库已经实现 `fetchQuote`、`fetchHistoryKline`、订阅/取消订阅、心跳与重连，且路由层也已经暴露了 `/api/quote/batch` 和 `/api/kline/:symbol` 这两个最关键的原型接口。QOS 官方文档给出了 A 股市场代码 `SH`、`SZ`，A 股交易时段 `9:30-11:30` 与 `13:00-15:00`，并要求 WebSocket 每 10-30 秒心跳一次；当前仓库的 `qos-client.js` 正好每 15 秒发一次心跳，属于合规区间。fileciteturn16file0L3-L3 fileciteturn23file0L3-L3 fileciteturn24file0L3-L3 citeturn27view0turn28view2

但是不要把 QOS 直接当作“唯一历史回溯源”。原因有两点。第一，QOS 历史 K 线请求文档明确写了默认可请求最近约 **1000 根** K 线，更多历史需要单独联系；第二，QOS 更偏实时和准实时访问，而财报、ST、停复牌、股东结构、资金流等推荐系统必需的“结构化辅助特征”并不在当前仓库接入范围内。因此建议：**QOS 做盘中与近期 K 线；Tushare/AKShare 做回溯与辅助数据；CNINFO/SSE 做公告与官方披露真值源。**citeturn28view1turn25view0turn25view1turn26view0turn6view2turn11view1

### 行情频率、去重、补全与历史回溯

| 数据对象 | 原始频率 | 存储主粒度 | 去重键 | 补全策略 |
|---|---|---|---|---|
| 实时快照 | tick/快照流 | quote_tick | `source + symbol + ts + price + volume` | 不做伪造，仅缓存 |
| 1 分钟线 | 每分钟收盘聚合 | bar_1m | `symbol + interval + bar_ts + source` | 允许 `is_synthetic=1` 的特征层补齐 |
| 5/15/30 分钟线 | 由 1m 聚合 | bar_5m/15m/30m | 同上 | 由离线聚合生成 |
| 日线/周线/月线 | 盘后或历史拉取 | bar_1d/1w/1M | 同上 | 用主源优先级覆盖 |
| 财报/公告 | 事件驱动 | event tables | `source_doc_id` 或 `dedup_hash` | 不覆盖原始文档，只 upsert 结构化结果 |

推荐把所有行情事件先写入 ODS，再做标准化与聚合。分钟线构建要明确处理上午、下午两个交易时段，午休不得补线；日线则以交易日收盘后生成。盘中推荐调度可以按 A 股交易时间设计为：**09:35、10:30、11:25、13:30、14:30、14:55** 六个短线评分点，盘后 15:10 再做一轮 EOD 评分。A 股交易时段的时间窗可以直接采用 QOS 文档定义。citeturn27view0

### 财报、公告与 PIT 快照

财务和公告数据最容易产生未来函数。Tushare 文档列出了利润表、资产负债表、现金流量表、财务指标、业绩预告、业绩快报和 **财报披露日期表**；Qlib 官方 README 也明确提到其支持 **Point-in-Time database**。因此，建议所有基本面特征都维护 `report_period`、`disclosure_date`、`available_at` 三个时间字段，训练与回测一律只允许使用 `available_at <= 预测时点` 的数据。citeturn25view1turn23view2turn23view1

一种可执行的 ETL 规则是：

```text
if feature.source in (financial_report, earnings_preview, audit_opinion):
    feature.available_at = disclosure_date + ingestion_delay
else:
    feature.available_at = publish_at
训练/回测特征集过滤条件：
    available_at <= trade_dt 15:00:00 Asia/Shanghai
```

### 行业上下游关系抓取策略

“行业上下游”不建议一开始就做成纯爬虫。更稳妥的分层方案如下：

| 层级 | 数据来源 | 关系类型 | 可靠性 |
|---|---|---|---|
| 官方结构层 | CNINFO 企业图谱、F10、公司要览、主营业务构成 | 控股、参股、管理层、主营业务、关联公司 | 高 |
| 市场结构层 | Tushare 行业/概念/股东/机构数据 | 同行业、概念共现、股东共现 | 中高 |
| 文本抽取层 | 公告/新闻 NLP 抽取 | 供应商、客户、签约、项目依赖、订单传导 | 中 |
| 人工校正层 | 研究员后台维护 | 核心产业链边 | 最高 |

CNINFO 首页明确提供 **个股 F10、公司要览、数据 API、企业图谱** 等入口，并说明其是法定披露平台；Tushare 文档则覆盖主营业务构成、前十大股东、股东增减持、行业概念、技术面和参考数据；这两类数据非常适合搭建 A 股的第一版关系图谱。citeturn3view1turn6view2turn25view1turn25view3

建议图谱边类型至少包括：

- `same_industry`
- `same_concept`
- `supplier_of`
- `customer_of`
- `shareholder_link`
- `control_link`
- `co_announcement`
- `co_research`

每条边有 `weight`、`confidence`、`source_type`、`evidence_uri`、`valid_from`、`valid_to` 五类元数据，便于图模型传播与解释回显。

### 数据质量校验规则

| 规则类别 | 示例规则 | 处理动作 |
|---|---|---|
| 行情结构 | `low <= min(open, close)` 且 `high >= max(open, close)` | 不满足则标红并进入隔离表 |
| 成交字段 | `volume >= 0`、`turnover >= 0` | 无效值丢弃 |
| 时间合法性 | bar 不得落在非交易时段；公告时间不得为空 | 进入待校验队列 |
| 去重 | 同源同键重复事件只保留最新版本 | 更新 `version` |
| 源间对账 | 主源与备源同一 bar 收盘价偏差超过阈值 | 标记 `quality_flag` |
| PIT 防泄漏 | 特征可用时间必须早于预测时间 | 回测直接 fail fast |
| 文本质量 | 标题/正文为空、长度过短、乱码 | 丢弃或重抓 |
| 图谱质量 | 边无证据 URI 或有效期异常 | 降低 `confidence` 或不入库 |

巨潮资讯在官网声明中明确说其是法定披露平台，但同时 **不担保信息绝对准确和完整**；这意味着研发上既要把官方公告作为真值源，也必须做 **字段级校验、源间对账和证据留存**，不能把任一单源结果直接喂给模型。citeturn6view2

## 模型与推荐策略

当前仓库的买卖分析已经给出了非常清晰的规则基线：最近 100 根日 K，计算 MA、RSI、MACD、量价信号，然后输出买入指数与卖出指数。这个基线不应被抛弃，而应当升级为 **Baseline Model + Explanation Engine**。换言之，新系统不该从第一天就完全依赖黑箱模型，而应当让“规则分 + 机器学习分 + 图谱分 + 风险扣分”共同组成最终评分。fileciteturn29file0L3-L3 fileciteturn30file0L3-L3

### 候选模型与指标体系

| 维度 | 候选方法 | 适合场景 | 上线建议 |
|---|---|---|---|
| 技术面基线 | MA、RSI、MACD、背离、量价突破 | 冷启动、解释、基础筛选 | **立即沿用仓库规则并服务端化** |
| 表格因子模型 | LightGBM / LambdaRank | 融合技术面、基本面、事件特征 | **MVP 主模型** |
| 多时序模型 | TFT、ALSTM、Transformer | 短中期多步预测 | 作为增强模型 |
| 多模式市场 | TRA | 市场风格切换、模式分流 | 用作短线/波段增强 |
| 消息/NLP | BERT、FinBERT 风格金融情绪分类 | 公告、新闻、研报摘要、事件抽取 | **消息面主模型** |
| 图网络 | GAT、THGNN | 行业/概念/产业链影响传播 | P1 引入 |
| 风险模型 | 波动率、流动性、停牌/ST/财务异常过滤 | 降低极端回撤 | **必须上线** |

外部依据有三类：其一，Qlib 官方 README 与论文都把自己定位为覆盖数据处理、训练、回测、风险建模、组合优化和执行的量化平台，并在 model zoo 中列出 LightGBM、GAT、TFT、Transformer 等；其二，TRA 原论文及 Qlib 示例都显示它适合“多交易模式”建模；其三，BERT、FinBERT、GAT、TFT、THGNN 等论文分别对应文本理解、金融情绪、图传播和多时序建模，是构建“技术 + 基本 + 消息 + 关系”融合模型的合理候选。citeturn4academia1turn23view1turn23view3turn4academia0turn8academia0turn7academia1turn7academia3turn8academia1turn29academia2

#### 建议的特征集合

| 特征簇 | 示例 |
|---|---|
| 技术面 | 收益率、MA 距离、MACD 柱、RSI、ATR、量比、振幅、缺口 |
| 基本面 | 营收增速、净利增速、ROE、现金流、毛利率、负债率、估值分位 |
| 事件面 | 公告情绪、业绩预告强弱、重大合同、回购、股东增减持 |
| 关系面 | 行业热度、供应链事件传播得分、同概念联动强度 |
| 风险面 | 波动率、换手率、停牌/ST、限售解禁、极端异动、流动性分层 |

### 训练与在线推理流程

```mermaid
flowchart LR
    Raw[行情/财报/新闻/图谱] --> FE[特征工程]
    FE --> FS[(Feature Store)]
    FS --> Base[规则基线]
    FS --> Ranker[LightGBM 排序模型]
    FS --> NLP[消息面模型]
    FS --> Graph[图传播模型]
    Base --> Fusion[融合层]
    Ranker --> Fusion
    NLP --> Fusion
    Graph --> Fusion
    Fusion --> Risk[风险控制与仓位建议]
    Risk --> Score[推荐记录]
    Score --> API[Recommendation API]
    Score --> Push[告警与推送]
```

建议的训练分层如下：

| 模型层 | 标签 | 更新频率 | 备注 |
|---|---|---|---|
| 规则基线 | 规则命中与 N 日收益关系 | 无需训练 | 解释器 |
| 排序主模型 | `future_excess_return_5d`、`future_excess_return_20d` | 每日或每周 | 主推荐分 |
| 消息模型 | 正/负/中性，事件类别 | 每周/每月 | 公告/新闻事件触发 |
| 图模型 | 邻接传播后的超额收益概率 | 每周 | 行业链路增强 |
| 元融合层 | 多模型 stack / 加权重排 | 每日 | 上线分数 |

### 评估指标与回测框架

Qlib 官方文档与 README 明确展示了其自动工作流 `qrun`、IC、月度 IC、回测收益和组合分析；Backtrader 官方则强调它专注于让开发者把精力放在策略、指标和分析器而非基础设施上。因此建议 **Qlib 做主回测与研究流水线，Backtrader 做单策略、订单边界和回归测试**。citeturn23view1turn30view0

| 层次 | 指标 |
|---|---|
| 预测层 | IC、RankIC、Precision@K、Recall@K、NDCG@K、AUC |
| 组合层 | 年化收益、超额收益、最大回撤、Sharpe、Sortino、Calmar、换手率 |
| 交易层 | 滑点后收益、成交率、信号延迟、告警触达率 |
| 业务层 | 推荐点击率、付费转化率、留存、用户对解释的反馈分 |

### 推荐融合规则、阈值与调度

考虑目标市场是中国 A 股，MVP 不建议做真正的“做空推荐”产品交互，而应当做：

- **买入**
- **观察**
- **减仓**
- **清仓/高风险提示**

这样既贴近普通用户路径，也能直接继承仓库原有的“卖出分析”心智。fileciteturn8file0L3-L3

建议的融合公式如下：

```text
short_score = 0.40 * technical + 0.20 * news + 0.15 * graph + 0.15 * flow + 0.10 * fundamentals - risk_penalty
mid_score   = 0.25 * technical + 0.35 * fundamentals + 0.20 * news + 0.20 * graph - risk_penalty
long_score  = 0.15 * technical + 0.50 * fundamentals + 0.10 * news + 0.25 * graph - risk_penalty
```

建议阈值：

| 时窗 | 买入 | 观察 | 减仓 | 清仓/高风险 |
|---|---|---|---|---|
| 短线 | `score >= 0.72` | `0.58~0.72` | `0.35~0.58` | `< 0.35` |
| 波段/中线 | `score >= 0.68` | `0.55~0.68` | `0.40~0.55` | `< 0.40` |
| 长线 | `score >= 0.65` | `0.52~0.65` | `0.38~0.52` | `< 0.38` |

风控建议：

| 项 | 规则 |
|---|---|
| 股票池过滤 | 剔除 ST、停牌、极低流动性、财务高风险标记股票 |
| 仓位建议 | 用风险预算法，单票默认 2%~8%，行业聚合不超过 25% |
| 止损 | 短线 5%~7%，中线 8%~10%，长线以关键均线/财报逻辑失效为主 |
| 止盈 | 首目标 12%~15%，超过后改移动止盈 |
| 审核机制 | 当消息面与技术面冲突时，优先降杠杆并展示“分歧状态” |

其中股票池过滤可以直接利用 Tushare 中的 **ST 列表、停复牌信息、涨跌停价格、技术面因子与参考数据**。citeturn25view0turn25view3

## 数据库、API 与前端

数据库设计建议采用 **分层存储而不是单库通吃**。核心原则是：**用户数据和在线查询走 PostgreSQL；时间序列走 TimescaleDB 扩展；高吞吐实时事件走 Redis Streams；大报表与离线分析走 ClickHouse；原始文档落对象存储。** 这条路线既能覆盖用户态 OLTP，又能满足时间序列与 OLAP。citeturn24view1turn24view2turn24view3

### 存储方案比较

| 方案 | 优点 | 缺点 | 建议用途 |
|---|---|---|---|
| PostgreSQL | 事务强、生态成熟、适合用户与业务表 | 时间序列明细膨胀快 | 用户、权限、持仓、推荐记录 |
| PostgreSQL + Timescale | 时间序列分区、连续聚合、接近实时分析 | 仍不适合超大 OLAP 报表 | K 线、分钟线、行情特征主库 |
| ClickHouse | 列式 OLAP、宽表分析、高压缩 | 事务不如 PG，写入语义不同 | 回测报表、特征快照、行为日志 |
| Redis Streams | 低延迟、append-only、消费组 | 不适合长期归档 | 实时总线、缓存、告警 fanout |
| 对象存储 | 成本低、适合原文/PDF/HTML | 查询能力弱 | 公告原文、新闻正文、模型文件 |

推荐落地组合：**PG/Timescale + Redis + Object Storage 为 MVP 标配；当日报、回测和行为分析量级上来后，再增加 ClickHouse。**

### 关键实体关系

```mermaid
erDiagram
    USERS ||--o{ USER_POSITIONS : owns
    USERS ||--o{ WATCHLIST_ITEMS : follows
    USERS ||--o{ ALERT_RULES : creates
    USERS ||--o{ RECOMMENDATION_RECORDS : receives

    SYMBOLS ||--o{ MARKET_BARS : has
    SYMBOLS ||--o{ FINANCIAL_REPORTS : publishes
    SYMBOLS ||--o{ NEWS_ARTICLES : related_to
    SYMBOLS ||--o{ INDUSTRY_GRAPH_EDGES : source
    SYMBOLS ||--o{ INDUSTRY_GRAPH_EDGES : target
    SYMBOLS ||--o{ RECOMMENDATION_RECORDS : targets

    MODEL_VERSIONS ||--o{ RECOMMENDATION_RECORDS : generates

    USERS {
      bigint id
      text username
      text role
      text tier
      timestamptz created_at
    }

    SYMBOLS {
      text symbol
      text market
      text name
      text industry_lv1
      text industry_lv2
    }

    MARKET_BARS {
      text symbol
      text interval
      timestamptz bar_ts
      numeric open
      numeric high
      numeric low
      numeric close
      bigint volume
      numeric turnover
      text source
    }

    FINANCIAL_REPORTS {
      bigserial id
      text symbol
      date report_period
      date disclosure_date
      numeric revenue
      numeric net_profit
      numeric roe
      numeric gross_margin
    }

    NEWS_ARTICLES {
      bigserial id
      text symbol
      text source
      timestamptz publish_at
      text event_type
      numeric sentiment_score
      text body_uri
    }

    INDUSTRY_GRAPH_EDGES {
      bigserial id
      text src_symbol
      text dst_symbol
      text edge_type
      numeric weight
      numeric confidence
      text evidence_uri
    }

    USER_POSITIONS {
      bigserial id
      bigint user_id
      text symbol
      numeric shares
      numeric avg_cost
      date buy_date
    }

    RECOMMENDATION_RECORDS {
      bigserial id
      bigint user_id
      text symbol
      text horizon
      numeric score
      text action
      numeric target_weight
      numeric stop_loss
      numeric take_profit
      jsonb reason_json
      text model_version
    }
```

### 表结构建议

| 表名 | 关键字段 | 索引建议 |
|---|---|---|
| `market_bars` | `symbol, interval, bar_ts, ohlcv, turnover, source, quality_flag` | `(symbol, interval, bar_ts desc)` |
| `financial_reports` | `symbol, report_period, disclosure_date, revenue, net_profit, roe...` | `(symbol, disclosure_date desc)` |
| `news_articles` | `symbol, source, publish_at, title, event_type, sentiment_score, dedup_hash` | `(symbol, publish_at desc)`、`(dedup_hash)` |
| `industry_graph_edges` | `src_symbol, dst_symbol, edge_type, weight, confidence, evidence_uri` | `(src_symbol)`、`(dst_symbol)` |
| `user_positions` | `user_id, symbol, shares, avg_cost, buy_date` | `(user_id, symbol)` |
| `recommendation_records` | `user_id, symbol, horizon, score, action, reason_json, model_version` | `(user_id, created_at desc)`、`(symbol, created_at desc)` |

### 代表性 DDL 示例

```sql
CREATE TABLE market_bars (
    symbol          varchar(16)   NOT NULL,
    interval        varchar(8)    NOT NULL,
    bar_ts          timestamptz   NOT NULL,
    open            numeric(18,4) NOT NULL,
    high            numeric(18,4) NOT NULL,
    low             numeric(18,4) NOT NULL,
    close           numeric(18,4) NOT NULL,
    volume          bigint        NOT NULL DEFAULT 0,
    turnover        numeric(24,4) NOT NULL DEFAULT 0,
    adj_type        smallint      NOT NULL DEFAULT 0,
    source          varchar(32)   NOT NULL,
    quality_flag    smallint      NOT NULL DEFAULT 0,
    version         integer       NOT NULL DEFAULT 1,
    created_at      timestamptz   NOT NULL DEFAULT now(),
    PRIMARY KEY (symbol, interval, bar_ts, source)
);

CREATE INDEX idx_market_bars_symbol_interval_ts
ON market_bars(symbol, interval, bar_ts DESC);
```

```sql
CREATE TABLE recommendation_records (
    id              bigserial PRIMARY KEY,
    user_id         bigint,
    symbol          varchar(16)   NOT NULL,
    horizon         varchar(16)   NOT NULL,
    score           numeric(8,4)  NOT NULL,
    confidence      numeric(8,4)  NOT NULL,
    action          varchar(16)   NOT NULL,
    target_weight   numeric(8,4),
    stop_loss       numeric(18,4),
    take_profit     numeric(18,4),
    reason_json     jsonb         NOT NULL,
    model_version   varchar(64)   NOT NULL,
    feature_version varchar(64)   NOT NULL,
    created_at      timestamptz   NOT NULL DEFAULT now()
);

CREATE INDEX idx_reco_user_created
ON recommendation_records(user_id, created_at DESC);

CREATE INDEX idx_reco_symbol_created
ON recommendation_records(symbol, created_at DESC);
```

### 关键接口示例

#### 推荐榜接口

```http
GET /api/v1/recommendations?horizon=short&market=CN-A&limit=20
Authorization: Bearer <token>
X-Request-Id: <uuid>
```

```json
{
  "as_of": "2026-05-17T14:55:00+08:00",
  "horizon": "short",
  "market": "CN-A",
  "items": [
    {
      "symbol": "SH:600519",
      "name": "贵州茅台",
      "action": "BUY",
      "score": 0.7812,
      "confidence": 0.7140,
      "factors": {
        "technical": 0.83,
        "fundamental": 0.76,
        "news": 0.61,
        "graph": 0.52,
        "risk_penalty": 0.18
      },
      "explanations": [
        "MA5 上穿 MA20，短线趋势增强",
        "最新披露财务质量得分位于行业前 10%",
        "近 3 日公告/新闻情绪偏正面"
      ],
      "risk_control": {
        "target_weight": 0.05,
        "stop_loss": 1460.00,
        "take_profit": 1680.00
      },
      "model_version": "ranker_lgbm_v3.2.1"
    }
  ]
}
```

#### 个股推荐解释接口

```http
GET /api/v1/stocks/SH:600519/recommendation?horizon=mid
Authorization: Bearer <token>
```

#### 告警创建接口

```http
POST /api/v1/alerts
Content-Type: application/json
Authorization: Bearer <token>
```

```json
{
  "symbol": "SH:600519",
  "rule_type": "recommendation_score",
  "operator": ">=",
  "value": 0.75,
  "channel": ["site", "email"],
  "horizon": "short"
}
```

#### 内部数据事件接口

```json
{
  "stream": "reco.score.ready",
  "event_id": "01JX....",
  "symbol": "SH:600519",
  "as_of": "2026-05-17T14:55:00+08:00",
  "payload": {
    "score": 0.7812,
    "action": "BUY",
    "model_version": "ranker_lgbm_v3.2.1"
  }
}
```

### 前端页面线框与功能清单

当前仓库首页以“自选股/看盘”为中心；新产品建议改为“推荐中心优先”，但保留原仓库的自选、持仓、预警与 K 线交互。现有仓库已经具备 watchlist、kline、holdings、alerts、analysis、login、admin 页面/模块，因此信息架构最适合做“**在当前骨架上换首页、补鉴权、补推荐页**”。fileciteturn25file0L3-L3 fileciteturn31file0L3-L3 fileciteturn34file0L3-L3 fileciteturn35file0L3-L3

```text
┌──────────────────────────────────────────────────────────────┐
│ 顶部导航：推荐中心 | 选股器 | 自选 | 持仓 | 告警 | 订阅 | 管理 │
├──────────────────────────────────────────────────────────────┤
│ 左栏：市场/行业/市值/时间窗/风险等级/是否有财报/是否有公告     │
├───────────────────────┬──────────────────────────────────────┤
│ 推荐榜                 │ 个股解释面板                         │
│ - 排名                 │ - 综合分 / 动作 / 置信度             │
│ - 代码/名称            │ - 技术面/基本面/消息面/图谱分解       │
│ - 评分                 │ - 最新公告/新闻摘要                   │
│ - 今日变化             │ - K线小图 + 关键支撑阻力              │
│ - 风险标签             │ - 仓位建议 / 止损 / 止盈              │
├───────────────────────┴──────────────────────────────────────┤
│ 底栏：最近告警 | 模型版本 | 数据延迟 | 免责声明               │
└──────────────────────────────────────────────────────────────┘
```

建议页面清单：

| 页面 | 作用 |
|---|---|
| 推荐中心 | 推荐榜、筛选、排序、解释入口 |
| 个股详情页 | 行情、K 线、财报、新闻、图谱、推荐历史 |
| 自选页 | 用户手动关注股票，与推荐结果联动 |
| 持仓页 | 成本、浮盈亏、组合风险、推荐与持仓冲突提示 |
| 告警页 | 价格/评分/事件告警规则与记录 |
| 订阅页 | 方案、权益、配额、发票 |
| 管理台 | 数据源状态、模型发布、任务与邀请码/运营工具 |

## 运维、安全、合规与交付计划

### 运维与安全

当前仓库尚未真正完成权限体系闭环，因此生产版必须先补 **Auth + RBAC + 审计**。建议角色最少包括：`anonymous`、`free_user`、`pro_user`、`admin`、`analyst`。鉴权建议采用 **JWT Access Token + Refresh Token**；WebSocket 不再像当前前端那样仅把 token 放在 query string，而应在握手阶段校验签名并把用户权限注入连接上下文。现有前端虽然已经有 token 存取和 admin 可见性逻辑，但后端没有配套挂载，必须在真正商业化前补齐。fileciteturn26file0L3-L3 fileciteturn27file0L3-L3 fileciteturn31file0L3-L3 fileciteturn35file0L3-L3 fileciteturn36file0L3-L3

建议的安全与运维基线如下：

| 维度 | 建议 |
|---|---|
| 身份认证 | JWT + Refresh Token，管理端强制二次验证 |
| 权限控制 | RBAC，接口与页面双重校验 |
| 数据加密 | TLS、数据库磁盘加密、敏感字段列级加密 |
| 速率限制 | 网关层按用户等级限流；匿名最严，管理员白名单 |
| 审计日志 | 登录、订阅变更、推荐查看、模型切换、数据修订全留痕 |
| 监控 | API 延迟、QOS 延迟、ETL 成功率、推荐生成时延、推送成功率 |
| 回滚 | 模型版本开关、特征版本冻结、数据库迁移回滚脚本 |
| 灰度 | 推荐接口支持 champion/challenger 双版本对照 |

### 合规注意事项

这里最重要的判断不是某一条具体法条，而是 **产品边界管理**。因为你要做的是“以股票推荐为核心的网站”，页面里又会出现推荐、仓位、止损止盈，因此必须把法务评审前置，逐项判断是否触及投资顾问/投资咨询/研究服务/信息服务边界。本文不给出法律结论，但从工程和产品流程上必须预埋以下控制点：

| 合规点 | 必须做什么 |
|---|---|
| 数据授权 | 明确每个源的采购/使用/展示/再分发权利范围 |
| 官方披露优先 | 财报、公告、重大事项优先引用官方披露源 |
| 风险揭示 | 首页、推荐卡片、个股页都要有风险揭示与免责声明 |
| 留痕可回放 | 每条推荐必须能追溯模型版本、特征版本、源数据快照 |
| 用户隐私 | 最小化采集、订阅与支付数据隔离、导出与删除机制 |
| 内容治理 | AI 摘要和事件标签必须保留源链接与人工复核接口 |
| 投诉处理 | 提供纠错、申诉、撤稿与风险反馈机制 |

CNINFO 官网明确说明它是 **深交所法定信息披露平台**，同时也明确声明不保证全部证券市场信息绝对准确和完整；SSE 官网则显式提供 **法律声明** 与 **个人信息保护告知书** 入口；而 QOS、Tushare、AKShare 都是“服务/平台/文档”性质的数据接入入口，这意味着商业使用前必须把授权、展示规则、缓存策略、再分发边界都写进内部合规模板。citeturn6view2turn11view1turn3view0turn25view2turn26view3

### 开发计划与交付物

建议按 **十二周左右** 切分为五个里程碑。理由是：仓库的实时行情和前端骨架已经存在，真正耗时的部分不是 UI，而是 **数据标准化、PIT、模型与权限体系**。

| 里程碑 | 周期 | 关键任务 | 交付物 |
|---|---|---|---|
| 基线重构 | 第 1~2 周 | 抽象 QOS Adapter、替换 JSON 存储、补 Auth 骨架 | 新项目骨架、PG/Redis 接入、登录闭环 |
| 数据平台 | 第 3~5 周 | ETL、行情聚合、公告/财报/图谱落库、质量规则 | ODS/DWD、采集任务、数据质量看板 |
| 推荐引擎 | 第 6~8 周 | 服务端规则基线、LightGBM 排序、消息模型、回测接入 | 推荐 API、回测报告、模型注册 |
| 前端升级 | 第 9~10 周 | 推荐中心、个股解释页、订阅页、告警中心 | Web 前台与管理台升级版 |
| 上线准备 | 第 11~12 周 | 灰度、压测、监控、合规文案、值班手册 | 发布包、SOP、验收报告 |

### 测试用例与验收标准

| 维度 | 测试点 | 验收标准 |
|---|---|---|
| 行情链路 | QOS 断线重连、心跳、批量订阅 | 断线后自动恢复；盘中可稳定推送 |
| ETL | 去重、补全、PIT、防未来函数 | 回测与线上数据口径一致 |
| 存储 | 多用户隔离、事务一致性 | 不同用户互不可见持仓/自选/告警 |
| 推荐 | 规则基线可复现、模型输出可解释 | 每条推荐有因子拆解与模型版本 |
| 告警 | 价格/评分/事件触发 | 去重逻辑有效，触达率达标 |
| 权限 | 匿名/免费/付费/管理员 | 页面和接口权限一致 |
| 性能 | 推荐榜接口、个股页接口 | 热缓存接口延迟满足站点目标 |
| 可运维性 | 作业失败、源延迟、模型切换 | 告警、回滚、状态页可用 |

### 与 gynnash/StockAI 的集成点

最有价值的集成策略不是“照搬整个仓库”，而是 **按模块映射**：

| 现有文件 | 当前作用 | 新系统中的目标位置 | 处理建议 |
|---|---|---|---|
| `server/qos-client.js` | QOS 行情适配 | `collector/market/qos_adapter` | 保留协议语义，重构成独立服务 |
| `server/ws-handler.js` | 浏览器行情推送 | `realtime/ws_hub` | 保留 snapshot 回放思想，补鉴权/topic |
| `server/routes/quote.js` | 快照查询 | `market-service` | 版本化并多用户化 |
| `server/routes/kline.js` | K 线查询 | `market-service` | 接入缓存与统一聚合 |
| `server/storage.js` | JSON 存储 | `repositories/*` | 整体替换 |
| `public/js/indicators.js` | 技术因子与规则 | `factor-lib` | 保留为基线和解释器，还要做 Python 对齐 |
| `public/js/analysis.js` | 买卖分析 UI | `recommendation-ui` + `reco-service` | UI 继续保留，评分逻辑迁后端 |
| `public/js/watchlist.js` | 自选与实时报价 UI | `portfolio-ui` | 基本保留 |
| `public/js/auth.js`、`login.html`、`admin.html`、`admin.js` | 权限意图 | `auth-service` + `admin-ui` | 后端补全，否则先隐藏 |

映射依据来自仓库的入口、路由、分析、鉴权与管理端文件。fileciteturn14file0L3-L3 fileciteturn16file0L3-L3 fileciteturn17file0L3-L3 fileciteturn23file0L3-L3 fileciteturn24file0L3-L3 fileciteturn19file0L3-L3 fileciteturn30file0L3-L3 fileciteturn29file0L3-L3 fileciteturn27file0L3-L3 fileciteturn34file0L3-L3 fileciteturn35file0L3-L3 fileciteturn36file0L3-L3

### 示例调用与部署建议

如果按“保留 Node + 增加 Python 量化服务”的路线推进，推荐的内部调用方式如下：

```text
浏览器 -> Node BFF
Node BFF -> Recommendation Service (Python/FastAPI)
Node BFF -> Market Service / Realtime Hub
Recommendation Service -> Feature Store / Model Registry
Collectors -> Redis Streams -> ETL Workers -> PG/Timescale/CH
```

一个简化的部署骨架可以是：

```yaml
services:
  gateway:
  bff-node:
  collector-qos:
  etl-worker:
  reco-fastapi:
  postgres:
  redis:
  clickhouse:
  object-storage:
```

最后给出一个直接可开发的迁移原则：

```text
先替换存储和权限，再把分析服务端化，再补消息面/财报/图谱，
最后才做模型增强和付费运营。
```

这是因为仓库现有价值最大的部分，正是 **QOS 接入、实时报价推送、自选/持仓/告警 UI、以及规则型技术分析逻辑**；这些都不需要重写，只需要被“放到正确的位置”。