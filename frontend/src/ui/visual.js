// Editor visual (S09): ProseMirror sobre o documento montado pelo Go
// (internal/visual). Conversão LaTeX ↔ documento fica no backend.
import katex from '../../vendor/katex.js';
import {
  EditorState, EditorView, NodeSelection, Plugin, Schema, TextSelection,
  baseKeymap, chainCommands, gapCursor, history, keymap, liftListItem, redo, setBlockType, sinkListItem,
  splitBlock, splitListItem, toggleMark, undo,
} from '../../vendor/prosemirror.js';
import { alignedPreview } from './equation-dialog.js';
import { h } from './dom.js';

/** @typedef {import('../api.js').PMNode} PMNode */

const keep = { src: { default: '' }, sep: { default: '' }, h: { default: '' } };
const HEAD_TAG = { part: 'h1', chapter: 'h1', section: 'h2', subsection: 'h3', subsubsection: 'h4', paragraph: 'h5' };
export const HEAD_NAME = { part: 'Parte', chapter: 'Capítulo', section: 'Seção', subsection: 'Subseção', subsubsection: 'Subsubseção', paragraph: 'Parágrafo' };

export const schema = new Schema({
  nodes: {
    doc: { content: 'block+', attrs: { lead: { default: '' } } },
    paragraph: { group: 'block', content: 'inline*', attrs: { ...keep }, toDOM: () => ['p', 0], parseDOM: [{ tag: 'p' }] },
    heading: {
      group: 'block', content: 'inline*', defining: true,
      attrs: { cmd: { default: 'section' }, star: { default: false }, label: { default: '' }, ...keep },
      toDOM: (n) => [HEAD_TAG[n.attrs.cmd] ?? 'h2', { class: `vh vh-${n.attrs.cmd}`, 'data-name': HEAD_NAME[n.attrs.cmd] ?? '' }, 0],
    },
    list: {
      group: 'block', content: 'list_item+', attrs: { kind: { default: 'itemize' }, ...keep },
      toDOM: (n) => [n.attrs.kind === 'enumerate' ? 'ol' : 'ul', { 'data-testid': 'v-list' }, 0],
    },
    // S16: item = parágrafo + sub-lista opcional (Tab / Shift-Tab)
    list_item: { content: 'paragraph list?', defining: true, toDOM: () => ['li', 0] },
    container: {
      group: 'block', content: 'block+', defining: true,
      attrs: { env: { default: '' }, open: { default: '' }, close: { default: '' }, lead: { default: '' }, label: { default: '' }, ...keep },
    },
    table: { group: 'block', atom: true, selectable: true, attrs: { spec: { default: null }, ...keep } },
    figure: { group: 'block', atom: true, selectable: true, attrs: { spec: { default: null }, ...keep } },
    equation: { group: 'block', atom: true, selectable: true, attrs: { spec: { default: null }, ...keep } },
    raw: { group: 'block', atom: true, selectable: true, attrs: { src: { default: '' }, sep: { default: '' }, label: { default: '' } } },
    text: { group: 'inline' },
    hard_break: { group: 'inline', inline: true, selectable: false, toDOM: () => ['br'] },
    math: { group: 'inline', inline: true, atom: true, attrs: { tex: { default: '' }, delim: { default: '$' } } },
    cite: {
      group: 'inline', inline: true, atom: true, attrs: { cmd: { default: 'cite' }, opts: { default: '' }, keys: { default: '' } },
      toDOM: (n) => ['span', { class: 'chip chip-cite', 'data-testid': 'v-cite', title: `\\${n.attrs.cmd}${n.attrs.opts}{${n.attrs.keys}}` }, `[${n.attrs.keys.replaceAll(',', ', ')}]`],
    },
    ref: {
      group: 'inline', inline: true, atom: true, attrs: { cmd: { default: 'ref' }, key: { default: '' } },
      toDOM: (n) => ['span', { class: 'chip chip-ref', 'data-testid': 'v-ref', title: `\\${n.attrs.cmd}{${n.attrs.key}}` }, n.attrs.cmd === 'eqref' ? `(${n.attrs.key})` : `→${n.attrs.key}`],
    },
    rawinline: {
      group: 'inline', inline: true, atom: true, attrs: { src: { default: '' } },
      toDOM: (n) => ['span', { class: 'chip chip-raw', 'data-testid': 'v-rawinline', title: 'Comando LaTeX (edite no modo Código)' }, n.attrs.src],
    },
  },
  marks: {
    bold: { toDOM: () => ['strong', 0] },
    italic: { toDOM: () => ['em', 0] },
    emph: { toDOM: () => ['em', { class: 'emph' }, 0] },
    code: { toDOM: () => ['code', 0] },
  },
});

