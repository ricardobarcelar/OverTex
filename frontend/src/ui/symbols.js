// Paleta de símbolos matemáticos (S07). Dados vêm do backend (latex.Symbols).
import { api } from '../api.js';
import { h } from './dom.js';

/** @typedef {import('../api.js').SymbolGroup} SymbolGroup */
/** @typedef {import('../api.js').MathSymbol} MathSymbol */

/** @type {Promise<SymbolGroup[]>|null} */
let cache = null;
const loadSymbols = () => (cache ??= api.symbols());

/**
 * Cria a paleta (abas por grupo + grade de botões).
 * @param {(s: MathSymbol) => void} onPick
 * @returns {HTMLElement}
 */
export function symbolPalette(onPick) {
  const tabs = h('div.sym-tabs');
  const grid = h('div.sym-grid', { 'data-testid': 'symbol-grid' });
  const el = h('div.sym-palette', { 'data-testid': 'symbol-palette' }, tabs, grid);
  loadSymbols().then((groups) => {
    const show = (gi) => {
      [...tabs.children].forEach((b, i) => b.setAttribute('aria-selected', String(i === gi)));
      grid.replaceChildren(...groups[gi].symbols.map((s) =>
        h('button.sym', {
          type: 'button', title: `${s.name} — ${s.latex}`, 'data-latex': s.latex, 'data-testid': 'symbol',
          onmousedown: (e) => e.preventDefault(), // mantém foco/cursor no editor
          onclick: () => onPick(s),
        }, s.char)));
    };
    tabs.replaceChildren(...groups.map((g, i) => h('button', { type: 'button', onclick: () => show(i) }, g.name)));
    show(0);
  });
  return el;
}

/**
 * Abre a paleta como popover ancorado em `anchor`.
 * @param {HTMLElement} anchor
 * @param {(s: MathSymbol) => void} onPick
 */
export function openSymbolPopover(anchor, onPick) {
  document.querySelector('.popover')?.remove();
  const r = anchor.getBoundingClientRect();
  const pop = h('div.popover', { style: `left:${Math.max(8, r.left - 160)}px;top:${r.bottom + 6}px`, 'data-testid': 'symbol-popover' },
    symbolPalette(onPick));
  const close = (e) => {
    if (e instanceof KeyboardEvent ? e.key === 'Escape' : !pop.contains(e.target) && e.target !== anchor && !anchor.contains(e.target)) {
      pop.remove();
      document.removeEventListener('mousedown', close);
      document.removeEventListener('keydown', close);
    }
  };
  document.addEventListener('mousedown', close);
  document.addEventListener('keydown', close);
  document.body.append(pop);
}
