// Contagem de palavras detalhada (S20).
import { ScanText, TriangleAlert, X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { h, icon, iconButton, toast } from './dom.js';

/** @typedef {import('../api.js').WordCount} WordCount */

const fmt = (n) => n.toLocaleString('pt-BR');

/**
 * @param {string} project
 * @param {{onGoto?: (file: string, line: number) => void}} [opts]
 */
export async function openWordCountDialog(project, opts = {}) {
  /** @type {WordCount} */
  let wc;
  try {
    wc = await api.wordCount(project);
  } catch (e) {
    toast(e.message, 'error');
    return;
  }
  const close = () => backdrop.remove();
  const goto = (p) => (p.file ? () => { close(); opts.onGoto?.(p.file, p.line); } : null);
  const rows = wc.parts.map((p) => h('tr', {},
    h('td', {}, p.file ? h('button.link', { type: 'button', onclick: goto(p) }, p.title) : p.title),
    h('td.num', {}, fmt(p.words))));
  const body = h('div.wc-body', {},
    h('div.wc-total', { 'data-testid': 'wc-total' }, h('strong', {}, fmt(wc.total)), ' palavras no documento'),
    h('div.card-sub', {}, 'Só o texto: sem comandos, fórmulas, comentários e preâmbulo.'),
    wc.abstracts.length ? h('div.side-title', {}, 'Resumo') : null,
    ...wc.abstracts.map((a) => h('div.wc-abstract', { 'data-testid': 'wc-abstract' },
      h('span', {}, `${a.title}: ${fmt(a.words)} palavras`),
      a.warning ? h('div.wc-warn', {}, icon(TriangleAlert, 14), a.warning) : h('span.ok', {}, ' ✓ dentro de 150–500'))),
    rows.length ? h('div.side-title', {}, 'Por capítulo') : null,
    rows.length ? h('table.wc-table', {}, h('tbody', {}, ...rows)) : null,
    h('div.side-title', {}, 'Elementos'),
    h('div.wc-items', {},
      h('span', {}, `${wc.figures} figuras`), h('span', {}, `${wc.tables} tabelas`),
      h('span', {}, `${wc.equations} equações`), h('span', {}, `${wc.citations} obras citadas`)));
  const backdrop = h('div.backdrop', { 'data-testid': 'wordcount-dialog', onclick: (e) => e.target === backdrop && close() },
    h('div.dialog.dialog-sm', { role: 'dialog', 'aria-label': 'Contagem de palavras' },
      h('div.dialog-head', {}, icon(ScanText, 16), ' Contagem de palavras', h('div.spacer'), iconButton(X, 'Fechar', close)),
      body,
      h('div.dialog-foot', {}, h('div.spacer'), h('button.btn-primary', { type: 'button', onclick: close }, 'Fechar'))));
  backdrop.addEventListener('keydown', (e) => e.key === 'Escape' && close());
  document.body.append(backdrop);
}
