// Revisão com orientador (S27): comentários \todo.
import { CheckCheck, MessageSquare, MessageSquarePlus, RefreshCw, X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { h, icon, iconButton, toast } from './dom.js';

/** @typedef {{file: string, line: number, text: string}} Comment */

/**
 * Pede o texto do comentário.
 * @returns {Promise<string|null>}
 */
export function openCommentDialog() {
  return new Promise((resolve) => {
    const text = h('textarea', { rows: 3, placeholder: 'Ex.: rever esta frase; citar fonte', 'data-testid': 'comment-text' });
    const done = (v) => { backdrop.remove(); resolve(v); };
    const ok = () => text.value.trim() && done(text.value.trim());
    const backdrop = h('div.backdrop', { 'data-testid': 'comment-dialog', onclick: (e) => e.target === backdrop && done(null) },
      h('div.dialog.dialog-sm', { role: 'dialog', 'aria-label': 'Comentário' },
        h('div.dialog-head', {}, icon(MessageSquarePlus, 16), ' Comentário na margem', h('div.spacer'), iconButton(X, 'Fechar', () => done(null))),
        h('div.prefs-body', {},
          h('div.card-sub', {}, 'Aparece como nota na margem do PDF e na aba Comentários. Resolva quando terminar.'),
          text),
        h('div.dialog-foot', {}, h('div.spacer'),
          h('button.btn', { type: 'button', onclick: () => done(null) }, 'Cancelar'),
          h('button.btn-primary', { type: 'button', 'data-testid': 'comment-insert', onclick: ok }, 'Inserir comentário'))));
    text.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && (e.ctrlKey || !e.shiftKey)) { e.preventDefault(); ok(); }
    });
    backdrop.addEventListener('keydown', (e) => e.key === 'Escape' && done(null));
    document.body.append(backdrop);
    text.focus();
  });
}

/**
 * Aba "Comentários": todos os \todo do projeto.
 * @param {string} project
 * @param {{open: (file: string, line: number) => void, beforeChange: () => Promise<void>, afterChange: (file: string) => Promise<void>}} hooks
 */
export function commentsPanel(project, hooks) {
  const list = h('div.comment-list', { 'data-testid': 'comment-list' });
  const load = async () => {
    /** @type {Comment[]} */
    let cs = [];
    try {
      await hooks.beforeChange();
      cs = await api.comments(project);
    } catch (e) {
      list.replaceChildren(h('div.error-text', {}, e.message));
      return;
    }
    list.replaceChildren(...(cs.length ? cs.map((c) => h('div.comment-item', { 'data-testid': 'comment-item' },
      h('button.comment-open', { type: 'button', onclick: () => hooks.open(c.file, c.line) },
        icon(MessageSquare, 14),
        h('span.comment-text', {}, c.text),
        h('span.card-sub', {}, `${c.file.split('/').pop()}:${c.line}`)),
      h('button.btn-ghost', {
        type: 'button', title: 'Resolver (remove o comentário do texto)', 'data-testid': 'comment-resolve',
        onclick: async () => {
          try {
            await hooks.beforeChange();
            await api.resolveComment(project, c.file, c.line, c.text);
            await hooks.afterChange(c.file);
            toast('Comentário resolvido.');
          } catch (e) {
            toast(e.message, 'error');
          }
          void load();
        },
      }, icon(CheckCheck, 14), 'Resolver')))
      : [h('div.card-sub', { style: 'padding:8px' }, 'Nenhum comentário. Use o botão Comentário na barra para anotar o texto.')]));
  };
  const el = h('div.comments-panel', {},
    h('div.side-actions', {}, h('button.btn-ghost', { type: 'button', onclick: () => void load() }, icon(RefreshCw, 14), 'Atualizar')),
    list);
  return { el, refresh: load };
}