/** Remove rótulos repetidos (dividir um título copia o \label). */
const uniqueLabels = new Plugin({
  appendTransaction(trs, _old, state) {
    if (!trs.some((t) => t.docChanged)) return null;
    const seen = new Set();
    let tr = null;
    state.doc.descendants((n, pos) => {
      if (n.type.name !== 'heading' || !n.attrs.label) return;
      if (seen.has(n.attrs.label)) (tr ??= state.tr).setNodeMarkup(pos, null, { ...n.attrs, label: '' });
      seen.add(n.attrs.label);
    });
    return tr;
  },
});

const hardBreak = (state, dispatch) => {
  dispatch?.(state.tr.replaceSelectionWith(schema.nodes.hard_break.create()).scrollIntoView());
  return true;
};

function renderMath(el, tex, display) {
  try {
    katex.render(tex, el, { displayMode: display, throwOnError: false, strict: 'ignore' });
  } catch {
    el.textContent = tex;
  }
}

export class VisualEditor {
  /** @type {EditorView} */
  view;
  dirty = false;
  lang = 'pt-BR';
  spell = true;
  /**
   * @param {HTMLElement} host
   * @param {{onChange: () => void, onSave: () => void, edit: (node: any) => Promise<PMNode[]|null>,
   *          editMath: (tex: string) => Promise<PMNode[]|null>, image: (path: string) => string}} hooks
   */
  constructor(host, hooks) {
    this.hooks = hooks;
    this.host = host;
    const mk = keymap({
      'Mod-b': toggleMark(schema.marks.bold),
      'Mod-i': toggleMark(schema.marks.italic),
      'Mod-z': undo, 'Shift-Mod-z': redo, 'Mod-y': redo,
      'Mod-s': () => (hooks.onSave(), true),
      'Shift-Enter': hardBreak,
      Enter: chainCommands(splitListItem(schema.nodes.list_item), splitBlock),
      Tab: sinkListItem(schema.nodes.list_item),
      'Shift-Tab': liftListItem(schema.nodes.list_item),
    });
    this.plugins = [history(), mk, keymap(baseKeymap), gapCursor(), uniqueLabels];
    const self = this;
    this.view = new EditorView(host, {
      state: EditorState.create({ schema }),
      attributes: () => ({ class: 'visual-doc', 'data-testid': 'visual-doc', spellcheck: String(self.spell), lang: self.lang }),
      nodeViews: {
        raw: (node, view, getPos) => self.rawView(node, view, getPos),
        table: (node, view, getPos) => self.blockView(node, view, getPos, 'table'),
        figure: (node, view, getPos) => self.blockView(node, view, getPos, 'figure'),
        equation: (node, view, getPos) => self.blockView(node, view, getPos, 'equation'),
        container: (node) => {
          const content = h('div.vc-body');
          const dom = h('div.vc', { 'data-testid': 'v-container' }, h('div.vc-label', { contenteditable: 'false' }, node.attrs.label), content);
          return { dom, contentDOM: content };
        },
        math: (node, view, getPos) => {
          const dom = h('span.chip-math', { 'data-testid': 'v-math', title: 'Clique duas vezes para editar' });
          renderMath(dom, node.attrs.tex, false);
          dom.ondblclick = async () => {
            const nodes = await hooks.editMath(node.attrs.tex);
            const pos = getPos();
            if (nodes && pos !== undefined)
              view.dispatch(view.state.tr.replaceWith(pos, pos + 1, nodes.map((n) => schema.nodeFromJSON(n))));
          };
          return { dom, ignoreMutation: () => true };
        },
      },
      dispatchTransaction(tr) {
        self.view.updateState(self.view.state.apply(tr));
        if (tr.docChanged) {
          self.dirty = true;
          hooks.onChange();
        }
        if (tr.docChanged || tr.selectionSet) hooks.onCursor?.();
      },
    });
  }

