// Recursos do documento: pacotes LaTeX por checklist (S11).
import { Puzzle, TriangleAlert, X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { h, icon, iconButton, toast } from './dom.js';

/** @typedef {import('../api.js').PackageState} PackageState */

/**
 * Abre o diálogo. onChange é chamado após cada alteração no preâmbulo.
 * @param {string} project
 * @param {() => Promise<void>} onChange
 */
export async function openPackagesDialog(project, onChange) {
  const body = h('div.pkg-list', { 'data-testid': 'pkg-list' });
  const warn = h('div.pkg-warn', { 'data-testid': 'pkg-warnings' });

  const render = async () => {
    /** @type {PackageState[]} */
    const pkgs = await api.packages(project);
    const cats = [...new Set(pkgs.map((p) => p.category))];
    body.replaceChildren(...cats.flatMap((c) => [
      h('div.side-title', { style: 'margin:12px 0 4px' }, c),
      ...pkgs.filter((p) => p.category === c).map(row)]));
  };

  /** @param {PackageState} p */
  const row = (p) => {
    const chk = h('input', { type: 'checkbox', checked: p.active, 'data-testid': `pkg-${p.name}` });
    const choices = p.choices?.length
      ? h('select', { 'data-testid': `pkg-opt-${p.name}`, disabled: !p.active },
          ...p.choices.map((c) => h('option', { value: c.options }, c.label)),
          ...(p.active && !p.choices.some((c) => c.options === p.options) ? [h('option', { value: p.options }, p.options || '(sem opções)')] : []))
      : null;
    if (choices) choices.value = p.active ? p.options : p.choices[0].options;
    const apply = async () => {
      try {
        const ws = await api.setPackage(project, p.name, chk.checked, choices?.value ?? '');
        warn.replaceChildren(...ws.map((w) => h('div', {}, icon(TriangleAlert, 14), ' ', w)));
        await onChange();
        await render();
      } catch (e) {
        toast(e.message, 'error');
      }
    };
    chk.onchange = apply;
    if (choices) choices.onchange = apply;
    return h('label.pkg-row', {},
      chk,
      h('div.pkg-text', {}, h('code', {}, p.name), h('span.card-sub', {}, p.description)),
      choices);
  };

  const close = () => {
    backdrop.remove();
    document.removeEventListener('keydown', onKey);
  };
  const onKey = (e) => e.key === 'Escape' && close();
  document.addEventListener('keydown', onKey);
  const backdrop = h('div.backdrop', { 'data-testid': 'pkg-dialog' },
    h('div.dialog.narrow', { role: 'dialog', 'aria-label': 'Recursos do documento' },
      h('div.dialog-head', {}, icon(Puzzle, 17), h('span', { style: 'margin-left:8px' }, 'Recursos do documento (pacotes)'), h('div.spacer'), iconButton(X, 'Fechar', close)),
      h('div.dialog-body.single', {},
        h('div.card-sub', {}, 'Marque o que o documento precisa. O OverTex ajusta o preâmbulo do arquivo principal.'),
        warn, body),
      h('div.dialog-foot', {}, h('button.btn-primary', { type: 'button', onclick: close }, 'Concluir'))));
  document.body.append(backdrop);
  await render();
}
