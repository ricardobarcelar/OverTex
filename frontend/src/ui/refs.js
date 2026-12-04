// Bibliografia, citações e referências cruzadas (S08).
import { BookMarked, Check, Link, Link2, Plus, RefreshCw, Search, TriangleAlert, Unlink, X } from '../../vendor/lucide.js';
import { api, desktop, isDesktop } from '../api.js';
import { debounce, h, icon, iconButton, toast } from './dom.js';

/** @typedef {import('../api.js').BibEntry} BibEntry */
/** @typedef {import('../api.js').Label} Label */
/** @typedef {import('../api.js').RefWarning} RefWarning */

const FIELDS = [['all', 'Tudo'], ['author', 'Autor'], ['title', 'Título'], ['year', 'Ano'], ['journal', 'Periódico']];

const stripTex = (s = '') => s.replace(/\\[a-zA-Z]+\s*/g, '').replace(/[{}]/g, '').trim();

/** "Silva, J. and Souza, M. and Lima, A." → "Silva et al." */
export function shortAuthors(a = '') {
  const names = stripTex(a).split(/\s+and\s+/i).filter(Boolean).map((n) => (n.includes(',') ? n.split(',')[0] : n.split(/\s+/).pop()).trim());
  if (!names.length) return '';
  if (names.length === 1) return names[0];
  if (names.length === 2) return `${names[0]} e ${names[1]}`;
  return `${names[0]} et al.`;
}

/** @param {BibEntry} e */
const venue = (e) => stripTex(e.fields.journal || e.fields.journaltitle || e.fields.booktitle || e.fields.publisher || e.fields.school || e.fields.institution || '');

/** Linha de referência. @param {BibEntry} e */
function entryView(e, ...actions) {
  const meta = [shortAuthors(e.fields.author || e.fields.editor), e.fields.year || (e.fields.date ?? '').slice(0, 4), venue(e)].filter(Boolean).join(' · ');
  return h('div.ref-item', { 'data-testid': 'ref-item', 'data-key': e.key },
    h('div.ref-text', {},
      h('div.ref-title', {}, stripTex(e.fields.title) || e.key),
      h('div.card-sub', {}, meta),
      h('div.ref-key', {}, e.key)),
    ...actions);
}

/** Campo de busca + filtro. Chama onChange(query, field). */
function searchBox(onChange, testid = 'ref-search') {
  const q = h('input', { type: 'search', placeholder: 'Buscar autor, título, ano…', 'data-testid': testid });
  const f = h('select', { 'data-testid': `${testid}-field`, title: 'Buscar em' }, ...FIELDS.map(([v, l]) => h('option', { value: v }, l)));
  const fire = debounce(() => onChange(q.value, f.value), 150);
  q.oninput = fire;
  f.onchange = fire;
  return h('div.ref-search', {}, icon(Search, 15), q, f);
}

/**
 * Painel lateral "Referências".
 * @param {string} project
 * @param {{cite: (keys: string[], inText: boolean) => void, open: (file: string, line: number) => void}} hooks
 */
