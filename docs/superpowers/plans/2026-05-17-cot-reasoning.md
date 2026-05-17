# CoT + Self-Verification Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Upgrade AI stock analysis from single-pass output to Chain-of-Thought reasoning with self-verification, producing more precise and explainable recommendations.

**Architecture:** Rewrite the system prompt in StockAnalyst to enforce a 3-step CoT process (independent dimension analysis → self-critique → revised synthesis). Extend the output struct with ReasoningTrace for evidence transparency. Frontend displays the reasoning chain in a collapsible section.

**Tech Stack:** Go struct changes, prompt engineering, vanilla JS DOM manipulation, CSS

---

### Task 1: Rewrite prompt + extend output struct + bump max_tokens

**Files:**
- Modify: `internal/advisor/stock_analyst.go`

- [ ] **Step 1: Replace the stockAnalysisPrompt constant**

Read `internal/advisor/stock_analyst.go`. Find `const stockAnalysisPrompt`. Replace the entire constant definition (from the backtick to the closing backtick) with:

```go
const stockAnalysisPrompt = `你是一位资深A股量化分析师。请按照以下三步思维链进行严格分析，每一步都必须给出具体的数据支撑。

## 步骤1：独立维度分析

### 技术面分析
从技术面数据JSON中提取具体数值作为证据：
- 均线关系：当前价格与MA5/MA20的位置关系，排列形态（多头/空头/交叉）
- 动能指标：RSI数值及所处区间（超买>70 / 超卖<30 / 中性）
- 买卖信号：已触发的买入/卖出信号列表
- 综合技术面评分（0-1）

### 基本面分析
从基本面数据JSON中提取具体数值作为证据：
- 盈利能力：ROE、毛利率、净利增速的具体数值及行业对比判断
- 估值水平：PE_TTM、PB_LF、PS_TTM的具体数值及估值高低判断
- 成长性：营收增速、利润增速的数值及趋势判断
- 偿债能力：负债率、流动比率
- 综合基本面评分（0-1）

### 消息面分析
结合训练数据中的知识判断：
- 近期是否有重大公告或事件
- 行业政策面是利好还是利空
- 市场情绪偏向
- 综合消息面评分（0-1，如果信息不足则取0.5中性）

## 步骤2：自我质疑与交叉验证

必须回答以下问题：
1. 技术面和基本面给出的信号是否一致？如果不一致，哪个维度更可信？为什么？
2. 是否存在被忽略的反向证据？（例如：技术面看多但RSI已经超买；基本面优质但估值偏高）
3. 当前分析中最薄弱的环节是什么？这如何影响置信度？
4. 如果我的判断是错的，最可能的错误原因是什么？
5. 基于以上质疑，是否需要上调或下调任何维度的评分？

## 步骤3：修正后综合输出

综合步骤1的证据和步骤2的质疑修正，给出最终判断。

## 输出JSON格式（不要markdown代码块，只输出纯JSON）
{
  "action": "BUY",
  "score": 0.78,
  "confidence": 0.71,
  "technicalScore": 0.82,
  "fundamentalScore": 0.75,
  "newsScore": 0.65,
  "summary": "一句话给出最终判断和核心理由",
  "technicalAnalysis": "技术面分析结论(50-80字)",
  "fundamentalAnalysis": "基本面分析结论(50-80字)",
  "newsAnalysis": "消息面分析结论(50-80字)",
  "riskWarnings": ["具体风险1", "具体风险2", "具体风险3"],
  "buyPrice": 1680.00,
  "stopLoss": 1580.00,
  "takeProfit": 1950.00,
  "reasoningTrace": {
    "technicalEvidence": ["均线证据1", "动能证据2"],
    "fundamentalEvidence": ["盈利能力证据1", "估值证据2"],
    "selfCritique": ["自我质疑1", "修正说明2"],
    "contradictions": ["发现的矛盾信号"],
    "keyDrivers": ["最终决策最关键的因素1", "因素2"]
  }
}

