class RecommendationComponent {
  constructor(api) {
    this.api = api;
    this.interval = '1d';
    this.items = [];
    this.selectedSymbol = null;
  }

  async init() {
    this.render();
    await this.refresh();
  }

  async refresh() {
    const container = document.getElementById('recoList');
    if (container) container.innerHTML = '<div class="empty-state">正在加载推荐...</div>';

    try {
      const data = await this.api.getRecommendations(this.interval);
      this.items = data.items || [];
      this._renderList();
    } catch (err) {
      console.error('Recommendation load error:', err);
      if (container) container.innerHTML = '<div class="empty-state">加载推荐失败，请确保已添加自选股且行情服务可用</div>';
    }
  }

  _renderList() {
    const container = document.getElementById('recoList');
    if (!container) return;

    if (this.items.length === 0) {
      container.innerHTML = '<div class="empty-state">暂无推荐数据<br><small>请先添加自选股，然后点击刷新</small></div>';
      return;
    }

    let html = '<div class="reco-summary">';
    const buyCount = this.items.filter(i => i.action === 'BUY').length;
    const watchCount = this.items.filter(i => i.action === 'WATCH').length;
    html += `<span class="reco-stat buy">买入 ${buyCount}</span>`;
    html += `<span class="reco-stat watch">关注 ${watchCount}</span>`;
    html += `<span class="reco-stat total">共 ${this.items.length} 只</span>`;
    html += '</div>';

    html += '<div class="reco-cards">';
    for (const item of this.items) {
      const actionClass = this._actionClass(item.action);
      const actionLabel = this._actionLabel(item.action);
      const scorePct = Math.round(item.score * 100);
      const scoreColor = item.score >= 0.30 ? '#3fb950' : item.score >= 0.10 ? '#d29922' : item.score >= -0.10 ? '#8b949e' : item.score >= -0.30 ? '#d29922' : '#f85149';

      html += `<div class="reco-card ${actionClass}" data-symbol="${escapeHtml(item.symbol)}">`;
      html += '<div class="reco-card-header">';
      html += `<span class="reco-name">${escapeHtml(item.name)}</span>`;
      html += `<span class="reco-symbol">${escapeHtml(shortCode(item.symbol))}</span>`;
      html += `<span class="reco-price">${formatPrice(item.price)}</span>`;
      html += '</div>';
      html += '<div class="reco-card-body">';
      html += `<span class="reco-action ${actionClass}">${actionLabel}</span>`;
      html += `<span class="reco-score" style="color:${scoreColor}">${scorePct}%</span>`;
      html += `<span class="reco-confidence">置信度 ${Math.round(item.confidence * 100)}%</span>`;
      html += '</div>';
      html += '<div class="reco-card-footer">';
      html += `<span class="reco-factor">买入 ${Math.round(item.buyScore * 100)}%</span>`;
      html += `<span class="reco-factor">卖出 ${Math.round(item.sellScore * 100)}%</span>`;
      html += `<span class="reco-sl">止损 ${formatPrice(item.stopLoss)}</span>`;
      html += `<span class="reco-tp">止盈 ${formatPrice(item.takeProfit)}</span>`;
      html += '</div>';
      html += '<div class="reco-card-actions"><button class="btn btn-sm ai-analyze-btn" data-symbol="' + escapeHtml(item.symbol) + '" data-name="' + escapeHtml(item.name) + '" data-price="' + item.price + '">AI分析</button></div>';
      html += '</div>';
    }
    html += '</div>';

    container.innerHTML = html;

    // Bind click events
    container.querySelectorAll('.reco-card').forEach(card => {
      card.addEventListener('click', () => this._showDetail(card.dataset.symbol));
    });

    container.querySelectorAll('.ai-analyze-btn').forEach(btn => {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const symbol = btn.dataset.symbol;
        const name = btn.dataset.name;
        const price = parseFloat(btn.dataset.price);
        if (aiAnalysisComp) aiAnalysisComp.analyze(symbol, name, price);
      });
    });
  }

  _showDetail(symbol) {
    const item = this.items.find(i => i.symbol === symbol);
    if (!item) return;

    const detail = document.getElementById('recoDetail');
    if (!detail) return;

    const scorePct = Math.round(item.score * 100);
    const scoreColor = item.score >= 0.30 ? '#3fb950' : item.score >= 0.10 ? '#d29922' : item.score >= -0.10 ? '#8b949e' : item.score >= -0.30 ? '#d29922' : '#f85149';

    let html = `<h3>${escapeHtml(item.name)} <small>${escapeHtml(shortCode(item.symbol))}</small></h3>`;

    html += '<div class="reco-detail-score">';
    html += `<span class="reco-action-lg ${this._actionClass(item.action)}">${this._actionLabel(item.action)}</span>`;
    html += `<span class="reco-score-lg" style="color:${scoreColor}">${scorePct}%</span>`;
    html += `<span class="reco-confidence-lg">置信度 ${Math.round(item.confidence * 100)}%</span>`;
    html += '</div>';

    html += '<div class="reco-factors">';
    html += `<div class="factor-bar"><span class="factor-label">买入信号</span><span class="factor-value">${Math.round(item.buyScore * 100)}%</span><div class="factor-fill" style="width:${Math.round(item.buyScore * 100)}%;background:#3fb950;"></div></div>`;
    html += `<div class="factor-bar"><span class="factor-label">卖出信号</span><span class="factor-value">${Math.round(item.sellScore * 100)}%</span><div class="factor-fill" style="width:${Math.round(item.sellScore * 100)}%;background:#f85149;"></div></div>`;
    html += '</div>';

    html += '<div class="reco-risk">';
    html += `<div class="risk-item"><span>当前价格</span><strong>${formatPrice(item.price)}</strong></div>`;
    html += `<div class="risk-item"><span>止损价</span><strong style="color:#f85149">${formatPrice(item.stopLoss)}</strong></div>`;
    html += `<div class="risk-item"><span>止盈价</span><strong style="color:#3fb950">${formatPrice(item.takeProfit)}</strong></div>`;
    html += '</div>';

    if (item.explanations && item.explanations.length > 0) {
      html += '<div class="reco-explanations"><h4>信号解释</h4>';
      for (const exp of item.explanations) {
        const isBuy = exp.startsWith('[买入]');
        const color = isBuy ? '#3fb950' : '#f85149';
        html += `<div class="reco-explanation" style="color:${color}">${escapeHtml(exp)}</div>`;
      }
      html += '</div>';
    }

    detail.innerHTML = html;
  }

  _render() {
    const tab = document.getElementById('tab-recommendation');
    if (!tab) return;

    tab.innerHTML = `
      <div class="reco-header">
        <div class="reco-intervals">
          <button class="interval-btn ${this.interval === '5m' ? 'active' : ''}" data-int="5m">短线</button>
          <button class="interval-btn ${this.interval === '1d' ? 'active' : ''}" data-int="1d">中线</button>
          <button class="interval-btn ${this.interval === '1w' ? 'active' : ''}" data-int="1w">长线</button>
        </div>
        <button class="btn btn-primary btn-sm" id="recoRefreshBtn">刷新推荐</button>
      </div>
      <div class="reco-layout">
        <div class="reco-left" id="recoList"></div>
        <div class="reco-right" id="recoDetail">
          <div class="empty-state">点击左侧推荐卡片查看详情</div>
        </div>
      </div>`;

    // Bind interval buttons
    tab.querySelectorAll('.interval-btn').forEach(btn => {
      btn.addEventListener('click', async () => {
        this.interval = btn.dataset.int;
        this._render();
        this.render = () => {}; // prevent double render
        await this.refresh();
        this.render = this._render;
      });
    });

    // Bind refresh button
    const refreshBtn = tab.querySelector('#recoRefreshBtn');
    if (refreshBtn) {
      refreshBtn.addEventListener('click', () => this.refresh());
    }
  }

  render() { this._render(); }

  _actionClass(action) {
    switch (action) {
      case 'BUY': return 'action-buy';
      case 'WATCH': return 'action-watch';
      case 'HOLD': return 'action-hold';
      case 'REDUCE': return 'action-reduce';
      case 'SELL': return 'action-sell';
      default: return '';
    }
  }

  _actionLabel(action) {
    switch (action) {
      case 'BUY': return '买入';
      case 'WATCH': return '关注';
      case 'HOLD': return '持有';
      case 'REDUCE': return '减仓';
      case 'SELL': return '卖出';
      default: return action;
    }
  }
}