export function referencesPanel(project, hooks) {
  const list = h('div.ref-list', { 'data-testid': 'ref-list' });
  const warns = h('div.ref-warnings', { 'data-testid': 'ref-warnings' });
  let query = '';
  let field = 'all';

  const load = async () => {
    const entries = await api.references(project, query, field);
    list.replaceChildren(...(entries.length
      ? entries.map((e) => entryView(e,
          h('div.ref-actions', {},
            h('button.btn-ghost', { type: 'button', title: 'Citar entre parênteses', 'data-testid': 'ref-cite', onclick: () => hooks.cite([e.key], false) }, 'Citar'),
            h('button.btn-ghost', { type: 'button', title: 'Citar com o autor no texto', 'data-testid': 'ref-cite-text', onclick: () => hooks.cite([e.key], true) }, 'No texto'))))
      : [h('div.card-sub', { style: 'padding:8px' }, query ? 'Nada encontrado.' : 'Nenhuma referência ainda.')]));
    const ws = await api.checkReferences(project).catch(() => []);
    warns.replaceChildren(...ws.map((w) =>
      h('button.tree-item.ref-warning', { type: 'button', 'data-testid': 'ref-warning', onclick: () => hooks.open(w.file, w.line) },
        icon(TriangleAlert, 14),
        h('span.label', {}, `${w.kind === 'cite' ? 'Citação sem referência' : 'Referência sem rótulo'}: ${w.key}`))));
  };

  // S22: .bib vinculado (Zotero/Mendeley)
  const linkBox = h('div.link-bib', { 'data-testid': 'link-bib' });
  /** @param {import('../api.js').LinkedBib} lb */
  const renderLink = (lb) => {
    if (!lb?.source) {
      linkBox.replaceChildren();
      return;
    }
    const when = lb.synced && !lb.synced.startsWith('0001') ? new Date(lb.synced).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' }) : '—';
    linkBox.replaceChildren(
      h('div.link-bib-src', { title: lb.source }, icon(Link, 13), lb.source.split(/[\\/]/).pop()),
      h('div.card-sub', { 'data-testid': 'link-bib-status' }, lb.error ? lb.error : `→ ${lb.target} · sincronizado às ${when}`),
      h('div.link-bib-actions', {},
        h('button.btn-ghost', {
          type: 'button', 'data-testid': 'link-bib-sync', title: 'Copiar de novo o arquivo vinculado',
          onclick: async () => {
            try {
              renderLink(await api.syncBib(project));
              load();
            } catch (e) {
              toast(e.message, 'error');
            }
          },
        }, icon(RefreshCw, 14), 'Sincronizar'),
        h('button.btn-ghost', {
          type: 'button', 'data-testid': 'link-bib-unlink', title: 'Parar de sincronizar (a cópia no projeto fica)',
          onclick: async () => { await api.unlinkBib(project); renderLink(null); },
        }, icon(Unlink, 14), 'Desvincular')));
  };
  const sync = () => api.syncBib(project).then(renderLink).catch((e) => api.getProject(project).then((p) => renderLink(p.linkedBib)).catch(() => toast(e.message, 'error')));

  const el = h('div.refs-panel', {},
    searchBox((q, f) => { query = q; field = f; load(); }),
    h('div.side-actions', {},
      h('button.btn-ghost', {
        type: 'button', 'data-testid': 'ref-add',
        onclick: async () => { if (await openAddReferenceDialog(project)) load(); },
      }, icon(Plus, 15), 'Adicionar referência'),
      h('button.btn-ghost', {
        type: 'button', 'data-testid': 'link-bib-open', title: 'Usar a biblioteca do Zotero ou Mendeley',
        onclick: async () => {
          const lb = await openLinkBibDialog(project);
          if (lb) { renderLink(lb); load(); }
        },
      }, icon(Link, 15), 'Zotero/Mendeley')),
    linkBox, list, warns);
  void sync();
  return { el, refresh: load };
}

/**
 * Vincular .bib externo (S22).
 * @param {string} project
 * @returns {Promise<import('../api.js').LinkedBib|null>}
 */
function openLinkBibDialog(project) {
  return new Promise((resolve) => {
    const path = h('input', { type: 'text', placeholder: '/home/voce/Zotero/minha-biblioteca.bib', 'data-testid': 'link-bib-path' });
    const err = h('div.error-text');
    const done = (v) => { backdrop.remove(); resolve(v); };
    const link = async () => {
      try {
        done(await api.linkBib(project, path.value));
        toast('Bibliografia vinculada.');
      } catch (e) {
        err.textContent = e.message;
      }
    };
    const backdrop = h('div.backdrop', { 'data-testid': 'link-bib-dialog', onclick: (e) => e.target === backdrop && done(null) },
      h('div.dialog.dialog-sm', { role: 'dialog', 'aria-label': 'Vincular bibliografia' },
        h('div.dialog-head', {}, icon(Link, 16), ' Vincular Zotero / Mendeley', h('div.spacer'), iconButton(X, 'Fechar', () => done(null))),
        h('div.prefs-body', {},
          h('div.card-sub', {}, 'O OverTex copia o arquivo .bib para o projeto ao abrir, antes de compilar e no botão Sincronizar. Assim as referências que você adiciona no Zotero/Mendeley aparecem aqui. O .bib atual do projeto é substituído (a versão anterior fica no Histórico).'),
          h('ul.howto', {},
            h('li', {}, h('strong', {}, 'Zotero: '), 'instale o complemento Better BibTeX; clique com o botão direito na coleção → Exportar coleção → formato Better BibTeX, marque "Manter atualizado".'),
            h('li', {}, h('strong', {}, 'Mendeley: '), 'Ferramentas → Opções → BibTeX → "Ativar sincronização com BibTeX" e escolha a pasta.')),
          h('label.pref-row', {}, h('span', {}, 'Arquivo .bib'), path,
            isDesktop() ? h('button.btn', {
              type: 'button', 'data-testid': 'link-bib-pick',
              onclick: async () => { const p = await desktop.pickBib(); if (p) path.value = p; },
            }, 'Escolher…') : null),
          err),
        h('div.dialog-foot', {}, h('div.spacer'),
          h('button.btn', { type: 'button', onclick: () => done(null) }, 'Cancelar'),
          h('button.btn-primary', { type: 'button', 'data-testid': 'link-bib-ok', onclick: link }, 'Vincular'))));
    path.addEventListener('keydown', (e) => e.key === 'Enter' && link());
    backdrop.addEventListener('keydown', (e) => e.key === 'Escape' && done(null));
    document.body.append(backdrop);
    path.focus();
  });
}

