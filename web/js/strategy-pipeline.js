class PipelineEditor {
  constructor(api, canvasId) {
    this.api = api;
    this.canvas = document.getElementById(canvasId);
    this.ctx = null;
    this.nodes = [];
    this.edges = [];
    this.selectedNode = null;
    this.dragging = false;
    this.dragOffset = { x: 0, y: 0 };
    this.pipelines = [];
    this.currentPipeline = null;
  }

  async init() {
    if (!this.canvas) return;
    this.ctx = this.canvas.getContext('2d');
    this.canvas.width = 800;
    this.canvas.height = 500;
    this.canvas.addEventListener('mousedown', e => this.onMouseDown(e));
    this.canvas.addEventListener('mousemove', e => this.onMouseMove(e));
    this.canvas.addEventListener('mouseup', () => { this.dragging = false; });
    this.canvas.addEventListener('dblclick', e => this.onDblClick(e));
    this.pipelines = (await this.api.get('/api/pipelines')) || [];
    this.renderPipelineList();
  }

  loadPipeline(pipeline) {
    this.currentPipeline = pipeline;
    const def = pipeline.definition ? (typeof pipeline.definition === 'string' ? JSON.parse(pipeline.definition) : pipeline.definition) : {};
    this.nodes = pipeline.nodes || def.nodes || [];
    this.edges = pipeline.edges || def.edges || [];
    this.draw();
  }

  draw() {
    const ctx = this.ctx;
    if (!ctx) return;
    ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);

    for (const edge of this.edges) {
      const src = this.nodes.find(n => n.id === edge.source);
      const tgt = this.nodes.find(n => n.id === edge.target);
      if (!src || !tgt) continue;
      ctx.beginPath();
      ctx.moveTo(src.x + 60, src.y + 20);
      ctx.bezierCurveTo(src.x + 100, src.y + 20, tgt.x - 40, tgt.y + 20, tgt.x, tgt.y + 20);
      ctx.strokeStyle = '#4a9eff';
      ctx.lineWidth = 2;
      ctx.stroke();
    }

    for (const node of this.nodes) {
      const colors = { dataSource: '#1a6b3c', strategy: '#1a3a6b', merger: '#6b5a1a', output: '#6b1a1a' };
      ctx.fillStyle = colors[node.type] || '#333';
      ctx.fillRect(node.x, node.y, 120, 40);
      ctx.fillStyle = '#fff';
      ctx.font = '12px sans-serif';
      ctx.fillText(node.name, node.x + 8, node.y + 25);
    }
  }

  onMouseDown(e) {
    const rect = this.canvas.getBoundingClientRect();
    const mx = e.clientX - rect.left;
    const my = e.clientY - rect.top;
    this.selectedNode = this.nodes.find(n => mx >= n.x && mx <= n.x + 120 && my >= n.y && my <= n.y + 40) || null;
    if (this.selectedNode) {
      this.dragging = true;
      this.dragOffset = { x: mx - this.selectedNode.x, y: my - this.selectedNode.y };
    }
  }

  onMouseMove(e) {
    if (!this.dragging || !this.selectedNode || !this.ctx) return;
    const rect = this.canvas.getBoundingClientRect();
    this.selectedNode.x = e.clientX - rect.left - this.dragOffset.x;
    this.selectedNode.y = e.clientY - rect.top - this.dragOffset.y;
    this.draw();
  }

  onDblClick(e) {
    if (!this.selectedNode) return;
    const newName = prompt('节点名称:', this.selectedNode.name);
    if (newName) { this.selectedNode.name = newName; this.draw(); }
  }

  addNode(type) {
    const types = { dataSource: '数据源', strategy: '策略', merger: '合并器', output: '输出' };
    this.nodes.push({
      id: 'n' + Date.now(),
      type: type,
      name: types[type] || type,
      x: 50 + Math.random() * 300,
      y: 50 + Math.random() * 300,
      config: {},
    });
    this.draw();
  }

  async savePipeline() {
    if (!this.currentPipeline || !this.currentPipeline.id) {
      const name = prompt('流水线名称:');
      if (!name) return;
      const result = await this.api.post('/api/pipelines', { name: name, nodes: this.nodes, edges: this.edges, enabled: true });
      this.pipelines.push(result);
    } else {
      this.currentPipeline.nodes = this.nodes;
      this.currentPipeline.edges = this.edges;
      await this.api.put(`/api/pipelines/${this.currentPipeline.id}`, this.currentPipeline);
    }
  }

  renderPipelineList() {
    const container = document.getElementById('pipelineList');
    if (!container) return;
    container.innerHTML = '<h3>流水线</h3>' + this.pipelines.map(p => `
      <div class="pipeline-item" style="cursor:pointer;padding:4px">
        ${escapeHtml(p.name)} ${p.enabled ? '●' : '○'}
      </div>
    `).join('');
    for (const item of container.querySelectorAll('.pipeline-item')) {
      item.addEventListener('click', () => {
        const name = item.textContent.trim().slice(0, -2).trim();
        const p = this.pipelines.find(x => x.name === name);
        if (p) this.loadPipeline(p);
      });
    }
  }
}
