// TeXpert (S12): correções de 1 clique, revisão do arquivo e guias. Tudo local.
import { Download, ExternalLink, GraduationCap, Sparkles, Wrench, X } from '../../vendor/lucide.js';
import { api } from '../api.js';
import { h, icon, iconButton, toast } from './dom.js';

/** @typedef {import('../api.js').Advice} Advice */
/** @typedef {import('../api.js').Fix} Fix */

const GUIDES = [
  ['abnTeX2: documentação e modelos ABNT', 'https://www.abntex.net.br/'],
  ['Aprenda LaTeX (Overleaf, em inglês)', 'https://www.overleaf.com/learn'],
  ['LaTeX Wikibook (referência completa)', 'https://en.wikibooks.org/wiki/LaTeX'],
  ['Detexify: ache um símbolo desenhando', 'https://detexify.kirelabs.org/classify.html'],
];

/** Abre link no navegador do sistema (desktop) ou em nova aba. @param {string} url */
export function openExternal(url) {
  // @ts-ignore runtime do Wails
  if (window.runtime?.BrowserOpenURL) window.runtime.BrowserOpenURL(url);
  else window.open(url, '_blank', 'noopener');
}

/**
 * Botão "Corrigir" de uma sugestão.
 * @param {Fix} fix
 * @param {(fix: Fix) => Promise<void>} apply
 * @param {string} testid
 */
export function fixButton(fix, apply, testid = 'fix') {
  const btn = h('button.btn-ghost.fix-btn', { type: 'button', 'data-testid': fix.install ? 'install-dep' : testid, title: fix.install ? 'Instalar' : 'Corrigir' },
    icon(fix.install ? Download : Wrench, 13), fix.label);
  btn.onclick = async (e) => {
    e.stopPropagation();
    btn.disabled = true;
    try {
      await apply(fix);
    } catch (err) {
      toast(err.message, 'error');
      btn.disabled = false;
    }
  };
  return btn;
}

/**
 * Abre o TeXpert para o arquivo aberto.
 * @param {string} project
 * @param {string} path
 * @param {{beforeChange: () => Promise<void>, applyFix: (fix: Fix) => Promise<void>,
 *          afterFixAll: () => Promise<void>, goto: (line: number) => void,
 *          excerpt: () => string, insert: (latex: string) => Promise<void>}} hooks
 */
export async function openTexpertDialog(project, path, hooks) {
  const list = h('div.tx-list', { 'data-testid': 'lints' });
  const fixAllBtn = h('button.btn-primary', { type: 'button', 'data-testid': 'fix-all' }, icon(Wrench, 14), 'Corrigir tudo');

  const render = async () => {
    await hooks.beforeChange();
    /** @type {Advice[]} */
    const lints = await api.review(project, path);
    fixAllBtn.hidden = !lints.some((a) => a.fix);
    list.replaceChildren(...(lints.length
      ? lints.map((a) => h('div.tx-item', { 'data-testid': 'lint', onclick: () => a.line && hooks.goto(a.line) },
        h('div.tx-title', {}, h('b', {}, a.title), h('span.card-sub', {}, ` · linha ${a.line}`)),
        h('div.tx-expl', {}, a.explanation),
        a.fix ? fixButton(a.fix, async (fix) => { await hooks.applyFix(fix); await render(); }, 'lint-fix') : null))
      : [h('div.card-sub', { 'data-testid': 'lints-empty' }, 'Nada a corrigir neste arquivo.')]));
  };
  fixAllBtn.onclick = async () => {
    fixAllBtn.disabled = true;
    try {
      await hooks.beforeChange();
      const n = await api.fixAll(project, path);
      await hooks.afterFixAll();
      toast(`${n} correç${n === 1 ? 'ão aplicada' : 'ões aplicadas'}.`);
      await render();
    } catch (e) {
      toast(e.message, 'error');
    } finally {
      fixAllBtn.disabled = false;
    }
  };

  const close = () => {
    backdrop.remove();
    document.removeEventListener('keydown', onKey);
  };
  const onKey = (e) => e.key === 'Escape' && close();
  document.addEventListener('keydown', onKey);
  const backdrop = h('div.backdrop', { 'data-testid': 'texpert-dialog' },
    h('div.dialog.narrow', { role: 'dialog', 'aria-label': 'TeXpert' },
      h('div.dialog-head', {}, icon(GraduationCap, 17), h('span', { style: 'margin-left:8px' }, 'TeXpert'), h('div.spacer'), iconButton(X, 'Fechar', close)),
      h('div.dialog-body.single', {},
        h('div.tx-head', {}, h('div', {}, h('b', {}, 'Revisão de '), h('code', {}, path),
          h('div.card-sub', {}, 'Detalhes que o LaTeX não acusa como erro, mas saem errados no PDF.')),
        h('div.spacer'), fixAllBtn),
        list,
        h('div.side-title', { style: 'margin-top:12px' }, 'Erros da compilação'),
        h('div.card-sub', {}, 'Aparecem no painel Problemas (rodapé), com explicação e botão Corrigir.'),
        h('div.side-title', { style: 'margin-top:12px' }, 'Assistente IA (opcional)'),
        aiSection(hooks),
        h('div.side-title', { style: 'margin-top:12px' }, 'Guias'),
        ...GUIDES.map(([label, url]) => h('a.tx-guide', { href: url, onclick: (e) => { e.preventDefault(); openExternal(url); } },
          icon(ExternalLink, 13), ' ', label)),
        h('div.card-sub', { style: 'margin-top:8px' }, 'A revisão e as correções rodam no seu computador. Só o assistente IA, se você ativar, envia a pergunta e o trecho que você aprovar.'))));
  document.body.append(backdrop);
  try {
    await render();
  } catch (e) {
    toast(e.message, 'error');
  }
}

