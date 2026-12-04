// Histórico do projeto: versões, diferenças e restauração (S10).
import { Cloud, History, RotateCcw, Save, Split, X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { h, icon, iconButton, toast } from './dom.js';
import { openPrefsDialog } from './prefs.js';
import { openBackupDialog } from './backup-dialog.js';

/** @typedef {import('../api.js').Version} Version */
/** @typedef {import('../api.js').FileDiff} FileDiff */

/** @param {Version} v @param {boolean} first */
const kind = (v, first) => first ? 'início' : v.auto ? 'automática' : /^(Restaurado|Antes de restaurar)/.test(v.message) ? 'restauração' : 'manual';

const STATUS = { added: 'novo', modified: 'alterado', deleted: 'removido' };

/** @param {string} iso */
export const fmtWhen = (iso) => new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

/**
 * Botão que pede um segundo clique para confirmar (sem diálogo nativo).
 * @param {string} label @param {string} testid @param {() => Promise<void>} action
 */
function confirmButton(label, testid, action) {
  const btn = h('button.btn-ghost', { type: 'button', 'data-testid': testid }, icon(RotateCcw, 14), label);
  let armed = false;
  btn.onclick = async () => {
    if (!armed) {
      armed = true;
      btn.lastChild.textContent = 'Confirmar?';
      btn.classList.add('danger');
      setTimeout(() => {
        armed = false;
        btn.lastChild.textContent = label;
        btn.classList.remove('danger');
      }, 4000);
      return;
    }
    btn.disabled = true;
    try { await action(); } finally { btn.disabled = false; }
  };
  return btn;
}

/**
 * Abre o diálogo. beforeChange salva edições pendentes; onRestore recarrega
 * os arquivos abertos depois de restaurar.
 * @param {string} project
 * @param {{beforeChange: () => Promise<void>, onRestore: () => Promise<void>, onDiffPDF?: (rel: string) => void}} hooks
 */
export async function openHistoryDialog(project, hooks) {
  const list = h('div.hist-list', { 'data-testid': 'history-list' });
  const detail = h('div.hist-detail', { 'data-testid': 'diff' });
  const nameInput = h('input', { type: 'text', placeholder: 'Nome da versão (ex.: Enviado ao orientador)', 'data-testid': 'version-name' });
  /** @type {string} */
  let selected = '';

  const saveVersion = async () => {
    try {
      await hooks.beforeChange();
      const v = await api.snapshot(project, nameInput.value.trim() || 'Versão salva');
      if (!v) return toast('Nenhuma mudança desde a última versão.');
      nameInput.value = '';
      toast('Versão salva.');
      await renderList(v.id);
    } catch (e) {
      toast(e.message, 'error');
    }
  };
  nameInput.onkeydown = (e) => e.key === 'Enter' && saveVersion();

  /** @param {string} [select] */
  const renderList = async (select) => {
    /** @type {Version[]} */
    const vs = await api.history(project);
    selected = select ?? (vs.some((v) => v.id === selected) ? selected : vs[0]?.id ?? '');
    list.replaceChildren(...vs.map((v, i) => h('button.hist-item', {
      type: 'button', 'data-testid': 'version-item', 'data-id': v.id,
      'aria-pressed': String(v.id === selected),
      onclick: () => { selected = v.id; void renderList(v.id); },
    },
    h('span.hist-msg', {}, v.message),
    h('span.card-sub', {}, `${fmtWhen(v.when)} · ${kind(v, i === vs.length - 1)}`))));
    const v = vs.find((x) => x.id === selected);
    if (v) await renderDiff(v, vs[vs.length - 1].id === v.id);
  };

  /** @param {Version} v @param {boolean} first */
  const renderDiff = async (v, first) => {
    /** @type {FileDiff[]} */
    const diffs = await api.versionDiff(project, v.id);
    const restoreProject = confirmButton('Restaurar projeto para esta versão', 'restore-project', async () => {
      try {
        await hooks.beforeChange();
        await api.restoreVersion(project, v.id);
        await hooks.onRestore();
        toast('Projeto restaurado. A versão anterior continua no histórico.');
        await renderList();
      } catch (e) { toast(e.message, 'error'); }
    });
    // S27: PDF do texto atual marcando o que mudou desde esta versão
    const diffBtn = h('button.btn-ghost', {
      type: 'button', 'data-testid': 'diff-pdf', title: 'PDF do texto atual com o que mudou desde esta versão (novo em azul, removido em vermelho)',
      onclick: async () => {
        diffBtn.disabled = true;
        const t = toast('Gerando PDF com diferenças…');
        try {
          await hooks.beforeChange();
          const rel = await api.diffPDF(project, v.id);
          close();
          hooks.onDiffPDF?.(rel);
        } catch (e) {
          if (/latexdiff/.test(e.message)) {
            toast(e.message, 'error', { label: 'Ferramentas', onclick: () => openPrefsDialog({ section: 'tools' }) });
          } else {
            toast(e.message, 'error');
          }
        } finally {
          t.remove();
          diffBtn.disabled = false;
        }
      },
    }, icon(Split, 14), 'PDF com diferenças');
    detail.replaceChildren(
      h('div.hist-head', {},
        h('div', {}, h('b', {}, v.message), h('div.card-sub', {}, `${fmtWhen(v.when)} · ${v.short}`)),
        h('div.spacer'), diffBtn, restoreProject),
      h('div.card-sub', {}, first ? 'Arquivos da primeira versão:' : 'O que mudou nesta versão:'),
      ...(diffs.length ? diffs.map((d) => fileBlock(v, d)) : [h('div.card-sub', {}, 'Sem diferenças.')]));
  };

  /** @param {Version} v @param {FileDiff} d */
  const fileBlock = (v, d) => {
    const restore = d.status === 'deleted' ? null : confirmButton('Restaurar arquivo', 'restore-file', async () => {
      try {
        await hooks.beforeChange();
        await api.restoreFile(project, v.id, d.path);
        await hooks.onRestore();
        toast(`${d.path} restaurado.`);
        await renderList();
      } catch (e) { toast(e.message, 'error'); }
    });
    const lines = d.binary
      ? [h('div.card-sub', {}, 'Arquivo binário (imagem/PDF).')]
      : (d.lines ?? []).map((l) => l.kind === 'sep'
        ? h('div.dl.sep', {}, '⋯')
        : h(`div.dl.${l.kind}`, {}, (l.kind === 'add' ? '+ ' : l.kind === 'del' ? '− ' : '  ') + l.text));
    return h('div.hist-file', { 'data-testid': 'diff-file', 'data-path': d.path },
      h('div.hist-file-head', {},
        h('code', {}, d.path),
        h('span.card-sub', {}, ` ${STATUS[d.status]}`),
        d.binary ? null : h('span.dstat', {}, h('span.plus', {}, `+${d.added}`), ' ', h('span.minus', {}, `−${d.removed}`)),
        h('div.spacer'), restore),
      h('div.dlines', {}, ...lines));
  };

  const close = () => {
    backdrop.remove();
    document.removeEventListener('keydown', onKey);
  };
  const onKey = (e) => e.key === 'Escape' && close();
  document.addEventListener('keydown', onKey);
  const backdrop = h('div.backdrop', { 'data-testid': 'history-dialog' },
    h('div.dialog', { role: 'dialog', 'aria-label': 'Histórico' },
      h('div.dialog-head', {}, icon(History, 17), h('span', { style: 'margin-left:8px' }, 'Histórico de versões'), h('div.spacer'),
        h('button.btn-ghost', { type: 'button', 'data-testid': 'backup', title: 'Backup na nuvem (pasta do Drive/Dropbox ou GitHub)', onclick: () => openBackupDialog(project, hooks) }, icon(Cloud, 15), 'Backup'),
        iconButton(X, 'Fechar', close)),
      h('div.dialog-body.hist', {},
        h('div.hist-side', {},
          h('div.hist-save', {}, nameInput,
            h('button.btn-primary', { type: 'button', 'data-testid': 'version-save', onclick: saveVersion }, icon(Save, 14), 'Salvar versão')),
          h('div.card-sub', {}, 'O OverTex salva versões automáticas a cada 10 minutos.'),
          list),
        detail)));
  document.body.append(backdrop);
  try {
    await hooks.beforeChange();
    await renderList();
  } catch (e) {
    toast(e.message, 'error');
  }
}
