class AIAnalysisComponent {
  constructor(api) {
    this.api = api;
    this.loading = false;
  }

  async analyze(symbol, name, price) {
    const detail = document.getElementById('recoDetail');
    if (!detail || this.loading) return;

    this.loading = true;
    detail.innerHTML = '<div class="ai-loading">' +
      '<div class="ai-loading-spinner"></div>' +
      '<div class="ai-loading-text">AI正在分析 ' + escapeHtml(name) + '...</div>' +
      '<div class="ai-loading-steps">' +
      '<div>拉取基本面数据...</div>' +
      '<div>计算技术指标...</div>' +
      '<div>生成综合研判...</div>' +
      '</div></div>';

    try {
      const result = await this.api.aiAnalyze(symbol, name, price);
      this._renderResult(result);
    } catch (err) {
      console.error('AI analysis error:', err);
      detail.innerHTML = '<div class="empty-state">AI分析失败: ' + escapeHtml(err.message) + '<br><small>请检查AI顾问配置(API Key/Model)</small></div>';
    }
    this.loading = false;
  }

  _renderResult(r) {
    const detail = document.getElementById('recoDetail');
    if (!detail) return;

    const actionClass = this._actionClass(r.action);
    const actionLabel = this._actionLabel(r.action);
    const scorePct = Math.round(r.score * 100);

    let html = '<div class="ai-result">';
    html += '<div class="ai-header">' +
      '<span class="ai-badge">AI 深度研判</span>' +
      '<span class="ai-model">gpt-5.5</span>' +
      '</div>';

    html += '<div class="ai-score-row">' +
      '<span class="reco-action-lg ' + actionClass + '">' + actionLabel + '</span>' +
      '<span class="ai-score-big">' + scorePct + '%</span>' +
      '<span class="ai-confidence">置信度 ' + Math.round(r.confidence * 100) + '%</span>' +
      '</div>';

    html += '<div class="ai-summary">' + escapeHtml(r.summary) + '</div>';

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

    html += '<div class="ai-factors">' +
      this._factorBar('技术面', r.technicalScore, r.technicalAnalysis) +
      this._factorBar('基本面', r.fundamentalScore, r.fundamentalAnalysis) +
      this._factorBar('消息面', r.newsScore, r.newsAnalysis) +
      '</div>';

    if (r.riskWarnings && r.riskWarnings.length > 0) {
      html += '<div class="ai-risks"><h4>风险提示</h4>';
      for (const w of r.riskWarnings) {
        html += '<div class="ai-risk-item">' + escapeHtml(w) + '</div>';
      }
      html += '</div>';
    }

    html += '<div class="reco-risk">' +
      '<div class="risk-item"><span>建议买入价</span><strong>' + formatPrice(r.buyPrice) + '</strong></div>' +
      '<div class="risk-item"><span>止损价</span><strong style="color:#f85149">' + formatPrice(r.stopLoss) + '</strong></div>' +
      '<div class="risk-item"><span>止盈价</span><strong style="color:#3fb950">' + formatPrice(r.takeProfit) + '</strong></div>' +
      '</div>';

    html += '<div class="ai-disclaimer">以上分析由AI生成，仅供参考，不构成投资建议</div>';
    html += '</div>';

    detail.innerHTML = html;
  }

  _factorBar(label, score, text) {
    const pct = Math.round(score * 100);
    return '<div class="ai-factor">' +
      '<div class="ai-factor-header"><span>' + label + '</span><span>' + pct + '分</span></div>' +
      '<div class="factor-bar"><div class="factor-fill" style="width:' + pct + '%;background:' + this._scoreColor(score) + ';"></div></div>' +
      '<div class="ai-factor-text">' + escapeHtml(text || '') + '</div>' +
      '</div>';
  }

  _scoreColor(s) {
    if (s >= 0.7) return '#3fb950';
    if (s >= 0.4) return '#d29922';
    return '#f85149';
  }

  _actionClass(a) {
    switch (a) {
      case 'BUY': return 'action-buy';
      case 'WATCH': return 'action-watch';
      case 'HOLD': return 'action-hold';
      case 'REDUCE': return 'action-reduce';
      case 'SELL': return 'action-sell';
      default: return '';
    }
  }

  _actionLabel(a) {
    switch (a) {
      case 'BUY': return '买入';
      case 'WATCH': return '关注';
      case 'HOLD': return '持有';
      case 'REDUCE': return '减仓';
      case 'SELL': return '卖出';
      default: return a;
    }
  }
}
