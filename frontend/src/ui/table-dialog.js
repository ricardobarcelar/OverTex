// Assistente de tabelas (S05). O LaTeX é gerado no backend (BuildTable).
import { ArrowDownToLine, ArrowRightToLine, Minus, Plus, Split, X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { debounce, h, icon, iconButton } from './dom.js';
const ALIGNS = [['l', 'Esquerda'], ['c', 'Centro'], ['r', 'Direita'], ['j', 'Justificado']];
/**
 * Abre o diálogo. Resolve com o snippet ao inserir, ou null se cancelar.
 * initial: tabela existente para editar (editor visual, S09 CA3).
 */
export function openTableDialog(project, initial = null) {
  return new Promise((resolve) => {
    const spec = initial ? JSON.parse(JSON.stringify(initial)) : {
      rows: blank(3, 3), align: ['l', 'c', 'c'], header: true,
      style: 'booktabs', kind: 'tabular', caption: '', label: '', source: '', placement: 'htbp',
    };
    for (const k of ['caption', 'label', 'source']) spec[k] ??= '';
    spec.rows = spec.rows.map((row) => Array.from({ length: spec.align.length }, (_, c) => row[c] ?? { text: '' }));
    let sel = { r: 0, c: 0 };
    const preview = h('pre.preview-code', { 'data-testid': 'table-preview' });
    const gridWrap = h('div.grid-wrap');
    const err = h('div.error-text');
    const close = (v) => {
      backdrop.remove();
      document.removeEventListener('keydown', onKey);
      resolve(v);
    };
    const onKey = (e) => e.key === 'Escape' && close(null);
    document.addEventListener('keydown', onKey);
    const refresh = debounce(async () => {
      try {
        preview.textContent = (await api.buildTable(project, spec)).latex;
        err.textContent = '';
      }
      catch (e) {
        err.textContent = e.message;
      }
    }, 120);
    const nCols = () => spec.align.length;
    const resize = (rows, cols) => {
      rows = Math.max(1, Math.min(200, rows));
      cols = Math.max(1, Math.min(30, cols));
      spec.rows = Array.from({ length: rows }, (_, r) => Array.from({ length: cols }, (_, c) => spec.rows[r]?.[c] ?? { text: '' }));
      spec.align = Array.from({ length: cols }, (_, c) => spec.align[c] ?? 'c');
      sel = { r: Math.min(sel.r, rows - 1), c: Math.min(sel.c, cols - 1) };
      rowsIn.value = String(rows);
      colsIn.value = String(cols);
      renderGrid();
    };
    /** Mapa de células cobertas por mesclagem. */
    const covered = () => {
      const cov = new Set();
      spec.rows.forEach((row, r) => row.forEach((cell, c) => {
        if (cov.has(`${r},${c}`))
          return;
        for (let dr = 0; dr < (cell.rowSpan ?? 1); dr++)
          for (let dc = 0; dc < (cell.colSpan ?? 1); dc++)
            if (dr || dc)
              cov.add(`${r + dr},${c + dc}`);
      }));
      return cov;
    };
    const renderGrid = () => {
      const cov = covered();
      const head = h('tr', {}, ...spec.align.map((a, c) => {
        const s = h('select', { title: 'Alinhamento da coluna', 'data-testid': `align-${c}` }, ...ALIGNS.map(([v, l]) => h('option', { value: v }, l)));
        s.value = a;
        s.onchange = () => { spec.align[c] = s.value; refresh(); };
        return h('th', {}, s);
      }));
      const body = spec.rows.map((row, r) => h('tr', { class: spec.header && r === 0 ? 'header-row' : '' }, ...row.flatMap((cell, c) => {
        if (cov.has(`${r},${c}`))
          return [];
        const inp = h('input', { type: 'text', value: cell.text, 'data-testid': `cell-${r}-${c}`, 'aria-label': `Linha ${r + 1}, coluna ${c + 1}` });
        inp.oninput = () => { cell.text = inp.value; refresh(); };
        inp.onfocus = () => {
          sel = { r, c };
          gridWrap.querySelectorAll('td.selected').forEach((x) => x.classList.remove('selected'));
          inp.parentElement.classList.add('selected');
        };
        inp.onpaste = (e) => {
          const txt = e.clipboardData?.getData('text/plain') ?? '';
          if (!/[\t\n]/.test(txt.trim()))
            return;
          e.preventDefault();
          pasteTSV(r, c, txt);
        };
        const td = h('td', { colspan: cell.colSpan ?? 1, rowspan: cell.rowSpan ?? 1, class: sel.r === r && sel.c === c ? 'selected' : '' }, inp);
        return [td];
      })));
      gridWrap.replaceChildren(h('table.tgrid', { 'data-testid': 'table-grid' }, h('thead', {}, head), h('tbody', {}, ...body)));
      refresh();
    };
    /** Cola dados do Excel/LibreOffice (TSV) a partir da célula (r,c) — CA6. */
    const pasteTSV = (r, c, txt) => {
      const lines = txt.replace(/\r/g, '').replace(/\n$/, '').split('\n').map((l) => l.split('\t'));
      const needR = r + lines.length;
      const needC = c + Math.max(...lines.map((l) => l.length));
      resize(Math.max(spec.rows.length, needR), Math.max(nCols(), needC));
      lines.forEach((l, i) => l.forEach((v, j) => (spec.rows[r + i][c + j] = { text: v.trim() })));
      renderGrid();
    };
    const merge = (dir) => {
      const cell = spec.rows[sel.r][sel.c];
      if (dir === 'right') {
        const span = cell.colSpan ?? 1;
        if (sel.c + span >= nCols())
          return;
        cell.colSpan = span + 1;
      }
      else {
        const span = cell.rowSpan ?? 1;
        if (sel.r + span >= spec.rows.length)
          return;
        cell.rowSpan = span + 1;
      }
      renderGrid();
    };
    const unmerge = () => {
      const cell = spec.rows[sel.r][sel.c];
      delete cell.colSpan;
      delete cell.rowSpan;
      renderGrid();
    };
    const num = (v, label, id, on) => {
      const i = h('input', { type: 'number', min: 1, value: v, 'data-testid': id, style: 'width:100%' });
      i.onchange = () => on(Number(i.value) || 1);
      return [h('div.field', {}, h('label', {}, label), i), i];
    };
    const [rowsField, rowsIn] = num(spec.rows.length, 'Linhas', 'rows', (n) => resize(n, nCols()));
    const [colsField, colsIn] = num(spec.align.length, 'Colunas', 'cols', (n) => resize(spec.rows.length, n));
    const select = (key, label, opts) => {
      const s = h('select', { 'data-testid': key }, ...opts.map(([v, l]) => h('option', { value: v }, l)));
      s.value = spec[key];
      s.onchange = () => { spec[key] = s.value; refresh(); };
      return h('div.field', {}, h('label', {}, label), s);
    };
    const text = (key, label, ph) => {
      const i = h('input', { type: 'text', placeholder: ph, 'data-testid': key, value: spec[key] ?? '' });
      i.oninput = () => { spec[key] = i.value; refresh(); };
      return h('div.field', {}, h('label', {}, label), i);
    };
    const headerChk = h('input', { type: 'checkbox', checked: spec.header, 'data-testid': 'header' });
    headerChk.onchange = () => { spec.header = headerChk.checked; renderGrid(); };
    const insert = async () => {
      try {
        close(await api.buildTable(project, spec));
      }
      catch (e) {
        err.textContent = e.message;
      }
    };
    const backdrop = h('div.backdrop', { 'data-testid': 'table-dialog' }, h('div.dialog', { role: 'dialog', 'aria-label': 'Inserir tabela' }, h('div.dialog-head', {}, 'Inserir tabela', h('div.spacer'), iconButton(X, 'Fechar', () => close(null))), h('div.dialog-body', {}, h('div', {}, h('div.opts', {}, rowsField, colsField, select('style', 'Estilo', [['booktabs', 'Acadêmico (linhas finas)'], ['grid', 'Grade completa'], ['plain', 'Sem bordas']]), select('kind', 'Tipo', [['tabular', 'Normal'], ['tabularx', 'Largura da página'], ['longtable', 'Várias páginas']]), text('caption', 'Legenda', 'Ex.: Resultados do experimento'), text('label', 'Rótulo (para referenciar)', 'Ex.: resultados'), text('source', 'Fonte', 'Ex.: Elaborado pelo autor'), h('label.check', {}, headerChk, '1ª linha é cabeçalho')), gridWrap, h('div.grid-actions', {}, h('button.btn', { type: 'button', onclick: () => resize(spec.rows.length + 1, nCols()) }, icon(Plus, 15), 'Linha'), h('button.btn', { type: 'button', onclick: () => resize(spec.rows.length - 1, nCols()) }, icon(Minus, 15), 'Linha'), h('button.btn', { type: 'button', onclick: () => resize(spec.rows.length, nCols() + 1) }, icon(Plus, 15), 'Coluna'), h('button.btn', { type: 'button', onclick: () => resize(spec.rows.length, nCols() - 1) }, icon(Minus, 15), 'Coluna'), h('button.btn', { type: 'button', 'data-testid': 'merge-right', onclick: () => merge('right') }, icon(ArrowRightToLine, 15), 'Mesclar →'), h('button.btn', { type: 'button', 'data-testid': 'merge-down', onclick: () => merge('down') }, icon(ArrowDownToLine, 15), 'Mesclar ↓'), h('button.btn', { type: 'button', onclick: unmerge }, icon(Split, 15), 'Separar')), h('div.card-sub', {}, 'Dica: copie células do Excel/LibreOffice e cole numa célula. Fórmula na célula: escreva entre $ $ (ex.: $x^2$).')), h('div', {}, h('div.side-title', {}, 'LaTeX gerado'), preview, err)), h('div.dialog-foot', {}, h('button.btn', { type: 'button', onclick: () => close(null) }, 'Cancelar'), h('button.btn-primary', { type: 'button', 'data-testid': 'table-insert', onclick: insert }, initial ? 'Atualizar tabela' : 'Inserir tabela'))));
    document.body.append(backdrop);
    renderGrid();
    setTimeout(() => gridWrap.querySelector('input')?.focus());
  });
}
function blank(r, c) {
  return Array.from({ length: r }, () => Array.from({ length: c }, () => ({ text: '' })));
}
