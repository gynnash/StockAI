class SignalComponent {
  constructor(api) {
    this.api = api;
    this.signals = [];
  }

  async init() {
    await this.load();
    this.render();
  }

  async load() {
    this.signals = (await this.api.get('/api/signals?limit=100')) || [];
  }

  render() {
    const container = document.getElementById('signalList');
    if (!container) return;
    container.innerHTML = this.signals.map(s => `
      <div class="signal-card ${s.action.toLowerCase()}">
        <div class="signal-header">
          <span class="signal-symbol">${escapeHtml(s.symbol)} ${escapeHtml(s.name || '')}</span>
          <span class="signal-action ${s.action}">${s.action === 'BUY' ? '买入' : s.action === 'SELL' ? '卖出' : '持有'}</span>
        </div>
        <div class="signal-body">
          <div class="signal-reason">${escapeHtml(s.reason)}</div>
          <div class="signal-meta">
            <span>置信度: ${(s.confidence * 100).toFixed(0)}%</span>
            <span>价格: ${(s.price || 0).toFixed(2)}</span>
            <span>${new Date(s.createdAt).toLocaleString('zh-CN')}</span>
          </div>
          ${s.aiComment ? `<div class="signal-ai-comment">AI: ${escapeHtml(s.aiComment)}</div>` : ''}
        </div>
      </div>
    `).join('');
  }

  addSignal(signal) {
    this.signals.unshift(signal);
    if (this.signals.length > 100) this.signals.length = 100;
    this.render();
  }
}
