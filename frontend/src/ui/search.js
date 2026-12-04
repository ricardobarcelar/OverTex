// Buscar e substituir no projeto (S24).
import { CaseSensitive, Regex, Replace, ReplaceAll, Search, WholeWord } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { debounce, h, icon, toast } from './dom.js';

/** @typedef {{file: string, line: number, col: number, len: number, text: string}} SearchHit */

/**
 * Painel lateral "Buscar".
 * @param {string} project
 * @param {{open: (file: string, line: number) => void, beforeChange: () => Promise<void>,
 *   afterChange: (files: string[]) => Promise<void>}} hooks
 */
export function searchPanel(project, hooks) {
  const opts = { caseSensitive: false, wholeWord: false, regex: false };
  const q = h('input', { type: 'search', placeholder: 'Buscar no projeto…', 'data-testid': 'search-input' });
  const r = h('input', { type: 'text', placeholder: 'Substituir por…', 'data-testid': 'replace-input' });
  const results = h('div.search-results', { 'data-testid': 'search-results' });
  const summary = h('div.card-sub.search-summary', { 'data-testid': 'search-summary' });
  /** @type {SearchHit[]} */
  let hits = [];

  const toggle = (key, ic, title) => {
    const b = h('button.btn-icon.search-opt', {
      type: 'button', title, 'aria-pressed': 'false', 'data-testid': `search-${key}`,
      onclick: () => {
        opts[key] = !opts[key];
        b.setAttribute('aria-pressed', String(opts[key]));
        run();
      },
    }, icon(ic, 15));
    return b;
  };

  const render = () => {
    const byFile = new Map();
    for (const hit of hits) {
      if (!byFile.has(hit.file)) byFile.set(hit.file, []);
      byFile.get(hit.file).push(hit);
    }
    summary.textContent = q.value ? (hits.length ? `${hits.length} resultado(s) em ${byFile.size} arquivo(s)` : 'Nada encontrado.') : '';
    results.replaceChildren(...[...byFile].map(([file, list]) => h('div.search-file', { 'data-testid': 'search-file', 'data-file': file },
      h('div.search-file-name', {}, file, h('span.badge', {}, String(list.length))),
      ...list.map((hit) => {
        const chars = [...hit.text];
        const start = Math.max(0, hit.col - 30);
        const pre = (start > 0 ? '…' : '') + chars.slice(start, hit.col).join('').trimStart();
        return h('div.search-hit', { 'data-testid': 'search-hit', onclick: () => hooks.open(hit.file, hit.line) },
          h('span.search-line', {}, String(hit.line)),
          h('span.search-text', {}, pre, h('mark', {}, chars.slice(hit.col, hit.col + hit.len).join('')), chars.slice(hit.col + hit.len, hit.col + hit.len + 80).join('')),
          h('button.btn-icon.search-replace-one', {
            type: 'button', title: 'Substituir esta', 'data-testid': 'replace-one',
            onclick: async (e) => {
              e.stopPropagation();
              await replace(() => api.replace(project, q.value, r.value, opts, hit.file, hit.line, hit.col), [hit.file]);
            },
          }, icon(Replace, 14)));
      }))));
  };

  const run = debounce(async () => {
    if (!q.value) {
      hits = [];
      render();
      return;
    }
    try {
      await hooks.beforeChange(); // busca no texto salvo
      hits = await api.search(project, q.value, opts);
    } catch (e) {
      hits = [];
      summary.textContent = e.message;
      results.replaceChildren();
      return;
    }
    render();
  }, 250);

  /** @param {() => Promise<number>} fn @param {string[]} files */
  const replace = async (fn, files) => {
    try {
      await hooks.beforeChange();
      const n = await fn();
      await hooks.afterChange(files);
      toast(`${n} substituição(ões) feita(s).`);
      run();
    } catch (e) {
      toast(e.message, 'error');
    }
  };

  q.oninput = run;
  q.addEventListener('keydown', (e) => e.key === 'Enter' && run());
  const el = h('div.search-panel', {},
    h('div.search-row', {}, icon(Search, 15), q),
    h('div.search-opts', {},
      toggle('caseSensitive', CaseSensitive, 'Diferenciar maiúsculas'),
      toggle('wholeWord', WholeWord, 'Palavra inteira'),
      toggle('regex', Regex, 'Expressão regular')),
    h('div.search-row', {}, icon(Replace, 15), r,
      h('button.btn-icon', {
        type: 'button', title: 'Substituir tudo (salva uma versão antes)', 'data-testid': 'replace-all',
        onclick: () => hits.length && replace(() => api.replaceAll(project, q.value, r.value, opts), [...new Set(hits.map((x) => x.file))]),
      }, icon(ReplaceAll, 15))),
    summary, results);
  return {
    el,
    /** Foca a busca (Ctrl+Shift+F), com o texto selecionado. @param {string} [text] */
    focus: (text) => {
      if (text) q.value = text;
      q.focus();
      q.select();
      run();
    },
  };
}
