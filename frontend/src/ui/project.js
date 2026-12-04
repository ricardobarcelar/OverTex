// Tela de projeto (S01–S05): sumário/arquivos | editor | PDF.
import {
  ArrowLeft, Bold, BookOpen, Crosshair, FileDown, MessageSquarePlus, GraduationCap, Lightbulb, Link2, CircleX, File, FileText, Folder, Heading1, Heading2, Heading3, Image, Italic,
  History, List, ListOrdered, Minus, Omega, PanelLeft, PanelRight, Play, Plus, Puzzle, Quote, Sigma, Star, Table, TriangleAlert,
} from '../../vendor/lucide.js';
import { api, desktop, fileURL, IMAGE_EXT, isDesktop } from '../api.js';
import { debounce, h, icon, iconButton, toast } from './dom.js';
import { LatexEditor } from './editor.js';
import { PdfViewer } from './pdf.js';
import { openEquationDialog } from './equation-dialog.js';
import { openFigureDialog, uploadImages } from './figure-dialog.js';
import { openHistoryDialog } from './history-dialog.js';
import { fixButton, openTexpertDialog } from './texpert.js';
import { openPackagesDialog } from './packages-dialog.js';
import { openCiteDialog, openCrossRefDialog, referencesPanel } from './refs.js';
import { openSymbolPopover } from './symbols.js';
import { openTableDialog } from './table-dialog.js';
import { openWordCountDialog } from './wordcount-dialog.js';
import { searchPanel } from './search.js';
import { commentsPanel, openCommentDialog } from './review.js';
import { VisualEditor } from './visual.js';
import { themeButton } from './theme.js';
import { getPrefs, openPrefsDialog, prefsButton, setPrefs } from './prefs.js';

/** @typedef {import('../api.js').ProjectInfo} ProjectInfo */
/** @typedef {import('../api.js').FileNode} FileNode */
/** @typedef {import('../api.js').Issue} Issue */
/** @typedef {import('../api.js').CompileResult} CompileResult */

const TEXT_EXT = /\.(tex|bib|sty|cls|bst|bbx|cbx|txt|md)$/i;
const pref = {
  get: (k, d) => localStorage.getItem(`overtex.${k}`) ?? d,
  set: (k, v) => localStorage.setItem(`overtex.${k}`, v),
};
const pdfPathOf = (main) => `build/${main.split('/').pop().replace(/\.tex$/i, '')}.pdf`;

/**
 * @param {HTMLElement} root
 * @param {string} id
 * @returns {Promise<() => void>} função de limpeza
 */
