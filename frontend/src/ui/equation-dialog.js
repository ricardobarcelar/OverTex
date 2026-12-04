// Assistente de equações (S07): KaTeX só p/ pré-visualizar; LaTeX final vem do backend.
import katex from '../../vendor/katex.js';
import { X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { debounce, h, iconButton } from './dom.js';
import { symbolPalette } from './symbols.js';

/** @typedef {import('../api.js').Snippet} Snippet */
/** @typedef {import('../api.js').EquationSpec} EquationSpec */

const MODES = [
  ['numbered', 'Numerada'],
  ['unnumbered', 'Sem número'],
  ['inline', 'No texto'],
  ['align', 'Várias linhas'],
];

// modelos: "‸" marca o trecho a selecionar após inserir
const TEMPLATES = [
  ['Fração', '\\frac{‸a‸}{b}', 'frac'],
  ['Raiz', '\\sqrt{‸x‸}', 'sqrt'],
  ['Raiz n-ésima', '\\sqrt[n]{‸x‸}', 'nroot'],
  ['Potência', '‸x‸^{n}', 'pow'],
  ['Índice', '‸x‸_{i}', 'sub'],
  ['Somatório', '\\sum_{i=1}^{n} ‸x_i‸', 'sum'],
  ['Integral', '\\int_{a}^{b} ‸f(x)‸ \\, dx', 'int'],
  ['Limite', '\\lim_{x \\to \\infty} ‸f(x)‸', 'lim'],
  ['Derivada', '\\frac{d‸f‸}{dx}', 'deriv'],
  ['Matriz', '\\begin{pmatrix} ‸a‸ & b \\\\ c & d \\end{pmatrix}', 'matrix'],
  ['Por partes', 'f(x) = \\begin{cases} ‸1‸ & \\text{se } x > 0 \\\\ 0 & \\text{caso contrário} \\end{cases}', 'cases'],
];

/** Converte o corpo do modo "várias linhas" p/ pré-visualização KaTeX. */
export function alignedPreview(body) {
  const rows = body.split('\n').map((l) => l.trim().replace(/\\\\$/, '').trim()).filter(Boolean)
    .map((l) => (l.includes('&') || !l.includes('=') ? l : l.replace('=', '&=')));
  return `\\begin{aligned}${rows.join(' \\\\ ')}\\end{aligned}`;
}

/**
 * Abre o diálogo. Resolve com {snippet, inline} ou null.
 * @returns {Promise<{snippet: Snippet, inline: boolean}|null>}
 */
export function openEquationDialog(initial = null) {
  return new Promise((resolve) => {
    /** @type {EquationSpec} */
    const spec = { mode: 'numbered', body: '', label: '', ...(initial ?? {}) };
    let valid = false;
    const input = h('textarea.eq-input', { rows: 4, spellcheck: 'false', placeholder: 'Ex.: E = mc^2   (ou use os modelos abaixo)', 'data-testid': 'eq-input' });
    const preview = h('div.eq-preview', { 'data-testid': 'eq-preview' });
    const err = h('div.error-text', { 'data-testid': 'eq-error' });
    const code = h('pre.preview-code', { 'data-testid': 'eq-latex' });
    const insertBtn = h('button.btn-primary', { type: 'button', 'data-testid': 'eq-insert', disabled: true }, 'Inserir equação');
    const labelIn = h('input', { type: 'text', placeholder: 'Ex.: energia', 'data-testid': 'eq-label' });
    const labelField = h('div.field', {}, h('label', {}, 'Rótulo (para referenciar)'), labelIn);

    const close = (v) => {
      backdrop.remove();
      document.removeEventListener('keydown', onKey);
      resolve(v);
    };
    const onKey = (e) => e.key === 'Escape' && close(null);
    document.addEventListener('keydown', onKey);

    /** Valida e pré-visualiza o corpo atual (síncrono). */
    const check = () => {
      spec.body = input.value;
      const body = spec.body.trim();
      valid = false;
      if (!body) {
        preview.replaceChildren(h('span.card-sub', {}, 'A pré-visualização aparece aqui.'));
        err.textContent = '';
        return false;
      }
      try {
        const tex = spec.mode === 'align' ? alignedPreview(body) : body;
        katex.render(tex, preview, { displayMode: spec.mode !== 'inline', throwOnError: true, strict: 'ignore' });
        err.textContent = '';
        valid = true;
      } catch (e) {
        preview.replaceChildren();
        err.textContent = `Fórmula com erro: ${String(e.message ?? e).replace(/^KaTeX parse error: /, '')}`;
      }
      return valid;
    };
    const render = debounce(async () => {
      insertBtn.disabled = !check();
      code.textContent = valid ? (await api.buildEquation(spec).catch(() => ({ latex: '' }))).latex : '';
    }, 120);

    /** Insere texto no campo, selecionando o trecho marcado com ‸. */
    const insertAtCursor = (text) => {
      const a = text.indexOf('‸');
      const b = text.indexOf('‸', a + 1);
      const clean = text.replaceAll('‸', '');
      const start = input.selectionStart ?? input.value.length;
      const end = input.selectionEnd ?? start;
      input.setRangeText(clean, start, end, 'end');
      if (a >= 0 && b > a) input.setSelectionRange(start + a, start + b - 1);
      input.focus();
      render();
    };

    const modeBtns = MODES.map(([v, l]) => {
      const b = h('button', { type: 'button', 'aria-pressed': String(v === spec.mode), 'data-mode': v, 'data-testid': `eq-mode-${v}` }, l);
      b.onclick = () => {
        spec.mode = /** @type {any} */ (v);
        modeBtns.forEach((x) => x.setAttribute('aria-pressed', String(x === b)));
        labelField.hidden = v === 'inline' || v === 'unnumbered';
        input.placeholder = v === 'align' ? 'Uma linha por linha. Ex.:\ny = 2x + 1\nz = y^2' : 'Ex.: E = mc^2   (ou use os modelos abaixo)';
        render();
      };
      return b;
    });
    input.oninput = () => render();
    labelIn.oninput = () => { spec.label = labelIn.value; render(); };

    insertBtn.onclick = async () => {
      render.cancel();
      if (!check()) return void (insertBtn.disabled = true);
      try {
        close({ snippet: await api.buildEquation(spec), inline: spec.mode === 'inline' });
      } catch (e) {
        err.textContent = e.message;
      }
    };

    const backdrop = h('div.backdrop', { 'data-testid': 'equation-dialog' },
      h('div.dialog', { role: 'dialog', 'aria-label': 'Inserir equação' },
        h('div.dialog-head', {}, 'Inserir equação', h('div.spacer'), iconButton(X, 'Fechar', () => close(null))),
        h('div.dialog-body', {},
          h('div', {},
            h('div.segmented', { style: 'margin-bottom:10px' }, ...modeBtns),
            input,
            h('div.side-title', { style: 'margin-top:10px' }, 'Modelos'),
            h('div.eq-templates', {}, ...TEMPLATES.map(([l, t, id]) =>
              h('button.btn', { type: 'button', 'data-testid': `eq-tpl-${id}`, onclick: () => insertAtCursor(t) }, l))),
            h('div.side-title', { style: 'margin-top:10px' }, 'Símbolos'),
            symbolPalette((s) => insertAtCursor(s.latex + (/[a-z}]$/i.test(s.latex) ? ' ' : ''))),
            h('div.opts', { style: 'margin-top:10px' }, labelField)),
          h('div', {},
            h('div.side-title', {}, 'Pré-visualização'), preview, err,
            h('div.side-title', { style: 'margin-top:12px' }, 'LaTeX gerado'), code)),
        h('div.dialog-foot', {},
          h('button.btn', { type: 'button', onclick: () => close(null) }, 'Cancelar'),
          insertBtn)));

    if (initial) {
      input.value = spec.body;
      labelIn.value = spec.label ?? '';
      insertBtn.textContent = 'Atualizar equação';
    }
    labelField.hidden = spec.mode === 'inline' || spec.mode === 'unnumbered';
    document.body.append(backdrop);
    render();
    setTimeout(() => input.focus());
  });
}
