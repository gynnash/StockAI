// Global instances
const api = new ApiClient();
let recoComp, aiAnalysisComp, watchlistComp, klineComp, signalComp, strategyMgr, pipelineEditor, settingsPanel;

// Tab switching
document.querySelectorAll('.tab-btn').forEach(btn => {
  btn.addEventListener('click', () => {
    document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
    document.querySelectorAll('.tab-pane').forEach(p => p.classList.remove('active'));
    btn.classList.add('active');
    document.getElementById(`tab-${btn.dataset.tab}`).classList.add('active');

    // Resize chart when switching to kline tab
    if (btn.dataset.tab === 'kline' && klineComp) {
      setTimeout(() => klineComp.resize(), 300);
    }
  });
});

// Init all components
async function init() {
  // Connection status
  api.on('connected', () => {
    const el = document.getElementById('connStatus');
    if (el) { el.textContent = '已连接'; el.className = 'connection-status connected'; }
  });
  api.on('disconnected', () => {
    const el = document.getElementById('connStatus');
    if (el) { el.textContent = '已断开'; el.className = 'connection-status disconnected'; }
  });

  api.connectWs();

  // Init components
  recoComp = new RecommendationComponent(api);
  await recoComp.init();

  aiAnalysisComp = new AIAnalysisComponent(api);

  klineComp = new KlineComponent(api);
  klineComp.init();

  watchlistComp = new WatchlistComponent(api, (symbol) => {
    klineComp.setSymbol(symbol);
  }, (wl) => {
    klineComp.updateSymbols(wl);
  });
  await watchlistComp.init();
  klineComp.updateSymbols(watchlistComp.watchlist);

  signalComp = new SignalComponent(api);
  await signalComp.init();

  strategyMgr = new StrategyManager(api);
  await strategyMgr.init();

  pipelineEditor = new PipelineEditor(api, 'pipelineCanvas');
  await pipelineEditor.init();

  settingsPanel = new SettingsPanel(api);
  await settingsPanel.init();

  api.on('signal', (signal) => {
    if (signalComp) signalComp.addSignal(signal);
    showToast(signal.reason || '信号', 'signal');
  });

  api.on('snapshot', (quotes) => {
    for (const q of (quotes || [])) if (watchlistComp) watchlistComp.updateQuote(q);
  });
  api.on('quote', (quote) => {
    if (watchlistComp) watchlistComp.updateQuote(quote);
  });
}

function showToast(message, type = '') {
  const container = document.getElementById('toastContainer');
  if (!container) return;
  const toast = document.createElement('div');
  toast.className = `toast ${type}`;
  toast.textContent = message;
  container.appendChild(toast);
  setTimeout(() => toast.remove(), 5000);
}

document.addEventListener('DOMContentLoaded', init);
