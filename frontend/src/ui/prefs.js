// Preferências do usuário (S15): guardadas no navegador/webview, aplicadas na hora.
import { Download, RotateCcw, Settings, X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { h, icon, iconButton, toast } from './dom.js';

/**
 * @typedef {{theme: 'dark'|'light'|'system', uiFont: number, editorFont: number, visualFont: number,
 *   wrap: boolean, autoCompile: boolean, snapshotMin: number, startMode: 'last'|'code'|'visual', spell: boolean}} Prefs
 */

const KEY = 'overtex.prefs';
/** @type {Prefs} */
export const DEFAULTS = Object.freeze({
  theme: 'dark', uiFont: 13, editorFont: 13, visualFont: 16,
  wrap: true, autoCompile: true, snapshotMin: 10, startMode: 'last', spell: true,
});

/** @returns {Prefs} */
export function getPrefs() {
  let saved = {};
  try {
    saved = JSON.parse(localStorage.getItem(KEY) ?? '{}') ?? {};
  } catch { /* preferências corrompidas: usa padrão */ }
  // chaves antigas (antes do S15)
  const legacy = {};
  const t = localStorage.getItem('overtex.theme');
  if (t === 'light' || t === 'dark') legacy.theme = t;
  const ac = localStorage.getItem('overtex.autocompile');
  if (ac !== null) legacy.autoCompile = ac === '1';
  return { ...DEFAULTS, ...legacy, ...saved };
}

/** @param {Partial<Prefs>} patch @returns {Prefs} */
export function setPrefs(patch) {
  const p = { ...getPrefs(), ...patch };
  localStorage.setItem(KEY, JSON.stringify(p));
  applyPrefs(p);
  window.dispatchEvent(new CustomEvent('overtex:prefs', { detail: p }));
  return p;
}

const systemDark = () => window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? true;
/** Tema efetivo (resolve "system"). @param {Prefs} [p] */
export const effectiveTheme = (p = getPrefs()) => (p.theme === 'system' ? (systemDark() ? 'dark' : 'light') : p.theme);

/** Aplica tema e tamanhos (variáveis CSS). @param {Prefs} [p] */
export function applyPrefs(p = getPrefs()) {
  const root = document.documentElement;
  root.dataset.theme = effectiveTheme(p);
  root.style.setProperty('--ui-font', `${p.uiFont}px`);
  root.style.setProperty('--editor-font', `${p.editorFont}px`);
  root.style.setProperty('--visual-font', `${p.visualFont}px`);
}
window.matchMedia?.('(prefers-color-scheme: dark)').addEventListener?.('change', () => {
  if (getPrefs().theme === 'system') applyPrefs();
});

/** Botão engrenagem que abre as preferências. */
export const prefsButton = () => {
  const b = iconButton(Settings, 'Preferências', () => openPrefsDialog());
  b.dataset.testid = 'prefs';
  return b;
};

const STATE = { system: 'instalado no sistema', managed: 'instalado pelo OverTex', missing: 'não instalado' };

/**
 * Ferramentas externas (S30): estado e botão Instalar; acompanha o progresso.
 * @returns {{el: HTMLElement, stop: () => void}}
 */
function toolsSection() {
  const el = h('div.tools', { 'data-testid': 'tools' }, h('div.card-sub', {}, 'Verificando…'));
  let timer = 0;
  let alive = true;
  let wasBusy = false;
  const render = async () => {
    /** @type {import('../api.js').ToolsStatus} */
    let st;
    try {
      st = await api.toolsStatus();
    } catch (e) {
      el.replaceChildren(h('div.error-text', {}, e.message));
      return;
    }
    if (!alive) return;
    const row = (key, t, installable) => h('div.tool-row', { 'data-testid': `tool-${key}` },
      h('span.tool-name', {}, t.name),
      h('span', { class: `tool-state st-${t.state}` }, STATE[t.state] ?? t.state),
      t.state === 'missing' && installable && !st.installing
        ? h('button.btn', {
            type: 'button', 'data-testid': `install-${key}`,
            onclick: async () => {
              try {
                await api.installTool(key);
                void render();
              } catch (e) {
                toast(e.message, 'error');
              }
            },
          }, icon(Download, 14), 'Instalar')
        : null,
      t.state === 'missing' && t.hint ? h('div.tool-hint', {}, t.hint) : null);
    el.replaceChildren(
      row('tex', st.tex, true),
      row('synctex', st.synctex, false),
      row('pandoc', st.pandoc, true),
      row('latexdiff', st.latexdiff, st.autoPackages || st.canApt),
      st.installing ? h('div.tool-progress', { 'data-testid': 'tool-progress' }, st.progress || 'Instalando…') : null,
      st.error ? h('div.error-text', {}, st.error) : null,
      st.autoPackages ? h('div.card-sub', {}, 'Pacotes LaTeX que faltarem são instalados sozinhos ao compilar.') : null);
    if (wasBusy && !st.installing && !st.error) toast('Instalação concluída.');
    wasBusy = Boolean(st.installing);
    clearTimeout(timer);
    if (st.installing) timer = setTimeout(render, 1000);
  };
  void render();
  return { el, stop: () => { alive = false; clearTimeout(timer); } };
}

/**
 * Diálogo de preferências (S15 CA1–CA5). Mudanças valem na hora.
 * @param {{section?: 'tools'}} [opts] abre rolado até a seção
 */
export function openPrefsDialog(opts = {}) {
  const body = h('div.prefs-body');
  const tools = toolsSection();
  const close = () => { tools.stop(); backdrop.remove(); };

  /** @param {keyof Prefs} key @param {string} label @param {[string, string][]} opts */
  const select = (key, label, opts) => {
    const s = h('select', { 'data-testid': `pref-${key}` },
      ...opts.map(([v, t]) => h('option', { value: v }, t)));
    s.value = String(getPrefs()[key]);
    s.onchange = () => setPrefs({ [key]: typeof DEFAULTS[key] === 'number' ? Number(s.value) : s.value });
    return h('label.pref-row', {}, h('span', {}, label), s);
  };
  /** @param {keyof Prefs} key @param {string} label @param {number} min @param {number} max */
  const size = (key, label, min, max) => {
    const out = h('span.pref-val');
    const r = h('input', { type: 'range', min, max, step: 1, 'data-testid': `pref-${key}` });
    const show = () => (out.textContent = `${r.value} px`);
    r.value = String(getPrefs()[key]);
    show();
    r.oninput = () => { show(); setPrefs({ [key]: Number(r.value) }); };
    return h('label.pref-row', {}, h('span', {}, label), r, out);
  };
  /** @param {keyof Prefs} key @param {string} label */
  const check = (key, label) => {
    const c = h('input', { type: 'checkbox', 'data-testid': `pref-${key}` });
    c.checked = Boolean(getPrefs()[key]);
    c.onchange = () => setPrefs({ [key]: c.checked });
    return h('label.check.pref-check', {}, c, label);
  };

  const render = () => body.replaceChildren(
    h('div.side-title', {}, 'Aparência'),
    select('theme', 'Tema', [['dark', 'Escuro'], ['light', 'Claro'], ['system', 'Igual ao sistema']]),
    size('uiFont', 'Fonte da interface', 11, 18),
    size('editorFont', 'Fonte do editor de código', 10, 24),
    size('visualFont', 'Fonte do editor visual', 12, 26),
    h('div.side-title', {}, 'Edição'),
    check('wrap', 'Quebrar linhas longas no editor de código'),
    check('spell', 'Verificar ortografia (sublinha palavras erradas)'),
    select('startMode', 'Ao abrir um projeto', [['last', 'Usar o último modo'], ['code', 'Modo Código'], ['visual', 'Modo Visual']]),
    check('autoCompile', 'Compilar automaticamente ao salvar'),
    select('snapshotMin', 'Versão automática no histórico', [['5', 'A cada 5 min'], ['10', 'A cada 10 min'], ['30', 'A cada 30 min'], ['0', 'Desligada']]),
    h('div.side-title', { id: 'prefs-tools' }, 'Ferramentas'),
    tools.el,
  );
  render();
  const backdrop = h('div.backdrop', { 'data-testid': 'prefs-dialog', onclick: (e) => e.target === backdrop && close() },
    h('div.dialog.dialog-sm', { role: 'dialog', 'aria-label': 'Preferências' },
      h('div.dialog-head', {}, icon(Settings, 16), ' Preferências', h('div.spacer'), iconButton(X, 'Fechar', close)),
      body,
      h('div.dialog-foot', {},
        h('button.btn', {
          type: 'button', 'data-testid': 'prefs-reset',
          onclick: () => { localStorage.removeItem('overtex.theme'); localStorage.removeItem('overtex.autocompile'); setPrefs({ ...DEFAULTS }); render(); },
        }, icon(RotateCcw, 15), 'Restaurar padrão'),
        h('div.spacer'),
        h('button.btn-primary', { type: 'button', onclick: close }, 'Fechar'))));
  backdrop.addEventListener('keydown', (e) => e.key === 'Escape' && close());
  document.body.append(backdrop);
  if (opts.section === 'tools') body.querySelector('#prefs-tools')?.scrollIntoView();
}