/**
 * Assistente IA (S13): desligado por padrão; chave do usuário + consentimento;
 * mostra exatamente o que será enviado antes de enviar.
 * @param {{excerpt: () => string, insert: (latex: string) => Promise<void>}} hooks
 */
function aiSection(hooks) {
  const box = h('div.ai', { 'data-testid': 'ai' });
  const render = async () => {
    const st = await api.assistStatus();
    if (!st.enabled) {
      const key = h('input', { type: 'password', placeholder: st.hasKey ? 'Chave já salva (deixe em branco para manter)' : 'Chave de API da Anthropic (sk-ant-…)', 'data-testid': 'ai-key', autocomplete: 'off' });
      const consent = h('input', { type: 'checkbox', 'data-testid': 'ai-consent' });
      const btn = h('button.btn', { type: 'button', 'data-testid': 'ai-enable' }, icon(Sparkles, 14), 'Ativar');
      btn.onclick = async () => {
        if (!consent.checked) return toast('Marque a autorização de envio para ativar.', 'error');
        if (!key.value.trim() && !st.hasKey) return toast('Informe sua chave de API.', 'error');
        try {
          await api.assistConfigure(key.value, true);
          await render();
        } catch (e) { toast(e.message, 'error'); }
      };
      box.replaceChildren(
        h('div.card-sub', {}, 'Desativado. Para tirar dúvidas livres (LaTeX, ABNT), use sua própria chave da API Claude. Nada é enviado sem você revisar e confirmar.'),
        key,
        h('label.check', {}, consent, 'Autorizo enviar ao serviço Claude (Anthropic) apenas a pergunta e o trecho que eu aprovar.'),
        h('div', {}, btn));
      return;
    }
    const q = h('textarea.ai-q', { rows: 3, placeholder: 'Ex.: Como faço uma tabela com células mescladas?', 'data-testid': 'ai-question' });
    const inc = h('input', { type: 'checkbox', checked: true, 'data-testid': 'ai-include' });
    const out = h('div.ai-out', { 'data-testid': 'ai-out' });
    const review = h('button.btn', { type: 'button', 'data-testid': 'ai-review' }, 'Revisar envio');
    const off = h('button.btn-ghost', { type: 'button', 'data-testid': 'ai-disable' }, 'Desativar IA e apagar chave');
    off.onclick = async () => { await api.assistDisable(); await render(); };
    review.onclick = async () => {
      if (!q.value.trim()) return toast('Escreva sua pergunta.', 'error');
      const excerpt = inc.checked ? hooks.excerpt() : '';
      const p = await api.assistPreview(q.value, excerpt);
      const send = h('button.btn-primary', { type: 'button', 'data-testid': 'ai-send' }, icon(Sparkles, 14), 'Enviar');
      const cancel = h('button.btn', { type: 'button', onclick: () => out.replaceChildren() }, 'Cancelar');
      send.onclick = async () => {
        send.disabled = true;
        send.lastChild.textContent = 'Aguardando resposta…';
        try {
          const ans = await api.assistAsk(q.value, excerpt);
          out.replaceChildren(answerView(ans.text, hooks));
        } catch (e) {
          toast(e.message, 'error');
          send.disabled = false;
          send.lastChild.textContent = 'Enviar';
        }
      };
      out.replaceChildren(
        h('div.card-sub', {}, `Será enviado ao modelo ${st.model} (com as instruções fixas do OverTex):`),
        h('pre.ai-preview', { 'data-testid': 'ai-preview' }, p.message),
        h('details', {}, h('summary.card-sub', {}, 'Instruções fixas do OverTex'), h('pre.ai-preview', {}, p.system)),
        h('div.ai-actions', {}, cancel, send));
    };
    box.replaceChildren(q,
      h('label.check', {}, inc, 'Incluir o trecho ao redor do cursor'),
      h('div.ai-actions', {}, off, h('div.spacer'), review),
      out);
  };
  render().catch((e) => box.replaceChildren(h('div.error-text', {}, e.message)));
  return box;
}

/** Resposta: texto + blocos de código com botão "Inserir no texto". */
function answerView(text, hooks) {
  const parts = text.split(/```(?:latex|tex)?\n?([\s\S]*?)```/g);
  return h('div.ai-answer', { 'data-testid': 'ai-answer' }, ...parts.map((p, i) => {
    if (i % 2 === 0) return p.trim() ? h('div.ai-text', {}, p.trim()) : null;
    const ins = h('button.btn-ghost.fix-btn', { type: 'button', 'data-testid': 'ai-insert' }, 'Inserir no texto');
    ins.onclick = () => void hooks.insert(p.trim());
    return h('div.ai-code', {}, h('pre', {}, p.trim()), ins);
  }));
}