  /** Bloco LaTeX bruto: texto editável preservado como está (S09 CA4). */
  rawView(node, view, getPos) {
    const pre = node.attrs.label.startsWith('Preâmbulo');
    const ta = h('textarea.vr-src', { spellcheck: 'false', rows: 1, 'data-testid': 'v-raw-src' });
    ta.value = node.attrs.src;
    const fit = () => { ta.style.height = 'auto'; ta.style.height = `${ta.scrollHeight + 2}px`; };
    ta.oninput = () => {
      const pos = getPos();
      if (pos === undefined) return;
      view.dispatch(view.state.tr.setNodeMarkup(pos, null, { ...view.state.doc.nodeAt(pos).attrs, src: ta.value }));
    };
    const toggle = h('button.vr-toggle', { type: 'button' }, pre ? 'mostrar' : 'ocultar');
    const body = h('div.vr-body', {}, ta);
    body.hidden = pre;
    toggle.onclick = () => {
      body.hidden = !body.hidden;
      toggle.textContent = body.hidden ? 'mostrar' : 'ocultar';
      if (!body.hidden) fit();
    };
    const dom = h('div.vr', { 'data-testid': 'raw-block', contenteditable: 'false' },
      h('div.vr-head', {}, h('span.vr-label', {}, node.attrs.label || 'LaTeX'), toggle), body);
    requestAnimationFrame(fit);
    return {
      dom,
      update: (n) => {
        if (n.type.name !== 'raw') return false;
        if (ta.value !== n.attrs.src) { ta.value = n.attrs.src; fit(); }
        return true;
      },
      stopEvent: (e) => e.target === ta || e.target === toggle,
      ignoreMutation: () => true,
    };
  }

  /** Tabela, figura e equação: pré-visualização; clique reabre o assistente (CA3). */
  blockView(node, view, getPos, kind) {
    const dom = h('div.vb', { 'data-testid': `v-${kind}`, contenteditable: 'false', title: 'Clique para editar' });
    const put = (...els) => dom.replaceChildren(...els.filter(Boolean));
    const draw = (n) => {
      const s = n.attrs.spec ?? {};
      if (kind === 'table') {
        const cov = new Set();
        const rows = (s.rows ?? []).map((row, r) => h('tr', {}, ...row.flatMap((cell, c) => {
          if (cov.has(`${r},${c}`)) return [];
          for (let dr = 0; dr < (cell.rowSpan || 1); dr++)
            for (let dc = 0; dc < (cell.colSpan || 1); dc++) if (dr || dc) cov.add(`${r + dr},${c + dc}`);
          return [h(s.header && r === 0 ? 'th' : 'td', { colspan: cell.colSpan || 1, rowspan: cell.rowSpan || 1 }, cell.text)];
        })));
        put(
          s.caption ? h('div.vb-cap', {}, `Tabela: ${s.caption}`) : null,
          h('table', { class: `vb-table st-${s.style || 'booktabs'}` }, h('tbody', {}, ...rows)),
          s.source ? h('div.vb-src', {}, `Fonte: ${s.source}`) : null);
      } else if (kind === 'figure') {
        const img = /\.(png|jpe?g)$/i.test(s.path ?? '')
          ? h('img', { src: this.hooks.image(s.path), alt: s.caption ?? '', style: `width:${Math.round((s.width || 0.8) * 100)}%` })
          : h('div.vb-file', {}, s.path);
        const cap = s.caption ? h('div.vb-cap', {}, `Figura: ${s.caption}`) : null;
        put(...(s.abnt ? [cap, img] : [img, cap]), s.source ? h('div.vb-src', {}, `Fonte: ${s.source}`) : null);
      } else {
        const out = h('div.vb-eq');
        renderMath(out, s.mode === 'align' ? alignedPreview(s.body ?? '') : s.body ?? '', true);
        put(out, s.label ? h('div.vb-src', {}, `(${s.label})`) : null);
      }
    };
    draw(node);
    dom.onclick = async () => {
      const pos = getPos();
      if (pos === undefined) return;
      const nodes = await this.hooks.edit(view.state.doc.nodeAt(pos));
      if (!nodes?.length) return;
      const cur = view.state.doc.nodeAt(pos);
      view.dispatch(view.state.tr.replaceWith(pos, pos + cur.nodeSize, nodes.map((n) => schema.nodeFromJSON(n))));
    };
    return { dom, update: (n) => (n.type.name === kind ? (draw(n), true) : false), ignoreMutation: () => true, stopEvent: () => false };
  }