## 关键原则
- 每一步评分必须有数据支撑，禁止拍脑袋打分
- 步骤2的自我质疑必须真实，不能走过场
- 如果数据不足，在相应维度明确标注并降低该维度权重
- 置信度必须反映自我质疑中发现的问题
- reasoningTrace中的evidence必须引用数据中的具体数值

只输出JSON，不要其他内容。`
```

- [ ] **Step 2: Add ReasoningTrace struct**

Find the `AIAnalysisResult` struct. Add this new struct BEFORE it:

```go
// ReasoningTrace holds the step-by-step reasoning evidence.
type ReasoningTrace struct {
	TechnicalEvidence    []string `json:"technicalEvidence"`
	FundamentalEvidence  []string `json:"fundamentalEvidence"`
	SelfCritique         []string `json:"selfCritique"`
	Contradictions       []string `json:"contradictions"`
	KeyDrivers           []string `json:"keyDrivers"`
}
```

Add `ReasoningTrace *ReasoningTrace `json:"reasoningTrace,omitempty"`` field to `AIAnalysisResult` struct, after `TakeProfit`:

```go
	ReasoningTrace     *ReasoningTrace `json:"reasoningTrace,omitempty"`
```

- [ ] **Step 3: Bump max_tokens from 2000 to 4000**

Find the `ChatFull` call in the `Analyze` method. Change `2000` to `4000`:

```go
response, err := provider.ChatFull(messages, 4000, 0.3)
```

- [ ] **Step 4: Build to verify**

```bash
go build ./internal/advisor 2>&1
```

Expected: compiles cleanly.

- [ ] **Step 5: Build entire project**

```bash
go build ./... 2>&1
```

Expected: builds cleanly.

- [ ] **Step 6: Commit**

```bash
git add internal/advisor/stock_analyst.go
git commit -m "feat: add CoT 3-step reasoning prompt + ReasoningTrace struct + 4000 max_tokens"
```

---

### Task 2: Add reasoning trace display to frontend

**Files:**
- Modify: `web/js/ai-analysis.js`

- [ ] **Step 1: Read current ai-analysis.js to understand structure**

Read `web/js/ai-analysis.js`. The `_renderResult` method builds the HTML for the AI analysis panel.

- [ ] **Step 2: Add reasoning trace rendering**

In `_renderResult`, after the summary div but before the factors div, add the reasoning trace section. Insert this code after the line with `html += '<div class="ai-summary">' + ... + '</div>';`:

```javascript
    // Reasoning trace (collapsible)
    if (r.reasoningTrace) {
      html += '<div class="ai-reasoning">';
      html += '<div class="ai-reasoning-header" onclick="this.parentElement.classList.toggle(\'open\')">' +
        '<span>推理过程</span><span class="ai-reasoning-toggle">展开</span></div>';
      html += '<div class="ai-reasoning-body">';

      if (r.reasoningTrace.technicalEvidence && r.reasoningTrace.technicalEvidence.length > 0) {
        html += '<div class="ai-evidence-group">' +
          '<div class="ai-evidence-title technical">技术面证据</div>';
        for (const e of r.reasoningTrace.technicalEvidence) {
          html += '<div class="ai-evidence-item">' + escapeHtml(e) + '</div>';
        }
        html += '</div>';
      }

      if (r.reasoningTrace.fundamentalEvidence && r.reasoningTrace.fundamentalEvidence.length > 0) {
        html += '<div class="ai-evidence-group">' +
          '<div class="ai-evidence-title fundamental">基本面证据</div>';
        for (const e of r.reasoningTrace.fundamentalEvidence) {
          html += '<div class="ai-evidence-item">' + escapeHtml(e) + '</div>';
        }
        html += '</div>';
      }

      if (r.reasoningTrace.contradictions && r.reasoningTrace.contradictions.length > 0) {
        html += '<div class="ai-evidence-group">' +
          '<div class="ai-evidence-title contradiction">矛盾信号</div>';
        for (const e of r.reasoningTrace.contradictions) {
          html += '<div class="ai-evidence-item">' + escapeHtml(e) + '</div>';
        }
        html += '</div>';
      }

      if (r.reasoningTrace.selfCritique && r.reasoningTrace.selfCritique.length > 0) {
        html += '<div class="ai-evidence-group">' +
          '<div class="ai-evidence-title critique">自我质疑与修正</div>';
        for (const e of r.reasoningTrace.selfCritique) {
          html += '<div class="ai-evidence-item">' + escapeHtml(e) + '</div>';
        }
        html += '</div>';
      }

      if (r.reasoningTrace.keyDrivers && r.reasoningTrace.keyDrivers.length > 0) {
        html += '<div class="ai-evidence-group">' +
          '<div class="ai-evidence-title drivers">最终决策关键因素</div>';
        for (const e of r.reasoningTrace.keyDrivers) {
          html += '<div class="ai-evidence-item">' + escapeHtml(e) + '</div>';
        }
        html += '</div>';
      }

      html += '</div></div>';
    }
```