export async function renderProject(root, id) {
  /** @type {ProjectInfo} */
  let info;
  try {
    info = await api.getProject(id);
  } catch (e) {
    toast(e.message, 'error');
    location.hash = '#/';
    return () => {};
  }

  // ---------- estado ----------
  /** @type {Map<string, string>} */
  const dirty = new Map();
  /** @type {FileNode[]} */
  let files = [];
  let compiling = false;
  let pendingCompile = false;
  let autoCompile = getPrefs().autoCompile;

  // ---------- elementos ----------
  const status = h('span', { 'data-testid': 'save-status' }, 'Pronto');
  const compileStatus = h('span', { 'data-testid': 'compile-status' });
  const tipEl = h('span.tip', { 'data-testid': 'texpert-tip' });
  const problemsBtn = h('button', { type: 'button', 'data-testid': 'problems-toggle' }, '');
  const fileName = h('span', { 'data-testid': 'current-file' });
  const makeMainBtn = h('button.btn-ghost', { type: 'button', 'data-testid': 'make-main', hidden: true },
    icon(Star, 13), 'Tornar principal');
  const fileLabel = h('div.file-label', {}, fileName, makeMainBtn);
  const editorHost = h('div.editor-host', { 'data-testid': 'editor' });
  const visualHost = h('div.visual-host', { 'data-testid': 'visual', hidden: true });
  /** @type {'code'|'visual'} */
  let mode = 'code';
  // painel de erros e avisos: minimizável e com altura ajustável (arrastar o topo)
  const problemsList = h('div.problems-list');
  const problemsTitle = h('span', {}, 'Erros e avisos');
  const minimizeBtn = h('button.btn-round', {
    type: 'button', 'data-testid': 'problems-minimize', title: 'Minimizar', 'aria-label': 'Minimizar erros e avisos',
    onclick: () => showProblems(false, true),
  }, icon(Minus, 14));
  const problemsHead = h('div.problems-head', { title: 'Arraste para mudar a altura' }, problemsTitle, h('div.spacer'), minimizeBtn);
  const problems = h('div.problems.hidden', { 'data-testid': 'problems' }, problemsHead, problemsList);
  // alerta amarelo flutuante: aparece com o painel minimizado e o reabre
  const problemsPill = h('button.problems-pill', {
    type: 'button', 'data-testid': 'problems-pill', hidden: true, title: 'Mostrar erros e avisos',
    onclick: () => showProblems(true, true),
  });
  const savedH = Number(localStorage.getItem('overtex.problemsHeight'));
  if (savedH > 0) problems.style.height = `${savedH}px`;
  /** Fechado pelo usuário: não reabre sozinho a cada compilação. */
  let problemsClosed = false;
  /** @param {boolean} show @param {boolean} [byUser] */
  const showProblems = (show, byUser = false) => {
    problems.classList.toggle('hidden', !show);
    if (byUser) problemsClosed = !show;
    problemsPill.hidden = show || !shownIssues.length;
    problemsBtn.title = show ? 'Esconder erros e avisos' : 'Mostrar erros e avisos';
  };
  problemsHead.addEventListener('pointerdown', (e) => {
    if (/** @type {HTMLElement} */ (e.target).closest('button')) return;
    e.preventDefault();
    const startY = e.clientY;
    const startH = problems.getBoundingClientRect().height;
    const maxH = (problems.parentElement?.getBoundingClientRect().height ?? 600) * 0.8;
    /** @param {PointerEvent} ev */
    const move = (ev) => { problems.style.height = `${Math.round(Math.min(maxH, Math.max(60, startH - (ev.clientY - startY))))}px`; };
    const up = () => {
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', up);
      localStorage.setItem('overtex.problemsHeight', String(parseInt(problems.style.height, 10) || 0));
    };
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', up);
  });
  const wordBtn = h('button.btn-ghost', { type: 'button', 'data-testid': 'export-word', title: 'Exportar para Word (.docx)' }, icon(FileDown, 15), 'Word');
  const pdf = new PdfViewer({
    download: () => void downloadPDF(),
    extra: [wordBtn],
    // S17: duplo clique no PDF → arquivo e linha
    onPick: async (page, x, y) => {
      try {
        const src = await api.syncToSource(id, page, x, y);
        await openFile(src.file);
        act.gotoLine(src.line);
      } catch (e) {
        toast(e.message, 'error');
      }
    },
  });
  /** S17: mostra no PDF o trecho do cursor. */
  const showInPDF = async () => {
    const line = mode === 'visual' ? visual.currentLine() : editor.view.state.doc.lineAt(editor.view.state.selection.main.head).number;
    try {
      const box = await api.syncToPDF(id, editor.path, line);
      if (pdfPane.classList.contains('collapsed')) togglePane(pdfPane, 'pdf', pdfBtn);
      pdf.showBox(box);
    } catch (e) {
      toast(e.message, 'error');
    }
  };
  const outlineBody = h('div', { 'data-testid': 'outline' });
  const filesBody = h('div', { 'data-testid': 'files' });

  /** @type {import('../api.js').Completions|null} */
  let completions = null;
  const wordsBtn = h('button', { type: 'button', 'data-testid': 'word-count', title: 'Contagem de palavras (detalhes)' }, '');
  const refreshWords = () => api.wordCount(id)
    .then((wc) => (wordsBtn.textContent = `${wc.total.toLocaleString('pt-BR')} palavras`))
    .catch(() => {});
  const refreshCompletions = () => api.completions(id).then((c) => (completions = c)).catch(() => {});
  const editor = new LatexEditor(editorHost, {
    completions: () => completions,
    onChange: (path, text) => {
      dirty.set(path, text);
      status.textContent = 'Editando…';
      autosave();
    },
    onSave: () => void compileNow(),
    onCursor: () => updateTip(),
    onBold: () => editor.wrap('\\textbf{', '}'),
    onItalic: () => editor.wrap('\\textit{', '}'),
  });

  // ---------- editor visual (S09) ----------
  const dirOf = (p) => (p.includes('/') ? p.slice(0, p.lastIndexOf('/') + 1) : '');
  const visual = new VisualEditor(visualHost, {
    onChange: () => {
      status.textContent = 'Editando…';
      visualAutoSync();
    },
    onSave: () => void compileNow(),
    onCursor: () => updateTip(),
    image: (p) => fileURL(id, dirOf(info.main) + p, false),
    edit: async (node) => {
      const spec = node.attrs.spec;
      let snip = null;
      if (node.type.name === 'table') snip = await openTableDialog(id, spec);
      else if (node.type.name === 'figure') snip = await openFigureDialog(id, { spec });
      else if (node.type.name === 'equation') snip = (await openEquationDialog(spec))?.snippet ?? null;
      if (!snip) return null;
      setTimeout(() => void ensurePackages(snip.packages ?? []));
      return (await api.visualParse(snip.latex)).content ?? [];
    },
    editMath: async (tex) => {
      const res = await openEquationDialog({ mode: 'inline', body: tex, label: '' });
      if (!res) return null;
      if (res.inline) return api.visualInline(res.snippet.latex);
      visual.insertNodes((await api.visualParse(res.snippet.latex)).content ?? []);
      setTimeout(() => void ensurePackages(res.snippet.packages ?? []));
      return [];
    },
  });
  /** Converte o visual em LaTeX e passa para o editor de código (que salva). */
  const visualSync = async () => {
    visualAutoSync.cancel();
    if (mode !== 'visual' || !visual.dirty) return;
    visual.dirty = false;
    const path = editor.path;
    const latex = await api.visualRender(visual.toJSON());
    if (editor.path === path && latex !== editor.text) editor.reload(path, latex);
  };
  const visualAutoSync = debounce(() => void visualSync(), 700);

  /** @param {'code'|'visual'} m */
  const setMode = async (m) => {
    if (m === 'visual') {
      if (!/\.tex$/i.test(editor.path)) return toast('O modo visual funciona em arquivos .tex.');
      try {
        visual.load(await api.visualParse(editor.text));
      } catch (e) {
        return toast(e.message, 'error');
      }
    } else {
      await visualSync();
    }
    mode = m;
    pref.set('mode', m);
    editorHost.hidden = m === 'visual';
    visualHost.hidden = m !== 'visual';
    modeCode.setAttribute('aria-pressed', String(m === 'code'));
    modeVisual.setAttribute('aria-pressed', String(m === 'visual'));
    (m === 'visual' ? visual : editor.view).focus();
    updateTip();
  };
  /** Troca o texto de um arquivo aberto (mudou no disco) nos dois editores. */
  const reloadText = async (path, text) => {
    editor.reload(path, text);
    if (mode === 'visual' && path === editor.path) visual.load(await api.visualParse(text));
  };

  /** Ações da barra de ferramentas nos dois modos. */
  const act = {
    heading: (cmd, latex) => (mode === 'visual' ? visual.setHeading(cmd) : editor.insertBlock(latex)),
    mark: (name, before) => (mode === 'visual' ? visual.toggle(name) : editor.wrap(before, '}')),
    list: (kind, latex) => (mode === 'visual' ? visual.makeList(kind) : editor.insertBlock(latex)),
    insertBlock: async (latex) => {
      if (mode !== 'visual') return editor.insertBlock(latex);
      visual.insertNodes((await api.visualParse(latex.replaceAll('‸', ''))).content ?? []);
    },
    insertText: async (latex) => {
      if (mode !== 'visual') return editor.insertText(latex);
      visual.insertInline(await api.visualInline(latex));
    },
    prefix: () => (mode === 'visual' ? '' : editor.prefix()),
    gotoLine: (line) => (mode === 'visual' ? visual.gotoLine(line) : editor.gotoLine(line)),
  };

  // ---------- salvar / compilar ----------
  const flush = async () => {
    await visualSync();
    autosave.cancel();
    const entries = [...dirty.entries()];
    dirty.clear();
    if (!entries.length) return;
    status.textContent = 'Salvando…';
    try {
      await Promise.all(entries.map(([p, t]) => api.writeFile(id, p, t)));
      status.textContent = 'Salvo';
      refreshOutline();
      refreshCompletions();
      refreshWords();
      if (pref.get('tab', '') === 'Referências') refs.refresh();
    } catch (e) {
      entries.forEach(([p, t]) => dirty.has(p) || dirty.set(p, t));
      status.textContent = 'Erro ao salvar';
      toast(e.message, 'error');
    }
  };
  const autosave = debounce(async () => {
    await flush();
    if (autoCompile) autoCompileSoon();
  }, 1000);
  const autoCompileSoon = debounce(() => void compileNow(), 2000);

  const isChapter = () => editor.path !== info.main && /\.tex$/i.test(editor.path);
  const compileNow = async () => {
    autoCompileSoon.cancel();
    if (compiling) return void (pendingCompile = true);
    compiling = true;
    compileBtn.disabled = true;
    compileStatus.className = '';
    compileStatus.textContent = 'Compilando…';
    try {
      await flush();
      let r = null;
      if (partialChk.checked && isChapter()) {
        try {
          r = await api.compilePartial(id, editor.path);
        } catch (e) {
          toast(e.message); // não é capítulo: compila tudo
        }
      }
      showResult(r ?? (await api.compile(id)));
    } catch (e) {
      compileStatus.textContent = 'Falha ao compilar';
      toast(e.message, 'error');
    } finally {
      compiling = false;
      compileBtn.disabled = false;
      if (pendingCompile) {
        pendingCompile = false;
        compileNow();
      }
    }
  };

  /** @param {CompileResult} r */
  const showResult = (r) => {
    if (r.missing) {
      compileStatus.className = 'bad';
      compileStatus.textContent = 'LaTeX não instalado';
      pdf.showMessage(r.message, { label: 'Instalar LaTeX', onclick: () => openPrefsDialog({ section: 'tools' }) });
      toast(r.message, 'error');
    } else {
      if (r.installed?.length) toast(`Pacote(s) LaTeX instalado(s): ${r.installed.join(', ')}`);
      compileStatus.className = r.ok ? 'ok' : 'bad';
      const engine = { pdflatex: 'pdfLaTeX', xelatex: 'XeLaTeX', lualatex: 'LuaLaTeX' }[r.engine] ?? r.engine;
      compileStatus.textContent = `${r.ok ? 'Compilado' : 'Com erros'}${r.partial ? ` (só ${r.partial.split('/').pop()})` : ''} · ${engine} · ${(r.durationMs / 1000).toFixed(1)}s`;
      compileStatus.title = 'Motor escolhido pelo OverTex conforme o modelo. Para forçar outro, ponha na 1ª linha do principal: % !TEX program = xelatex (ou pdflatex, lualatex)';
      if (r.pdf) pdf.load(fileURL(id, r.pdf)).catch(() => pdf.showMessage('Não foi possível abrir o PDF.'));
    }
    renderProblems(r.issues);
  };

  /** @type {Issue[]} */
  let shownIssues = [];
  /** @param {Issue[]} issues */
  const renderProblems = (issues) => {
    shownIssues = issues;
    const errs = issues.filter((i) => i.severity === 'error').length;
    const warns = issues.length - errs;
    problemsBtn.replaceChildren(icon(CircleX, 13), ` ${errs}  `, icon(TriangleAlert, 13), ` ${warns}`);
    problemsBtn.classList.toggle('has-errors', errs > 0);
    problemsTitle.textContent = `Erros e avisos (${issues.length})`;
    const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`;
    problemsPill.replaceChildren(icon(TriangleAlert, 14),
      [errs ? plural(errs, 'erro', 'erros') : '', warns ? plural(warns, 'aviso', 'avisos') : ''].filter(Boolean).join(' · '));
    const rows = issues.map((is) => {
      const hint = h('div.hint', {}, is.hint);
      const row = h('div', { class: `problem ${is.severity}`, 'data-testid': 'problem', onclick: () => gotoIssue(is) },
        icon(is.severity === 'error' ? CircleX : TriangleAlert, 16),
        h('div', {},
          h('div', {}, is.message),
          h('div.where', {}, `${is.file || info.main}${is.line ? `:${is.line}` : ''}`)),
        hint);
      return { row, hint };
    });
    problemsList.replaceChildren(...rows.map((r) => r.row));
    const located = issues.map((is) => ({ ...is, file: is.file || info.main }));
    editor.setIssues(located);
    showProblems(issues.length > 0 && (!problems.classList.contains('hidden') || (errs > 0 && !problemsClosed)));
    if (!issues.length) return;
    // S12: explicação do TeXpert + botão Corrigir
    api.advise(id, issues).then((advice) => {
      if (shownIssues !== issues) return;
      editor.setIssues(located.map((is, i) => ({ ...is, message: advice[i] ? `${advice[i].title}\n${advice[i].explanation}` : is.message })));
      advice.forEach((a, i) => rows[i].hint.replaceWith(h('div.advice', { 'data-testid': 'advice' },
        h('div', {}, icon(GraduationCap, 13), ' ', h('b', {}, a.title)),
        a.explanation ? h('div', {}, a.explanation) : null,
        a.fix ? fixButton(a.fix, applyFix) : null)));
    }).catch(() => {});
  };

  /** Relê do disco um arquivo aberto/guardado no editor. @param {string} path */
  const reloadFromDisk = async (path) => {
    if (editor.isCached(path)) await reloadText(path, await api.readFile(id, path));
  };
  /** @param {import('../api.js').Fix} fix */
  const applyFix = async (fix) => {
    if (fix.install) return installDep(fix.install);
    await flush();
    await api.applyFix(id, fix);
    await reloadFromDisk(fix.file || info.main);
    toast('Corrigido.');
    await refreshOutline();
    if (autoCompile) compileNow();
  };
  /**
   * S31: instala o que falta ao LaTeX (TinyTeX ou apt com janela de senha),
   * mostra o andamento no rodapé e compila de novo ao terminar.
   * @param {import('../api.js').Dep} dep
   */
  const installDep = async (dep) => {
    await api.installDep(dep.file ?? '', dep.program ?? '');
    compileStatus.className = '';
    compileStatus.textContent = `Instalando ${dep.name}…`;
    /** @type {import('../api.js').ToolsStatus} */
    let st;
    for (;;) {
      await new Promise((r) => setTimeout(r, 1000));
      st = await api.toolsStatus();
      if (!st.installing) break;
      if (st.progress) compileStatus.textContent = st.progress;
    }
    if (st.error) {
      compileStatus.className = 'bad';
      compileStatus.textContent = 'Instalação falhou';
      throw new Error(st.error);
    }
    toast(`Instalado: ${dep.name}. Compilando de novo…`);
    compileNow();
  };
  const updateTip = debounce(async () => {
    const st = editor.view.state;
    try {
      // S16 CA4: no visual, o contexto vem do bloco/nó onde está o cursor
      const tip = mode === 'visual' ? await api.tipVisual(visual.contextLatex()) : await api.tip(st.sliceDoc(0, st.selection.main.head));
      tipEl.title = tip;
      tipEl.replaceChildren(...(tip ? [icon(Lightbulb, 13), tip] : []));
    } catch { /* dica é opcional */ }
  }, 400);

  /** Baixar PDF (S15 CA4): desktop pergunta onde salvar; navegador baixa. */
  const downloadPDF = async () => {
    try {
      if (isDesktop()) {
        const saved = await desktop.savePDF(id);
        if (saved) toast(`PDF salvo em ${saved}`);
        return;
      }
      const url = fileURL(id, pdfPathOf(info.main));
      if (!(await fetch(url, { method: 'HEAD' })).ok) throw new Error('Ainda não há PDF: compile o documento primeiro.');
      const a = h('a', { href: url, download: `${info.name}.pdf`, hidden: true });
      document.body.append(a);
      a.click();
      a.remove();
    } catch (e) {
      toast(e.message, 'error');
    }
  };

  /** S21: exporta .docx; sem pandoc, oferece instalar. */
  const exportWord = async () => {
    wordBtn.disabled = true;
    const t = toast('Exportando para Word…');
    try {
      await flush();
      const rel = await api.exportWord(id);
      if (isDesktop()) {
        const saved = await desktop.saveFile(id, rel);
        if (saved) toast(`Word salvo em ${saved}`);
      } else {
        const a = h('a', { href: fileURL(id, rel), download: `${info.name}.docx`, hidden: true });
        document.body.append(a);
        a.click();
        a.remove();
      }
    } catch (e) {
      if (/falta o pandoc/.test(e.message)) {
        toast('Para exportar para Word o OverTex precisa do pandoc (gratuito).', 'error', {
          label: 'Instalar pandoc',
          onclick: async () => {
            try {
              await api.installTool('pandoc');
            } catch (err) {
              toast(err.message, 'error');
            }
            openPrefsDialog({ section: 'tools' });
          },
        });
      } else {
        toast(e.message, 'error');
      }
    } finally {
      t.remove();
      wordBtn.disabled = false;
    }
  };
  wordBtn.onclick = () => void exportWord();

  /** @param {Issue} is */
  const gotoIssue = async (is) => {
    const file = is.file && files.some((f) => f.path === is.file) ? is.file : info.main;
    await openFile(file);
    if (mode === 'visual') await setMode('code'); // erro LaTeX: mostra a linha exata
    if (is.line) editor.gotoLine(is.line);
  };

  // ---------- arquivos ----------
  /** @param {string} path */
  const openFile = async (path) => {
    if (editor.path === path) return;
    await visualSync();
    if (!editor.isCached(path)) {
      try {
        editor.open(path, await api.readFile(id, path));
      } catch (e) {
        return toast(e.message, 'error');
      }
    } else editor.open(path, '');
    fileName.textContent = path;
    makeMainBtn.hidden = path === info.main || !/\.tex$/i.test(path);
    partialLbl.hidden = !isChapter();
    pref.set(`last.${id}`, path);
    renderFiles();
    if (mode === 'visual') {
      if (/\.tex$/i.test(path)) visual.load(await api.visualParse(editor.text));
      else await setMode('code');
    }
  };

  makeMainBtn.onclick = async () => {
    try {
      await flush();
      info = await api.setMainFile(id, editor.path);
      makeMainBtn.hidden = true;
      renderFiles();
      refreshOutline();
      toast(`Arquivo principal: ${info.main}`);
      if (autoCompile) compileNow();
    } catch (e) {
      toast(e.message, 'error');
    }
  };

  // S10: depois de restaurar, recarrega o arquivo aberto e esquece os demais.
  const afterRestore = async () => {
    dirty.clear();
    editor.dropCache();
    await refreshFiles();
    const cur = editor.path;
    if (cur && files.some((f) => f.path === cur)) await reloadText(cur, await api.readFile(id, cur));
    else await openFile(info.main);
    dirty.delete(cur);
    status.textContent = 'Salvo';
    await refreshOutline();
    if (autoCompile) autoCompileSoon();
  };

  const refreshFiles = async () => {
    files = await api.listFiles(id);
    renderFiles();
  };

  const renderFiles = () => {
    const input = h('input', { type: 'text', placeholder: 'capitulos/novo.tex', 'data-testid': 'new-file-name', hidden: true });
    const create = async () => {
      if (!input.value.trim()) return void (input.hidden = true);
      try {
        const p = await api.createFile(id, input.value);
        await refreshFiles();
        await openFile(p);
      } catch (e) {
        toast(e.message, 'error');
      }
    };
    input.onkeydown = (e) => {
      if (e.key === 'Enter') create();
      if (e.key === 'Escape') input.hidden = true;
    };
    filesBody.replaceChildren(
      h('div.side-actions', {},
        h('button.btn-ghost', {
          type: 'button', 'data-testid': 'new-file',
          onclick: () => { input.hidden = false; input.focus(); },
        }, icon(Plus, 15), 'Novo arquivo'),
        input),
      ...files.map((f) => {
        const depth = f.path.split('/').length - 1;
        const name = f.path.split('/').pop();
        const openable = !f.isDir && TEXT_EXT.test(f.path);
        const image = !f.isDir && IMAGE_EXT.test(f.path);
        const thumb = image && /\.(png|jpe?g)$/i.test(f.path)
          ? h('img.tree-thumb', { src: fileURL(id, f.path, false), alt: '', loading: 'lazy' })
          : icon(f.isDir ? Folder : f.path.endsWith('.tex') ? FileText : File, 15);
        return h('button', {
          class: `tree-item${f.path === editor.path ? ' active' : ''}`, type: 'button',
          style: `padding-left:${8 + depth * 14}px`, 'data-path': f.path, 'data-testid': 'file-item',
          disabled: !f.isDir && !openable && !image,
          title: image ? 'Inserir esta imagem como figura' : f.path,
          onclick: () => (openable ? openFile(f.path) : image ? insertFigure(f.path) : null),
        },
        thumb,
        h('span.label', {}, name),
        f.path === info.main ? h('span.badge', { 'data-testid': 'main-badge' }, 'principal') : null);
      }));
  };

  // ---------- referências (S08) ----------
  /** @type {Promise<import('../api.js').CiteStyle>|null} */
  let citeStyle = null;
  const refs = referencesPanel(id, {
    cite: async (keys, inText) => {
      const st = await (citeStyle ??= api.citeCommands(id));
      await act.insertText(`${inText ? st.inText : st.paren}{${keys.join(',')}}`);
    },
    open: async (file, line) => { await openFile(file); act.gotoLine(line); },
  });

  // ---------- sumário ----------
  const refreshOutline = async () => {
    let outline = [];
    try {
      outline = await api.outline(id);
    } catch {
      outline = [];
    }
    const min = Math.min(...outline.map((s) => s.level), 9);
    /** S25: arrastar um item sobre outro do mesmo nível move a seção. */
    let dragging = null;
    const item = (s) => {
      const b = h('button', {
        class: `tree-item outline-item lvl-${s.level}`, type: 'button', title: `${s.file}:${s.line} — arraste para reordenar`,
        style: `padding-left:${8 + (s.level - min) * 14}px`, 'data-testid': 'outline-item', draggable: 'true',
        onclick: async () => { await openFile(s.file); act.gotoLine(s.line); },
      }, h('span.label', {}, s.title));
      b.addEventListener('dragstart', (e) => {
        dragging = s;
        e.dataTransfer.effectAllowed = 'move';
        e.dataTransfer.setData('text/plain', s.title);
      });
      b.addEventListener('dragend', () => { dragging = null; });
      b.addEventListener('dragover', (e) => {
        if (!dragging || dragging === s || dragging.level !== s.level) return;
        e.preventDefault();
        b.classList.add('drop-before');
      });
      b.addEventListener('dragleave', () => b.classList.remove('drop-before'));
      b.addEventListener('drop', async (e) => {
        b.classList.remove('drop-before');
        const src = dragging;
        if (!src || src.level !== s.level) return;
        e.preventDefault();
        try {
          await flush();
          const changed = await api.moveSection(id, src.file, src.line, s.file, s.line);
          if (changed && editor.isCached(changed)) await reloadText(changed, await api.readFile(id, changed));
          toast(`“${src.title}” movido para antes de “${s.title}”.`);
        } catch (err) {
          toast(err.message, 'error');
        }
        await refreshOutline();
      });
      return b;
    };
    outlineBody.replaceChildren(...(outline.length
      ? outline.map(item)
      : [h('div.card-sub', { style: 'padding:8px' }, 'Nenhum capítulo ou seção ainda.')]));
  };

  // ---------- barra de ferramentas ----------
  /** Garante pacotes no preâmbulo do principal e recarrega-o se aberto. */
  const ensurePackages = async (pkgs) => {
    if (!pkgs.length) return;
    await flush();
    const added = await api.ensurePackages(id, pkgs);
    if (added.length) {
      if (editor.isCached(info.main)) await reloadText(info.main, await api.readFile(id, info.main));
      toast(`Pacote(s) adicionado(s) ao preâmbulo: ${added.join(', ')}`);
    }
  };
  /** Insere bloco gerado pelo backend + pacotes necessários. */
  const insertSnippet = async (snip) => {
    if (!snip) return;
    await act.insertBlock(snip.latex);
    await ensurePackages(snip.packages);
  };

  /** Abre o assistente de figura (S06) e insere o resultado. */
  const insertFigure = async (preselect) => {
    const snip = await openFigureDialog(id, { preselect });
    await refreshFiles();
    await insertSnippet(snip);
  };

  // arrastar imagem p/ o editor → envia e abre o assistente (S06 CA4)
  editorHost.addEventListener('dragover', (e) => {
    if ([...(e.dataTransfer?.items ?? [])].some((i) => i.kind === 'file')) {
      e.preventDefault();
      editorHost.classList.add('drop-over');
    }
  });
  editorHost.addEventListener('dragleave', () => editorHost.classList.remove('drop-over'));
  editorHost.addEventListener('drop', async (e) => {
    const imgs = [...(e.dataTransfer?.files ?? [])].filter((f) => /\.(png|jpe?g|pdf|eps|svg)$/i.test(f.name));
    editorHost.classList.remove('drop-over');
    if (!imgs.length) return;
    e.preventDefault();
    e.stopPropagation();
    try {
      const paths = await uploadImages(id, imgs);
      await refreshFiles();
      await insertFigure(paths[paths.length - 1]);
    } catch (err) {
      toast(err.message, 'error');
    }
  }, true);

  // S23: Ctrl+V com imagem (print) → envia e abre o assistente de figura
  const pad = (n) => String(n).padStart(2, '0');
  const pastedName = (d = new Date()) =>
    `imagem-${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}-${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}.png`;
  /** @param {ClipboardEvent} e */
  const onPaste = async (e) => {
    const dt = e.clipboardData;
    const img = [...(dt?.items ?? [])].find((i) => i.kind === 'file' && /^image\/(png|jpe?g)$/.test(i.type))?.getAsFile();
    const hasText = Boolean(dt?.getData('text/plain'));
    if (!img && (hasText || !isDesktop())) return; // colar texto normal
    e.preventDefault();
    e.stopPropagation();
    try {
      let path = '';
      if (img) {
        const ext = img.type === 'image/png' ? 'png' : 'jpg';
        path = (await uploadImages(id, [new globalThis.File([img], pastedName().replace(/png$/, ext), { type: img.type })]))[0];
      } else {
        path = await desktop.pasteImage(id); // WebKitGTK: imagem lida pelo GTK
      }
      if (!path) return;
      await refreshFiles();
      await insertFigure(path);
    } catch (err) {
      toast(err.message, 'error');
    }
  };
  editorHost.addEventListener('paste', onPaste, true);
  visualHost.addEventListener('paste', onPaste, true);

  /** Assistente de equação (S07). */
  const insertEquation = async () => {
    const res = await openEquationDialog();
    if (!res) return;
    if (res.inline) await act.insertText(res.snippet.latex);
    else await act.insertBlock(res.snippet.latex);
    await ensurePackages(res.snippet.packages ?? []);
  };
  /** Símbolo da paleta: envolve em $…$ fora de modo matemático (S07 CA1). */
  const insertSymbol = async (sym) => {
    const math = await api.inMath(act.prefix());
    await act.insertText(math ? sym.latex : `$${sym.latex}$`);
    if (sym.package) await ensurePackages(['amsmath', sym.package]);
  };

  const tb = (ic, title, fn, testid) => {
    const b = iconButton(ic, title, fn);
    b.dataset.testid = testid;
    return b;
  };
  const symbolsBtn = () => toolbar.querySelector('[data-testid=tb-symbols]');
  const toolbar = h('div.toolbar', { role: 'toolbar', 'aria-label': 'Formatação' },
    tb(Heading1, 'Capítulo', () => act.heading('chapter', '\\chapter{‸Título do capítulo‸}\n'), 'tb-chapter'),
    tb(Heading2, 'Seção', () => act.heading('section', '\\section{‸Título da seção‸}\n'), 'tb-section'),
    tb(Heading3, 'Subseção', () => act.heading('subsection', '\\subsection{‸Título da subseção‸}\n'), 'tb-subsection'),
    h('span.sep'),
    tb(Bold, 'Negrito (Ctrl+B)', () => act.mark('bold', '\\textbf{'), 'tb-bold'),
    tb(Italic, 'Itálico (Ctrl+I)', () => act.mark('italic', '\\textit{'), 'tb-italic'),
    tb(List, 'Lista', () => act.list('itemize', '\\begin{itemize}\n  \\item ‸Primeiro item‸\n  \\item Segundo item\n\\end{itemize}\n'), 'tb-list'),
    tb(ListOrdered, 'Lista numerada', () => act.list('enumerate', '\\begin{enumerate}\n  \\item ‸Primeiro item‸\n  \\item Segundo item\n\\end{enumerate}\n'), 'tb-enum'),
    h('span.sep'),
    tb(Table, 'Tabela', async () => insertSnippet(await openTableDialog(id)), 'tb-table'),
    tb(Image, 'Figura', () => void insertFigure(), 'tb-figure'),
    tb(Sigma, 'Equação', () => void insertEquation(), 'tb-equation'),
    tb(Omega, 'Símbolos', () => openSymbolPopover(symbolsBtn(), (sym) => void insertSymbol(sym)), 'tb-symbols'),
    tb(Quote, 'Citação', async () => {
      const cmd = await openCiteDialog(id);
      if (cmd) await act.insertText(cmd);
      if (pref.get('tab', '') === 'Referências') refs.refresh();
    }, 'tb-cite'),
    tb(Link2, 'Referência cruzada (figura, tabela, equação, seção)', async () => {
      await flush();
      const txt = await openCrossRefDialog(id);
      if (txt) await act.insertText(txt);
    }, 'tb-xref'),
    h('span.sep'),
    tb(MessageSquarePlus, 'Comentário na margem (revisão)', async () => {
      const text = await openCommentDialog();
      if (!text) return;
      const snip = await api.commentSnippet(text);
      await act.insertText(snip.latex);
      await ensurePackages(snip.packages);
      if (pref.get('tab', '') === 'Comentários') setTimeout(() => comments.refresh(), 1500);
    }, 'tb-comment'),
    tb(Crosshair, 'Mostrar no PDF (Ctrl+Alt+J) — no PDF, clique duas vezes para voltar ao texto', () => void showInPDF(), 'tb-sync'),
  );

  // ---------- layout ----------
  const sidebar = h('div.pane.sidebar', { 'data-testid': 'sidebar' });
  const pdfPane = h('div.pane.pdf-pane', { 'data-testid': 'pdf-pane' }, pdf.el);
  sidebar.style.width = `${pref.get('w.sidebar', '260')}px`;
  pdfPane.style.width = `${pref.get('w.pdf', '520')}px`;
  if (pref.get('hide.sidebar', '0') === '1') sidebar.classList.add('collapsed');
  if (pref.get('hide.pdf', '0') === '1') pdfPane.classList.add('collapsed');

  const search = searchPanel(id, {
    open: (file, line) => void openFile(file).then(() => act.gotoLine(line)),
    beforeChange: flush,
    afterChange: async (changed) => {
      for (const f of changed) if (editor.isCached(f)) await reloadText(f, await api.readFile(id, f));
      refreshOutline();
    },
  });
  const comments = commentsPanel(id, {
    open: (file, line) => void openFile(file).then(() => act.gotoLine(line)),
    beforeChange: flush,
    afterChange: async (f) => { if (editor.isCached(f)) await reloadText(f, await api.readFile(id, f)); },
  });
  const tabs = { Sumário: outlineBody, Arquivos: filesBody, Referências: refs.el, Buscar: search.el, Comentários: comments.el };
  const tabBtn = (label, testid) =>
    h('button', { type: 'button', role: 'tab', 'data-testid': testid, onclick: () => selectTab(label) }, label);
  const tabBtns = [tabBtn('Sumário', 'tab-outline'), tabBtn('Arquivos', 'tab-files'), tabBtn('Referências', 'tab-refs'), tabBtn('Buscar', 'tab-search'), tabBtn('Comentários', 'tab-comments')];
  const tabBody = h('div.tab-body');
  const selectTab = (label) => {
    tabBtns.forEach((b) => b.setAttribute('aria-selected', String(b.textContent === label)));
    tabBody.replaceChildren(tabs[label] ?? outlineBody);
    pref.set('tab', label);
    if (label === 'Referências') refs.refresh();
    if (label === 'Comentários') comments.refresh();
  };
  sidebar.append(h('div.tabs', { role: 'tablist' }, ...tabBtns), tabBody);
  selectTab(pref.get('tab', 'Sumário'));

  const togglePane = (pane, key, btn) => {
    const hidden = pane.classList.toggle('collapsed');
    pref.set(`hide.${key}`, hidden ? '1' : '0');
    btn.setAttribute('aria-pressed', String(!hidden));
  };
  const sideBtn = iconButton(PanelLeft, 'Mostrar/ocultar painel lateral', () => togglePane(sidebar, 'sidebar', sideBtn));
  const pdfBtn = iconButton(PanelRight, 'Mostrar/ocultar PDF', () => togglePane(pdfPane, 'pdf', pdfBtn));
  sideBtn.setAttribute('aria-pressed', String(!sidebar.classList.contains('collapsed')));
  pdfBtn.setAttribute('aria-pressed', String(!pdfPane.classList.contains('collapsed')));

  const compileBtn = h('button.btn-primary', { type: 'button', 'data-testid': 'compile', title: 'Compilar (Ctrl+S)', onclick: () => compileNow() },
    icon(Play, 15), 'Compilar');
  const autoChk = h('input', { type: 'checkbox', checked: autoCompile, 'data-testid': 'autocompile' });
  // S26: compilar só o capítulo aberto
  const partialChk = h('input', { type: 'checkbox', 'data-testid': 'compile-partial' });
  partialChk.onchange = () => void compileNow();
  const partialLbl = h('label.toggle', { title: 'Compila só o capítulo aberto (mais rápido em teses grandes). Referências a outros capítulos ficam "??".', hidden: true }, partialChk, 'Só este capítulo');
  autoChk.onchange = () => setPrefs({ autoCompile: autoChk.checked });
  const modeCode = h('button', { type: 'button', 'aria-pressed': 'true', 'data-testid': 'mode-code', title: 'Ver e editar o LaTeX', onclick: () => setMode('code') }, 'Código');
  const modeVisual = h('button', { type: 'button', 'aria-pressed': 'false', 'data-testid': 'mode-visual', title: 'Editar como num editor de texto', onclick: () => setMode('visual') }, 'Visual');

  problemsBtn.onclick = () => showProblems(problems.classList.contains('hidden'), true);

  root.append(
    h('div.project', { 'data-testid': 'project-view' },
      h('div.topbar', {},
        iconButton(ArrowLeft, 'Voltar aos projetos', () => (location.hash = '#/'), undefined, 'btn-icon back'),
        sideBtn,
        icon(BookOpen, 16),
        h('span.title', { 'data-testid': 'project-title' }, info.name),
        h('div.segmented', {}, modeCode, modeVisual),
        h('div.spacer'),
        h('button.btn-ghost', {
          type: 'button', 'data-testid': 'packages', title: 'Recursos do documento (pacotes LaTeX)',
          onclick: async () => {
            await flush();
            await openPackagesDialog(id, async () => {
              if (editor.isCached(info.main)) await reloadText(info.main, await api.readFile(id, info.main));
            });
          },
        }, icon(Puzzle, 15), 'Recursos'),
        h('button.btn-ghost', {
          type: 'button', 'data-testid': 'texpert', title: 'TeXpert: revisão, correções e guias',
          onclick: () => openTexpertDialog(id, editor.path, {
            beforeChange: flush,
            applyFix,
            afterFixAll: async () => {
              await reloadFromDisk(editor.path);
              await refreshOutline();
              if (autoCompile) compileNow();
            },
            goto: (line) => act.gotoLine(line),
            excerpt: () => {
              const st = editor.view.state;
              const line = st.doc.lineAt(st.selection.main.head).number;
              const from = st.doc.line(Math.max(1, line - 20)).from;
              const to = st.doc.line(Math.min(st.doc.lines, line + 20)).to;
              return st.sliceDoc(from, to);
            },
            insert: async (latex) => {
              await act.insertBlock(latex.endsWith('\n') ? latex : `${latex}\n`);
              toast('Inserido no texto.');
            },
          }),
        }, icon(GraduationCap, 15), 'TeXpert'),
        h('button.btn-ghost', {
          type: 'button', 'data-testid': 'history', title: 'Histórico de versões',
          onclick: () => openHistoryDialog(id, {
            beforeChange: flush, onRestore: afterRestore,
            onDiffPDF: (rel) => {
              if (pdfPane.classList.contains('collapsed')) togglePane(pdfPane, 'pdf', pdfBtn);
              pdf.load(fileURL(id, rel)).catch(() => {});
              toast('PDF com diferenças: novo em azul, removido em vermelho. Compile para voltar ao PDF normal.', 'info', {
                label: 'Baixar', onclick: () => (isDesktop() ? desktop.saveFile(id, rel) : window.open(fileURL(id, rel))),
              });
            },
          }),
        }, icon(History, 15), 'Histórico'),
        h('label.toggle', { title: 'Compilar automaticamente ao salvar' }, autoChk, 'Auto'),
        partialLbl,
        compileBtn,
        pdfBtn,
        themeButton(),
        prefsButton()),
      h('div.workspace', {},
        sidebar,
        splitter(sidebar, 'left', 'w.sidebar', 180, 520),
        h('div.pane.editor-pane', {}, toolbar, fileLabel, editorHost, visualHost, problems, problemsPill),
        splitter(pdfPane, 'right', 'w.pdf', 280, 1400),
        pdfPane),
      h('div.statusbar', {}, status, compileStatus, tipEl, h('div.spacer'), wordsBtn, problemsBtn)));
  renderProblems([]);

  // ---------- carga inicial ----------
  await refreshFiles();
  void refreshCompletions();
  void refreshWords();
  wordsBtn.onclick = () => openWordCountDialog(id, { onGoto: (file, line) => void openFile(file).then(() => act.gotoLine(line)) });
  // 1ª abertura: vai direto ao 1º capítulo (onde se escreve), não ao principal
  const firstChapter = (await api.outline(id).catch(() => [])).find((sec) => sec.file !== info.main)?.file;
  const last = pref.get(`last.${id}`, firstChapter ?? info.main);
  await openFile(files.some((f) => f.path === last) ? last : info.main);
  await refreshOutline();
  const start = getPrefs().startMode === 'last' ? pref.get('mode', 'code') : getPrefs().startMode;
  if (start === 'visual' && /\.tex$/i.test(editor.path)) await setMode('visual');
  // mostra PDF existente ou compila na primeira abertura
  pdf.load(fileURL(id, pdfPathOf(info.main))).catch(() => autoCompile && compileNow());

  const onKey = (e) => {
    if (e.ctrlKey && e.altKey && e.key.toLowerCase() === 'j') {
      e.preventDefault();
      void showInPDF();
    }
    if (e.ctrlKey && e.shiftKey && e.key.toLowerCase() === 'f') {
      e.preventDefault();
      if (sidebar.classList.contains('collapsed')) togglePane(sidebar, 'sidebar', sideBtn);
      selectTab('Buscar');
      const sel = mode === 'code' ? editor.view.state.sliceDoc(editor.view.state.selection.main.from, editor.view.state.selection.main.to) : '';
      search.focus(sel.includes('\n') ? '' : sel);
    }
  };
  window.addEventListener('keydown', onKey);
  const beforeUnload = () => { if (dirty.size) void flush(); };
  window.addEventListener('beforeunload', beforeUnload);
  // S10: versão automática (intervalo nas preferências) e ao sair.
  const autoSnapshot = () => flush().then(() => api.snapshot(id, '')).catch(() => {});
  let snapTimer = 0;
  let snapMin = -1;
  // S18: corretor no idioma do documento
  let docLang = 'pt-BR';
  const applySpell = () => {
    editor.setLanguage(docLang);
    visual.setSpell(docLang, getPrefs().spell);
  };
  api.docLanguage(id).then((l) => { docLang = l; applySpell(); }).catch(() => {});
  const onPrefs = () => {
    const p = getPrefs();
    visual.setSpell(docLang, p.spell);
    autoCompile = p.autoCompile;
    autoChk.checked = autoCompile;
    if (p.snapshotMin === snapMin) return;
    snapMin = p.snapshotMin;
    clearInterval(snapTimer);
    if (snapMin > 0) snapTimer = setInterval(autoSnapshot, snapMin * 60 * 1000);
  };
  onPrefs();
  window.addEventListener('overtex:prefs', onPrefs);
  return () => {
    window.removeEventListener('overtex:prefs', onPrefs);
    window.removeEventListener('keydown', onKey);
    clearInterval(snapTimer);
    updateTip.cancel();
    void autoSnapshot();
    window.removeEventListener('beforeunload', beforeUnload);
    editor.destroy();
    visual.destroy();
  };
}

/**
 * Divisor arrastável que ajusta a largura de `target` (S01 CA4).
 * @param {HTMLElement} target
 * @param {'left'|'right'} side
 */
function splitter(target, side, key, min, max) {
  const el = h('div.splitter', { role: 'separator', 'aria-orientation': 'vertical', 'data-testid': `splitter-${side}` });
  el.addEventListener('pointerdown', (e) => {
    e.preventDefault();
    el.setPointerCapture(e.pointerId);
    el.classList.add('dragging');
    const startX = e.clientX;
    const startW = target.getBoundingClientRect().width;
    const move = (ev) => {
      const dx = ev.clientX - startX;
      const w = Math.min(max, Math.max(min, side === 'left' ? startW + dx : startW - dx));
      target.style.width = `${w}px`;
    };
    const up = () => {
      el.classList.remove('dragging');
      el.removeEventListener('pointermove', move);
      el.removeEventListener('pointerup', up);
      localStorage.setItem(`overtex.${key}`, String(parseInt(target.style.width)));
    };
    el.addEventListener('pointermove', move);
    el.addEventListener('pointerup', up);
  });
  return el;
}
