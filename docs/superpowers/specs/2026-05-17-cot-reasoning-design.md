# CoT + Self-Verification for AI Stock Analysis

**日期：** 2026-05-17
**目标：** 将 AI 分析从"单次黑箱输出"升级为"三步思维链+自我校验"，让推荐结果更精确、可解释。

---

## 模块1：Prompt 重新设计（CoT 三步法）

### 修改文件

`internal/advisor/stock_analyst.go`

### 新 Prompt 结构

```
步骤1：独立维度分析
  逐维度从数据中提取具体证据，量化打分，说清为什么

步骤2：自我质疑
  主动寻找分析弱点、矛盾信号、被忽略的反向证据

步骤3：修正后综合输出
  整合步骤1+2，输出包含完整推理链条的最终JSON
```

### 关键改进

- 先分后合：避免维度间互相污染，每个维度独立审视
- 强制质疑：AI 必须找出自己的推理弱点，降低过度自信
- 证据可见：每个评分都有具体数据支撑，消除"感觉分"

---

## 模块2：输出结构扩展

### 修改文件

`internal/advisor/stock_analyst.go` — AIAnalysisResult 新增 ReasoningTrace

```go
type ReasoningTrace struct {
    TechnicalEvidence   []string `json:"technicalEvidence"`
    FundamentalEvidence []string `json:"fundamentalEvidence"`
    SelfCritique        []string `json:"selfCritique"`
    Contradictions      []string `json:"contradictions"`
    KeyDrivers          []string `json:"keyDrivers"`
}
```

### 其他调整

- `max_tokens`: 2000 → 4000（给 CoT 推理留空间）
- `temperature`: 保持 0.3（需要一致性，不需要创造性）
- 缓存逻辑不变（4 小时 TTL）

---

## 模块3：前端推理展示

### 修改文件

`web/js/ai-analysis.js` — AI 分析面板新增"推理过程"折叠区

### 展示结构

```
AI 深度研判  （现有：综合评分+动作+三维打分+风险+买卖价）

┌─ 推理过程 [展开/折叠] ─────────────────────┐
│ 技术面证据：                                │
│   · MA5(1862) > MA20(1821), 多头排列       │
│   · MACD 金叉形成，动能转多                 │
│                                            │
│ 基本面证据：                                │
│   · ROE 28.6%，行业前3                     │
│   · PE_TTM 25x，估值合理                    │
│                                            │
│ 自我质疑：                                  │
│   · 技术面偏多但成交量未有效放大             │
│   · 缺少近期公告/新闻数据支撑消息面评分      │
│                                            │
│ 矛盾信号：                                  │
│   · RSI=72 接近超买 vs MA 多头排列          │
│                                            │
│ 最终决策关键因素：                           │
│   · 均线多头+MACD金叉权重最高               │
│   · ROE 质量支撑中线看多                    │
└────────────────────────────────────────────┘
```

### 交互

- 推理过程默认折叠，点击展开
- 证据项用不同颜色标注（技术面蓝、基本面绿、质疑黄、风险红）

---

## 涉及文件总结

| 文件 | 操作 | 变更内容 |
|------|------|---------|
| `internal/advisor/stock_analyst.go` | 修改 | Prompt 重写 + ReasoningTrace 新增 + max_tokens 4000 |
| `web/js/ai-analysis.js` | 修改 | 新增推理过程折叠展示 |
| `web/css/style.css` | 修改 | 推理过程区域样式 |