/**
 * Diálogo de citação (botão Citação). Seleção múltipla + modo.
 * @param {string} project
 * @returns {Promise<string|null>} comando LaTeX pronto
 */
export function openCiteDialog(project) {
  return new Promise(async (resolve) => {
    const style = await api.citeCommands(project);
    const selected = new Set();
    let inText = false;
    const list = h('div.ref-list.tall', { 'data-testid': 'cite-list' });
    const insertBtn = h('button.btn-primary', { type: 'button', 'data-testid': 'cite-insert', disabled: true }, 'Inserir citação');
    const preview = h('code.cite-preview', { 'data-testid': 'cite-preview' });

    const cmd = () => `${inText ? style.inText : style.paren}{${[...selected].join(',')}}`;
    const update = () => {
      insertBtn.disabled = !selected.size;
      preview.textContent = selected.size ? cmd() : '';
    };
    const load = async (q = '', f = 'all') => {
      const entries = await api.references(project, q, f);
      list.replaceChildren(...entries.map((e) => {
        const row = entryView(e, h('span.ref-check', {}, icon(Check, 16)));
        row.classList.toggle('selected', selected.has(e.key));
        row.onclick = () => {
          if (selected.has(e.key)) selected.delete(e.key);
          else selected.add(e.key);
          row.classList.toggle('selected', selected.has(e.key));
          update();
        };
        return row;
      }));
    };
    const close = (v) => {
      backdrop.remove();
      document.removeEventListener('keydown', onKey);
      resolve(v);
    };
    const onKey = (e) => e.key === 'Escape' && close(null);
    document.addEventListener('keydown', onKey);

    const modeBtns = [[false, 'Entre parênteses'], [true, 'Autor no texto']].map(([v, l]) => {
      const b = h('button', { type: 'button', 'aria-pressed': String(v === inText), 'data-testid': v ? 'cite-mode-text' : 'cite-mode-paren' }, l);
      b.onclick = () => {
        inText = v;
        modeBtns.forEach((x) => x.setAttribute('aria-pressed', String(x === b)));
        update();
      };
      return b;
    });
    insertBtn.onclick = () => close(cmd());

    const backdrop = h('div.backdrop', { 'data-testid': 'cite-dialog' },
      h('div.dialog.narrow', { role: 'dialog', 'aria-label': 'Inserir citação' },
        h('div.dialog-head', {}, 'Inserir citação', h('div.spacer'), iconButton(X, 'Fechar', () => close(null))),
        h('div.dialog-body.single', {},
          searchBox((q, f) => load(q, f), 'cite-search'),
          list,
          h('div.row', { style: 'display:flex;gap:10px;align-items:center;margin-top:10px' },
            h('div.segmented', {}, ...(style.inText === style.paren ? [] : modeBtns)),
            h('div.spacer'),
            h('button.btn-ghost', {
              type: 'button', 'data-testid': 'cite-new',
              onclick: async () => {
                const e = await openAddReferenceDialog(project);
                if (e) { selected.add(e.key); await load(); update(); }
              },
            }, icon(Plus, 15), 'Nova referência'))),
        h('div.dialog-foot', {}, preview, h('div.spacer'),
          h('button.btn', { type: 'button', onclick: () => close(null) }, 'Cancelar'),
          insertBtn)));
    document.body.append(backdrop);
    await load();
    update();
    setTimeout(() => backdrop.querySelector('input')?.focus());
  });
}

// ---------- adicionar referência ----------