  /** Carrega um documento vindo do Go. @param {PMNode} json */
  load(json) {
    if (!json.content?.length) json = { ...json, content: [{ type: 'paragraph' }] };
    const doc = schema.nodeFromJSON(json);
    this.view.updateState(EditorState.create({ doc, plugins: this.plugins }));
    this.dirty = false;
  }

  /** @returns {PMNode} */
  toJSON() { return this.view.state.doc.toJSON(); }

  focus() { this.view.focus(); }

  // ---------- ações da barra de ferramentas ----------
  /** @param {'bold'|'italic'} mark */
  toggle(mark) {
    toggleMark(schema.marks[mark])(this.view.state, this.view.dispatch);
    this.view.focus();
  }

  /** Transforma o bloco atual em título (capítulo/seção/subseção). */
  setHeading(cmd) {
    const { $from } = this.view.state.selection;
    if ($from.parent.type.name === 'heading' && $from.parent.attrs.cmd === cmd)
      setBlockType(schema.nodes.paragraph)(this.view.state, this.view.dispatch);
    else if (!setBlockType(schema.nodes.heading, { cmd })(this.view.state, this.view.dispatch))
      this.insertNodes([{ type: 'heading', attrs: { cmd }, content: [{ type: 'text', text: HEAD_NAME[cmd] }] }]);
    this.view.focus();
  }

  /** Transforma o parágrafo atual em lista (ou insere uma lista nova). */
  makeList(kind) {
    const { state } = this.view;
    const { $from } = state.selection;
    const inItem = $from.depth >= 2 && $from.node(-1).type.name === 'list_item';
    if (inItem) {
      // já numa lista: troca o tipo da lista mais próxima
      this.view.dispatch(state.tr.setNodeMarkup($from.before(-2), null, { ...$from.node(-2).attrs, kind }));
    } else if ($from.parent.type.name === 'paragraph' && $from.depth >= 1) {
      const para = schema.nodes.paragraph.create(null, $from.parent.content);
      const list = schema.nodes.list.create({ kind }, schema.nodes.list_item.create(null, para));
      const start = $from.before();
      const tr = state.tr.replaceWith(start, $from.after(), list);
      tr.setSelection(TextSelection.create(tr.doc, start + 3 + $from.parentOffset));
      this.view.dispatch(tr.scrollIntoView());
    } else {
      this.insertNodes([{ type: 'list', attrs: { kind }, content: [{ type: 'list_item', content: [{ type: 'paragraph' }] }] }]);
    }
    this.view.focus();
  }

