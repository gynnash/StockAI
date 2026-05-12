class StrategyManager {
  constructor(api) {
    this.api = api;
    this.strategies = [];
    this.selectedStrategy = null;
  }

  async init() {
    await this.load();
    this.render();
  }

  async load() {
    this.strategies = (await this.api.get('/api/strategies')) || [];
  }

  categoryLabel(cat) {
    const labels = { trend: '趋势跟踪', reversal: '均值回归', multifactor: '多因子', pattern: '形态识别' };
    return labels[cat] || cat;
  }

  render() {
    const container = document.getElementById('strategyPanel');
    if (!container) return;
    const grouped = {};
    for (const s of this.strategies) {
      if (!grouped[s.category]) grouped[s.category] = [];
      grouped[s.category].push(s);
    }
    container.innerHTML = `
      <div class="strategy-layout">
        <div class="strategy-list">
          ${Object.entries(grouped).map(([cat, items]) => `
            <div class="strategy-category">
              <h3>${this.categoryLabel(cat)}</h3>
              ${items.map(s => `
                <div class="strategy-item ${this.selectedStrategy === s.name ? 'selected' : ''}"
                     style="cursor:pointer;padding:4px 8px;">
                  <span class="status-dot" style="color:${s.enabled ? '#0f0' : '#666'}">●</span>
                  <span>${s.name}</span>
                </div>
              `).join('')}
            </div>
          `).join('')}
        </div>
        <div class="strategy-detail" id="strategyDetail"></div>
      </div>
    `;

    for (const item of container.querySelectorAll('.strategy-item')) {
      item.addEventListener('click', () => {
        const name = item.querySelector('span:last-child').textContent;
        this.selectStrategy(name);
      });
    }
  }

  selectStrategy(name) {
    this.selectedStrategy = name;
    this.render();
    this.renderDetail(name);
  }

  renderDetail(name) {
    const s = this.strategies.find(x => x.name === name);
    if (!s) return;
    const detail = document.getElementById('strategyDetail');
    if (!detail) return;
    const params = s.params || {};
    detail.innerHTML = `
      <h3>${s.name}</h3>
      <p>类别: ${this.categoryLabel(s.category)}</p>
      <label><input type="checkbox" ${s.enabled ? 'checked' : ''}> 启用</label>
      <div class="params">
        ${Object.entries(params).map(([k, v]) => `
          <div class="param-row">
            <label>${k}</label>
            <input type="range" min="0" max="100" value="${v}" data-key="${k}">
            <span class="param-value">${v}</span>
          </div>
        `).join('')}
      </div>
      <button>保存参数</button>
    `;
    const checkbox = detail.querySelector('input[type=checkbox]');
    if (checkbox) checkbox.addEventListener('change', () => this.toggle(name, checkbox.checked));
    const ranges = detail.querySelectorAll('input[type=range]');
    for (const r of ranges) {
      r.addEventListener('input', () => {
        r.nextElementSibling.textContent = r.value;
        this.updateParam(name, r.dataset.key, r.value);
      });
    }
    const btn = detail.querySelector('button');
    if (btn) btn.addEventListener('click', () => this.save(name));
  }

  async toggle(name, enabled) {
    const s = this.strategies.find(x => x.name === name);
    if (s) {
      s.enabled = enabled;
      await this.api.put(`/api/strategies/${name}`, { name: s.name, category: s.category, enabled: enabled, params: s.params || {} });
    }
    await this.load();
    this.render();
  }

  updateParam(name, key, value) {
    const s = this.strategies.find(x => x.name === name);
    if (s) {
      if (!s.params) s.params = {};
      s.params[key] = parseFloat(value);
    }
  }

  async save(name) {
    const s = this.strategies.find(x => x.name === name);
    if (!s) return;
    await this.api.put(`/api/strategies/${name}`, s);
  }
}
