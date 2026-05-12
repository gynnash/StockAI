class SettingsPanel {
  constructor(api) {
    this.api = api;
  }

  async init() {
    await this.load();
    this.render();
  }

  async load() {
    const dsData = await this.api.get('/api/settings/datasource');
    this.datasources = dsData || {};
    const advData = await this.api.get('/api/settings/advisor?provider=openai');
    this.advisor = advData && !advData.error ? advData : { provider: 'openai', model: 'gpt-4o-mini', baseUrl: '', apiKey: '' };
  }

  render() {
    const container = document.getElementById('settingsPanel');
    if (!container) return;
    const ds = this.datasources;
    const adv = this.advisor;
    container.innerHTML = `
      <h3>数据源配置</h3>
      <div class="setting-group">
        <label>实时行情: <select id="dsQuote">
          <option value="qos" ${(ds.quote && ds.quote.provider) === 'qos' ? 'selected' : ''}>QOS</option>
          <option value="tushare" ${(ds.quote && ds.quote.provider) === 'tushare' ? 'selected' : ''}>Tushare</option>
        </select></label>
        <label>K线数据: <select id="dsKline">
          <option value="qos" ${(ds.kline && ds.kline.provider) === 'qos' ? 'selected' : ''}>QOS</option>
          <option value="tushare" ${(ds.kline && ds.kline.provider) === 'tushare' ? 'selected' : ''}>Tushare</option>
          <option value="yahoo" ${(ds.kline && ds.kline.provider) === 'yahoo' ? 'selected' : ''}>Yahoo Finance</option>
        </select></label>
        <button id="saveDsBtn">保存数据源</button>
      </div>
      <h3>AI 顾问配置</h3>
      <div class="setting-group">
        <label>Provider: <select id="aiProvider">
          <option value="openai" ${adv.provider === 'openai' ? 'selected' : ''}>OpenAI / 通义千问 / DeepSeek</option>
          <option value="claude" ${adv.provider === 'claude' ? 'selected' : ''}>Claude</option>
          <option value="ollama" ${adv.provider === 'ollama' ? 'selected' : ''}>Ollama (本地)</option>
        </select></label>
        <label>API Key: <input type="password" id="aiApiKey" value="${escapeHtml(adv.apiKey || '')}"></label>
        <label>Model: <input type="text" id="aiModel" value="${escapeHtml(adv.model || '')}"></label>
        <label>Base URL: <input type="text" id="aiBaseUrl" value="${escapeHtml(adv.baseUrl || '')}"></label>
        <button id="saveAIBtn">保存</button>
      </div>
    `;

    document.getElementById('saveDsBtn').addEventListener('click', () => this.saveDs());
    document.getElementById('saveAIBtn').addEventListener('click', () => this.saveAI());
  }

  async saveDs() {
    const types = { dsQuote: 'quote', dsKline: 'kline' };
    for (const [elId, sourceType] of Object.entries(types)) {
      const el = document.getElementById(elId);
      if (!el) continue;
      await this.api.put('/api/settings/datasource', { sourceType, provider: el.value });
    }
  }

  async saveAI() {
    await this.api.put('/api/settings/advisor', {
      provider: document.getElementById('aiProvider').value,
      apiKey: document.getElementById('aiApiKey').value,
      model: document.getElementById('aiModel').value,
      baseUrl: document.getElementById('aiBaseUrl').value,
    });
  }
}
