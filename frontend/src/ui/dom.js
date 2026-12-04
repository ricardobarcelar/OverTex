import { createElement } from '../../vendor/lucide.js';
/** Cria elemento: h('div.cls#id', {attr}, ...filhos). Atributos on* viram listeners. */
export function h(tag, attrs = {}, ...children) {
  const [base, ...rest] = tag.split(/(?=[.#])/);
  const el = document.createElement(base);
  for (const r of rest) {
    if (r.startsWith('.'))
      el.classList.add(r.slice(1));
    else
      el.id = r.slice(1);
  }
  for (const [k, v] of Object.entries(attrs)) {
    if (v === undefined || v === false)
      continue;
    if (k.startsWith('on') && typeof v === 'function')
      el.addEventListener(k.slice(2), v);
    else if (k === 'value' && 'value' in el)
      el.value = String(v);
    else if (k === 'checked' && 'checked' in el)
      el.checked = Boolean(v);
    else
      el.setAttribute(k, v === true ? '' : String(v));
  }
  for (const c of children)
    if (c !== null && c !== undefined && c !== false)
      el.append(c);
  return el;
}
/** Ícone lucide como SVG. */
export function icon(node, size = 18) {
  const svg = createElement(node);
  svg.setAttribute('width', String(size));
  svg.setAttribute('height', String(size));
  svg.setAttribute('aria-hidden', 'true');
  return svg;
}
/** Botão com ícone + rótulo opcional. */
export function iconButton(node, title, onclick, label, cls = 'btn-icon') {
  const b = h('button', { class: cls, title, 'aria-label': title, type: 'button', onclick: () => onclick() }, icon(node));
  if (label)
    b.append(h('span', {}, label));
  return b;
}
export function debounce(fn, ms) {
  let t;
  const d = (...a) => {
    clearTimeout(t);
    t = setTimeout(() => fn(...a), ms);
  };
  d.cancel = () => clearTimeout(t);
  return d;
}
/**
 * Notificação breve no canto; com ação, mostra um botão e fica mais tempo.
 * @param {string} msg @param {'info'|'error'} [kind]
 * @param {{label: string, onclick: () => void}} [action]
 * @returns {HTMLElement}
 */
export function toast(msg, kind = 'info', action) {
  let box = document.querySelector('.toasts');
  if (!box)
    document.body.append((box = h('div.toasts')));
  const t = h('div', { class: `toast toast-${kind}`, role: 'status' }, msg,
    action ? h('button.btn.toast-action', { type: 'button', 'data-testid': 'toast-action', onclick: () => { t.remove(); action.onclick(); } }, action.label) : null);
  box.append(t);
  setTimeout(() => t.remove(), action ? 15000 : kind === 'error' ? 6000 : 3000);
  return t;
}