const TYPES = [
  ['article', 'Artigo de periódico', ['author', 'title', 'journal', 'year', 'volume', 'number', 'pages', 'doi', 'url']],
  ['book', 'Livro', ['author', 'title', 'edition', 'address', 'publisher', 'year', 'isbn']],
  ['incollection', 'Capítulo de livro', ['author', 'title', 'booktitle', 'editor', 'address', 'publisher', 'year', 'pages']],
  ['inproceedings', 'Artigo em anais/evento', ['author', 'title', 'booktitle', 'address', 'publisher', 'year', 'pages', 'doi']],
  ['phdthesis', 'Tese (doutorado)', ['author', 'title', 'school', 'address', 'year']],
  ['mastersthesis', 'Dissertação (mestrado)', ['author', 'title', 'school', 'address', 'year']],
  ['techreport', 'Relatório técnico', ['author', 'title', 'institution', 'number', 'address', 'year']],
  ['misc', 'Site / outro', ['author', 'title', 'url', 'urlaccessdate', 'year', 'note']],
];
const LABELS = {
  author: 'Autores (um por linha: Sobrenome, Nome)', title: 'Título', journal: 'Periódico', year: 'Ano', volume: 'Volume',
  number: 'Número', pages: 'Páginas (ex.: 10--25)', doi: 'DOI', url: 'Endereço (URL)', edition: 'Edição', address: 'Local (cidade)',
  publisher: 'Editora', isbn: 'ISBN', booktitle: 'Título do livro/evento', editor: 'Organizadores', school: 'Instituição',
  institution: 'Instituição', urlaccessdate: 'Acesso em (ex.: 10 mar. 2026)', note: 'Observação',
};

/**
 * Diálogo "Adicionar referência": formulário, colar BibTeX ou DOI.
 * @param {string} project
 * @returns {Promise<BibEntry|null>} entrada gravada (ou 1ª importada)
 */
export function openAddReferenceDialog(project) {
  return new Promise((resolve) => {
    let type = 'article';
    /** @type {Record<string, string>} */
    let values = {};
    const err = h('div.error-text', { 'data-testid': 'ref-error' });
    const form = h('div.opts.ref-form');
    const typeSel = h('select', { 'data-testid': 'ref-type' }, ...TYPES.map(([v, l]) => h('option', { value: v }, l)));

    const renderForm = () => {
      const fields = TYPES.find((t) => t[0] === type)[2];
      form.replaceChildren(...fields.map((f) => {
        const multi = f === 'author' || f === 'editor';
        const input = multi
          ? h('textarea', { rows: 3, 'data-testid': `ref-${f}` })
          : h('input', { type: 'text', 'data-testid': `ref-${f}` });
        input.value = multi ? (values[f] ?? '').split(/\s+and\s+/i).join('\n') : (values[f] ?? '');
        input.oninput = () => (values[f] = multi ? input.value.split('\n').map((x) => x.trim()).filter(Boolean).join(' and ') : input.value);
        return h('div', { class: `field${f === 'title' || multi ? ' wide' : ''}` }, h('label', {}, LABELS[f] ?? f), input);
      }));
    };
    typeSel.onchange = () => { type = typeSel.value; renderForm(); };

    const pasteArea = h('textarea.eq-input', { rows: 10, placeholder: '@article{chave,\n  author = {...},\n  title = {...},\n  ...\n}', 'data-testid': 'ref-bibtex' });
    const doiIn = h('input', { type: 'text', placeholder: '10.1000/xyz123 ou https://doi.org/…', 'data-testid': 'ref-doi' });

    const panes = {
      form: h('div', {}, h('div.field', { style: 'max-width:320px;margin-bottom:10px' }, h('label', {}, 'Tipo'), typeSel), form),
      paste: h('div', {}, h('div.card-sub', { style: 'margin-bottom:6px' }, 'Cole uma ou mais referências em BibTeX (Google Acadêmico, editoras e periódicos oferecem esse formato).'), pasteArea),
      doi: h('div', {},
        h('div.card-sub', { style: 'margin-bottom:6px' }, 'Informe o DOI: os dados são buscados na internet (doi.org) e preenchidos no formulário para você conferir.'),
        h('div.row', { style: 'display:flex;gap:8px' }, doiIn,
          h('button.btn', { type: 'button', 'data-testid': 'ref-doi-search', onclick: () => fromDOI() }, icon(Search, 15), 'Buscar'))),
    };
    let tab = 'form';
    const body = h('div');
    const tabBtns = [['form', 'Formulário'], ['paste', 'Colar BibTeX'], ['doi', 'DOI']].map(([k, l]) => {
      const b = h('button', { type: 'button', role: 'tab', 'data-testid': `ref-tab-${k}` }, l);
      b.onclick = () => selectTab(k);
      return b;
    });
    const selectTab = (k) => {
      tab = k;
      tabBtns.forEach((b, i) => b.setAttribute('aria-selected', String(['form', 'paste', 'doi'][i] === k)));
      body.replaceChildren(panes[k]);
      saveBtn.textContent = k === 'paste' ? 'Importar' : 'Salvar referência';
      saveBtn.hidden = k === 'doi';
      err.textContent = '';
    };

    const fromDOI = async () => {
      err.textContent = '';
      try {
        const e = await api.lookupDOI(doiIn.value);
        type = TYPES.some((t) => t[0] === e.type) ? e.type : 'misc';
        typeSel.value = type;
        values = { ...e.fields };
        renderForm();
        selectTab('form');
        toast('Dados do DOI preenchidos. Confira e salve.');
      } catch (e) {
        err.textContent = e.message;
      }
    };

    const saveBtn = h('button.btn-primary', { type: 'button', 'data-testid': 'ref-save' }, 'Salvar referência');
    saveBtn.onclick = async () => {
      err.textContent = '';
      try {
        if (tab === 'paste') {
          const keys = await api.importBibTeX(project, pasteArea.value);
          toast(`${keys.length} referência(s) importada(s): ${keys.join(', ')}`);
          close({ type: 'misc', key: keys[0], fields: {} });
        } else {
          const e = await api.addReference(project, { type, key: '', fields: values });
          toast(`Referência salva: ${e.key}`);
          close(e);
        }
      } catch (e) {
        err.textContent = e.message;
      }
    };

    const close = (v) => {
      backdrop.remove();
      document.removeEventListener('keydown', onKey);
      resolve(v);
    };
    const onKey = (e) => e.key === 'Escape' && close(null);
    document.addEventListener('keydown', onKey);

    const backdrop = h('div.backdrop', { 'data-testid': 'ref-dialog' },
      h('div.dialog.narrow', { role: 'dialog', 'aria-label': 'Adicionar referência' },
        h('div.dialog-head', {}, icon(BookMarked, 17), h('span', { style: 'margin-left:8px' }, 'Adicionar referência'), h('div.spacer'), iconButton(X, 'Fechar', () => close(null))),
        h('div.tabs', { role: 'tablist', style: 'padding:8px 16px 0' }, ...tabBtns),
        h('div.dialog-body.single', {}, body, err),
        h('div.dialog-foot', {},
          h('button.btn', { type: 'button', onclick: () => close(null) }, 'Cancelar'),
          saveBtn)));
    document.body.append(backdrop);
    renderForm();
    selectTab('form');
  });
}