  /**
   * LaTeX equivalente ao contexto do cursor (para a dica do TeXpert, S16 CA4):
   * ambientes que o envolvem + o nó selecionado (fórmula, citação, tabela…).
   */
  contextLatex() {
    const sel = this.view.state.selection;
    const $p = sel.$from;
    let out = '';
    for (let d = 1; d <= $p.depth; d++) {
      const n = $p.node(d);
      if (n.type.name === 'list') out += `\\begin{${n.attrs.kind}}\n\\item `;
      else if (n.type.name === 'container') out += `${n.attrs.open}\n`;
    }
    const node = sel instanceof NodeSelection ? sel.node : null;
    const open = {
      table: '\\begin{table}\n', figure: '\\begin{figure}\n', equation: '\\begin{equation}\n',
      math: '$', cite: '\\cite{',
    }[node?.type.name ?? ''];
    return out + (open ?? '');
  }

  /** Insere blocos depois do bloco do cursor. @param {PMNode[]} nodes */
  insertNodes(nodes) {
    const { state } = this.view;
    const sel = state.selection;
    const $pos = sel.$to;
    const nodesPM = nodes.map((n) => schema.nodeFromJSON(n));
    let at;
    if (sel instanceof NodeSelection) at = sel.to;
    else if ($pos.depth === 0) at = $pos.pos;
    else {
      // sobe até o bloco de topo (ou dentro do container)
      let d = $pos.depth;
      while (d > 1 && $pos.node(d - 1).type.name !== 'container') d--;
      at = $pos.after(d);
    }
    const tr = state.tr.insert(at, nodesPM);
    const end = at + nodesPM.reduce((s, n) => s + n.nodeSize, 0);
    const last = nodesPM[nodesPM.length - 1];
    try {
      tr.setSelection(last.isTextblock ? TextSelection.create(tr.doc, end - 1) : NodeSelection.create(tr.doc, end - last.nodeSize));
    } catch { /* seleção é só conveniência */ }
    this.view.dispatch(tr.scrollIntoView());
    this.view.focus();
  }

  /** Insere nós inline no cursor (citação, referência, fórmula). @param {PMNode[]} nodes */
  insertInline(nodes) {
    const { state } = this.view;
    if (!state.selection.$from.parent.inlineContent) {
      this.insertNodes([{ type: 'paragraph', content: nodes }]);
      return;
    }
    const frag = nodes.map((n) => schema.nodeFromJSON(n));
    this.view.dispatch(state.tr.replaceWith(state.selection.from, state.selection.to, frag).scrollIntoView());
    this.view.focus();
  }

  /** Vai ao bloco que contém a linha (válido enquanto o bloco não mudou). */
  gotoLine(line) {
    const doc = this.view.state.doc;
    let cur = 1 + (doc.attrs.lead.match(/\n/g)?.length ?? 0);
    let target = 0;
    doc.forEach((n, offset) => {
      if (cur <= line) target = offset;
      const txt = (n.attrs.src ?? '') + (n.attrs.sep ?? '');
      cur += txt.match(/\n/g)?.length ?? 0;
    });
    const node = doc.nodeAt(target);
    const tr = this.view.state.tr;
    try {
      tr.setSelection(node?.isTextblock ? TextSelection.create(doc, target + 1) : NodeSelection.create(doc, target));
    } catch { /* fora do documento */ }
    this.view.dispatch(tr.scrollIntoView());
    this.view.focus();
    this.view.domAtPos(target + 1)?.node?.parentElement?.scrollIntoView?.({ block: 'center' });
  }

  /** Linha (no LaTeX) do bloco onde está o cursor — aproximada se o bloco foi editado (S17). */
  currentLine() {
    const doc = this.view.state.doc;
    const at = this.view.state.selection.from;
    let line = 1 + (doc.attrs.lead.match(/\n/g)?.length ?? 0);
    let found = line;
    doc.forEach((n, offset) => {
      if (offset <= at) found = line;
      line += ((n.attrs.src ?? '') + (n.attrs.sep ?? '')).match(/\n/g)?.length ?? 0;
    });
    return found;
  }

  /** Idioma e liga/desliga do corretor (S18). @param {string} lang @param {boolean} on */
  setSpell(lang, on) {
    this.lang = lang;
    this.spell = on;
    this.view.updateState(this.view.state); // reaplica os atributos
  }

  destroy() { this.view.destroy(); }
}