- [ ] **Step 3: Build backend to verify no breaking changes**

```bash
go build ./... 2>&1 && echo "BUILD OK"
```

Expected: BUILD OK.

- [ ] **Step 4: Commit**

```bash
git add web/js/ai-analysis.js
git commit -m "feat: add reasoning trace display with collapsible section"
```

---

### Task 3: Add reasoning trace CSS styles

**Files:**
- Modify: `web/css/style.css`

- [ ] **Step 1: Append reasoning trace styles**

Read `web/css/style.css`. Append at the end:

```css
/* Reasoning Trace */
.ai-reasoning { margin: 12px 0; border: 1px solid #30363d; border-radius: 6px; overflow: hidden; }
.ai-reasoning.open .ai-reasoning-body { display: block; }
.ai-reasoning.open .ai-reasoning-toggle { transform: rotate(180deg); }
.ai-reasoning-header { display: flex; justify-content: space-between; align-items: center; padding: 10px 14px; background: #21262d; cursor: pointer; font-size: 13px; font-weight: 500; user-select: none; }
.ai-reasoning-header:hover { background: #30363d; }
.ai-reasoning-toggle { font-size: 11px; color: #8b949e; transition: transform .2s; }
.ai-reasoning-body { display: none; padding: 12px 14px; }
.ai-evidence-group { margin-bottom: 10px; }
.ai-evidence-group:last-child { margin-bottom: 0; }
.ai-evidence-title { font-size: 12px; font-weight: 600; margin-bottom: 4px; padding: 2px 8px; border-radius: 3px; display: inline-block; }
.ai-evidence-title.technical { background: #1a2744; color: #58a6ff; }
.ai-evidence-title.fundamental { background: #1a3a2a; color: #3fb950; }
.ai-evidence-title.contradiction { background: #3a1a1a; color: #f85149; }
.ai-evidence-title.critique { background: #3a2a1a; color: #d29922; }
.ai-evidence-title.drivers { background: #2a1a3a; color: #bc8cff; }
.ai-evidence-item { padding: 3px 0 3px 12px; font-size: 12px; color: #c9d1d9; border-left: 2px solid #30363d; margin: 2px 0; line-height: 1.5; }
```

- [ ] **Step 2: Commit**

```bash
git add web/css/style.css
git commit -m "style: add reasoning trace collapsible section styles"
```

---

### Task 4: Final verification

- [ ] **Step 1: Full build + test + vet**

```bash
go build ./... 2>&1 && echo "BUILD OK" && go test ./... 2>&1 && echo "TESTS OK" && go vet ./... 2>&1 && echo "VET OK"
```

Expected: BUILD OK, TESTS OK, VET OK
