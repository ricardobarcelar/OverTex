// Backup na nuvem (S29): pasta sincronizada e/ou repositório Git.
import { Cloud, X } from '../../vendor/lucide.js';
import { api, desktop, isDesktop } from '../api.js';
import { h, icon, iconButton, toast } from './dom.js';

/** @typedef {import('../api.js').BackupConfig} BackupConfig */

const when = (s) => (s && !s.startsWith('0001') ? new Date(s).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' }) : '');

/** @param {string} project @param {{beforeChange: () => Promise<void>}} hooks */
export async function openBackupDialog(project, hooks) {
  /** @type {BackupConfig} */
  let cfg = await api.backup(project).catch(() => ({ hasToken: false }));
  const folder = h('input', { type: 'text', placeholder: '/home/voce/Google Drive/Backups', 'data-testid': 'backup-folder', value: cfg.folder ?? '' });
  const remote = h('input', { type: 'text', placeholder: 'https://github.com/voce/minha-tese.git', 'data-testid': 'backup-remote', value: cfg.remote ?? '' });
  const token = h('input', { type: 'password', placeholder: cfg.hasToken ? 'token guardado (deixe vazio para manter)' : 'token de acesso (GitHub/GitLab)', 'data-testid': 'backup-token', autocomplete: 'off' });
  const status = h('div.card-sub', { 'data-testid': 'backup-status' });
  const err = h('div.error-text', { 'data-testid': 'backup-error' });
  const showStatus = () => {
    const last = when(cfg.last);
    status.textContent = cfg.error ? '' : last ? `Último backup: ${last}` : (cfg.folder || cfg.remote ? 'Ainda sem backup.' : 'Backup desligado.');
    err.textContent = cfg.error ?? '';
  };
  showStatus();
  const save = async () => {
    cfg = await api.setBackup(project, folder.value, remote.value, token.value);
    token.value = '';
    showStatus();
  };
  const run = async (fn) => {
    err.textContent = '';
    try {
      await fn();
    } catch (e) {
      err.textContent = e.message;
    }
  };
  const close = () => backdrop.remove();
  const backdrop = h('div.backdrop', { 'data-testid': 'backup-dialog', onclick: (e) => e.target === backdrop && close() },
    h('div.dialog.dialog-sm', { role: 'dialog', 'aria-label': 'Backup' },
      h('div.dialog-head', {}, icon(Cloud, 16), ' Backup na nuvem', h('div.spacer'), iconButton(X, 'Fechar', close)),
      h('div.prefs-body', {},
        h('div.card-sub', {}, 'A cada versão salva (automática ou manual) o OverTex copia o projeto para os lugares abaixo.'),
        h('div.side-title', {}, 'Pasta sincronizada'),
        h('div.card-sub', {}, 'Uma pasta do Google Drive, Dropbox ou OneDrive no seu computador. Guarda um .zip por dia (os 10 últimos).'),
        h('label.pref-row', {}, folder,
          isDesktop() ? h('button.btn', {
            type: 'button', onclick: async () => { const p = await desktop.pickFolder('Pasta de backup'); if (p) folder.value = p; },
          }, 'Escolher…') : null),
        h('div.side-title', {}, 'Repositório Git (opcional)'),
        h('div.card-sub', {}, 'Crie um repositório privado no GitHub/GitLab e um token com permissão de escrita. O token fica só neste computador.'),
        h('label.pref-row', {}, remote),
        h('label.pref-row', {}, token),
        status, err),
      h('div.dialog-foot', {},
        h('button.btn', {
          type: 'button', 'data-testid': 'backup-off',
          onclick: () => run(async () => { folder.value = ''; remote.value = ''; await save(); toast('Backup desligado.'); }),
        }, 'Desligar'),
        h('div.spacer'),
        h('button.btn', {
          type: 'button', 'data-testid': 'backup-now',
          onclick: () => run(async () => {
            await save();
            await hooks.beforeChange();
            cfg = await api.backupNow(project);
            showStatus();
            toast('Backup feito.');
          }),
        }, 'Fazer backup agora'),
        h('button.btn-primary', {
          type: 'button', 'data-testid': 'backup-save',
          onclick: () => run(async () => { await save(); toast('Backup configurado.'); close(); }),
        }, 'Salvar'))));
  backdrop.addEventListener('keydown', (e) => e.key === 'Escape' && close());
  document.body.append(backdrop);
}
