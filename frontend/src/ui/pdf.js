// Preview PDF (S04) — pdf.js com renderização preguiçosa por página.
import * as pdfjs from '../../vendor/pdf.min.js';
import { Download, ZoomIn, ZoomOut } from '../../vendor/lucide.js';
import { debounce, h, icon, iconButton } from './dom.js';
pdfjs.GlobalWorkerOptions.workerSrc = new URL('../../vendor/pdf.worker.min.js', import.meta.url).href;
export class PdfViewer {
  el;
  scroll;
  zoomLabel;
  doc = null;
  slots = [];
  zoom = 1;
  baseSizes = [];
  io;
  loadSeq = 0;
  /**
   * @param {{download?: () => void, extra?: HTMLElement[],
   *   onPick?: (page: number, x: number, y: number) => void}} [opts]
   *   onPick: duplo clique numa página (coordenadas em pontos PDF, S17)
   */
  constructor(opts = {}) {
    this.scroll = h('div.pdf-scroll', { 'data-testid': 'pdf-scroll' }, h('div.pdf-empty', {}, 'O PDF aparece aqui depois de compilar.'));
    this.zoomLabel = h('span.zoom', {}, '100%');
    this.el = h('div.pane-inner', { style: 'display:flex;flex-direction:column;height:100%' }, h('div.pdf-toolbar', {}, iconButton(ZoomOut, 'Diminuir zoom', () => this.setZoom(this.zoom / 1.15)), this.zoomLabel, iconButton(ZoomIn, 'Aumentar zoom', () => this.setZoom(this.zoom * 1.15)), h('div.spacer'), ...(opts.extra ?? []), opts.download ? h('button.btn-ghost', { type: 'button', 'data-testid': 'pdf-download', title: 'Baixar o PDF compilado', onclick: opts.download }, icon(Download, 15), 'Baixar PDF') : null), this.scroll);
    this.io = new IntersectionObserver((entries) => {
      for (const e of entries) {
        if (e.isIntersecting)
          this.renderPage(Number(e.target.dataset.page));
      }
    }, { root: this.scroll, rootMargin: '600px 0px' });
    new ResizeObserver(() => this.layout()).observe(this.scroll);
    this.scroll.addEventListener('scroll', debounce(() => this.renderVisible(), 80));
    this.scroll.addEventListener('dblclick', (e) => {
      const el = /** @type {HTMLElement} */ (e.target).closest?.('.pdf-page');
      if (!el || !opts.onPick) return;
      const i = Number(el.dataset.page) - 1;
      const r = el.getBoundingClientRect();
      const base = this.baseSizes[i];
      if (!base) return;
      opts.onPick(i + 1, ((e.clientX - r.left) / r.width) * base.w, ((e.clientY - r.top) / r.height) * base.h);
    });
  }
  /**
   * Rola até um trecho e destaca por 2,5 s (S17 CA2).
   * @param {{page: number, x: number, y: number, w: number, h: number}} box pontos PDF
   */
  showBox(box) {
    const s = this.slots[box.page - 1];
    const base = this.baseSizes[box.page - 1];
    if (!s || !base) return;
    const sc = s.w / base.w;
    const top = s.el.offsetTop + box.y * sc;
    const mark = h('div.pdf-mark', {
      'data-testid': 'pdf-mark',
      style: `left:${s.el.offsetLeft + box.x * sc - 3}px;top:${top - 3}px;width:${Math.max(box.w * sc, 40) + 6}px;height:${Math.max(box.h * sc, 12) + 6}px`,
    });
    this.scroll.append(mark);
    this.scroll.scrollTo({ top: Math.max(0, top - this.scroll.clientHeight / 3), behavior: 'smooth' });
    setTimeout(() => mark.remove(), 2500);
  }
  /** @param {string} msg @param {{label: string, onclick: () => void}} [action] */
  showMessage(msg, action) {
    if (!this.doc)
      this.scroll.replaceChildren(h('div.pdf-empty', {}, msg,
        action ? h('div', { style: 'margin-top:12px' }, h('button.btn-primary', { type: 'button', 'data-testid': 'pdf-action', onclick: action.onclick }, action.label)) : null));
  }
  /** Carrega (ou recarrega) o PDF mantendo a posição de leitura. */
  async load(url) {
    const seq = ++this.loadSeq;
    const doc = await pdfjs.getDocument({ url, isEvalSupported: false }).promise;
    if (seq !== this.loadSeq)
      return void doc.destroy();
    const sizes = [];
    for (let i = 1; i <= doc.numPages; i++) {
      const vp = (await doc.getPage(i)).getViewport({ scale: 1 });
      sizes.push({ w: vp.width, h: vp.height });
    }
    if (seq !== this.loadSeq)
      return void doc.destroy();
    const old = this.doc;
    this.doc = doc;
    this.baseSizes = sizes;
    const top = this.scroll.scrollTop;
    if (!this.slots.length)
      this.scroll.replaceChildren();
    // reaproveita elementos existentes p/ evitar piscar; remove sobras
    while (this.slots.length > sizes.length)
      this.slots.pop().el.remove();
    for (let i = this.slots.length; i < sizes.length; i++) {
      const el = h('div.pdf-page', { 'data-page': i + 1, 'data-testid': 'pdf-page' });
      this.scroll.append(el);
      this.io.observe(el);
      this.slots.push({ el, w: 0, h: 0, stale: true, rendering: false });
    }
    this.slots.forEach((s) => (s.stale = true));
    this.layout();
    this.scroll.scrollTop = top;
    old?.destroy();
    this.renderVisible();
  }
  setZoom(z) {
    this.zoom = Math.min(4, Math.max(0.3, z));
    this.zoomLabel.textContent = `${Math.round(this.zoom * 100)}%`;
    this.slots.forEach((s) => (s.stale = true));
    this.layout();
    this.renderVisible();
  }
  scaleFor(i) {
    const avail = Math.max(200, this.scroll.clientWidth - 32);
    return (avail / this.baseSizes[i].w) * this.zoom;
  }
  layout() {
    this.slots.forEach((s, i) => {
      if (!this.baseSizes[i])
        return;
      const sc = this.scaleFor(i);
      const w = Math.floor(this.baseSizes[i].w * sc);
      const hh = Math.floor(this.baseSizes[i].h * sc);
      if (w !== s.w || hh !== s.h) {
        s.w = w;
        s.h = hh;
        s.el.style.width = `${w}px`;
        s.el.style.height = `${hh}px`;
        s.stale = true;
      }
    });
    this.renderVisible();
  }
  renderVisible() {
    const top = this.scroll.scrollTop - 600;
    const bottom = this.scroll.scrollTop + this.scroll.clientHeight + 600;
    this.slots.forEach((s, i) => {
      const y = s.el.offsetTop;
      if (y + s.h >= top && y <= bottom)
        this.renderPage(i + 1);
    });
  }
  async renderPage(n) {
    const s = this.slots[n - 1];
    const doc = this.doc;
    if (!s || !doc || !s.stale || s.rendering)
      return;
    s.rendering = true;
    s.stale = false;
    let failed = false;
    try {
      const page = await doc.getPage(n);
      const dpr = window.devicePixelRatio || 1;
      const vp = page.getViewport({ scale: this.scaleFor(n - 1) * dpr });
      const canvas = document.createElement('canvas');
      canvas.width = Math.floor(vp.width);
      canvas.height = Math.floor(vp.height);
      await page.render({ canvas, canvasContext: canvas.getContext('2d'), viewport: vp }).promise;
      if (doc === this.doc)
        s.el.replaceChildren(canvas);
    }
    catch {
      failed = true;
    }
    finally {
      s.rendering = false;
    }
    if (failed)
      s.stale = true; // tenta de novo no próximo scroll/zoom
    else if (s.stale)
      this.renderPage(n); // ficou obsoleta durante a renderização
  }
}