// ---------- referência cruzada ----------

const KIND_NAMES = { figure: 'Figuras', table: 'Tabelas', equation: 'Equações', chapter: 'Capítulos', section: 'Seções', other: 'Outros' };

/**
 * Diálogo de referência cruzada: escolhe um rótulo e devolve o texto LaTeX.
 * @param {string} project
 * @returns {Promise<string|null>}
 */
export function openCrossRefDialog(project) {
  return new Promise(async (resolve) => {
    /** @type {Label[]} */
    const labels = await api.labels(project);
    const list = h('div.ref-list.tall', { 'data-testid': 'xref-list' });
    const filter = h('input', { type: 'search', placeholder: 'Filtrar rótulos…', 'data-testid': 'xref-filter' });

    const render = () => {
      const q = filter.value.toLowerCase();
      const shown = labels.filter((l) => !q || `${l.key} ${l.context}`.toLowerCase().includes(q));
      const groups = Object.keys(KIND_NAMES).map((k) => [k, shown.filter((l) => l.kind === k)]).filter(([, ls]) => ls.length);
      list.replaceChildren(...(groups.length
        ? groups.flatMap(([k, ls]) => [
            h('div.side-title', { style: 'margin:10px 0 4px' }, KIND_NAMES[k]),
            ...ls.map((l) => h('button.tree-item.xref-item', {
              type: 'button', 'data-testid': 'xref-item', 'data-key': l.key, title: `${l.file}:${l.line}`,
              onclick: async () => close(await api.buildCrossRef(project, l.key)),
            }, icon(Link2, 14), h('span.label', {}, l.context || l.key), h('span.ref-key', {}, l.key)))])
        : [h('div.card-sub', { style: 'padding:8px' }, 'Nenhum rótulo. Dê um rótulo às figuras, tabelas e equações ao inseri-las.')]));
    };
    filter.oninput = render;

    const close = (v) => {
      backdrop.remove();
      document.removeEventListener('keydown', onKey);
      resolve(v);
    };
    const onKey = (e) => e.key === 'Escape' && close(null);
    document.addEventListener('keydown', onKey);

    const backdrop = h('div.backdrop', { 'data-testid': 'xref-dialog' },
      h('div.dialog.narrow', { role: 'dialog', 'aria-label': 'Referência cruzada' },
        h('div.dialog-head', {}, 'Referenciar figura, tabela, equação ou seção', h('div.spacer'), iconButton(X, 'Fechar', () => close(null))),
        h('div.dialog-body.single', {}, filter, list)));
    document.body.append(backdrop);
    render();
    setTimeout(() => filter.focus());
  });
}
