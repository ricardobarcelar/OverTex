// Editor de código LaTeX (S03) — CodeMirror 6 + modo stex.
import {
  basicSetup, Compartment, Decoration, EditorState, RangeSetBuilder, ViewPlugin,
  lintGutter, setDiagnostics, snippet, snippetCompletion, EditorSelection, Prec, EditorView, keymap,
  HighlightStyle, StreamLanguage, syntaxHighlighting, stex, tags as t,
} from '../../vendor/codemirror.js';
import { getPrefs } from './prefs.js';
const highlight = HighlightStyle.define([
  { tag: [t.tagName, t.keyword], color: 'var(--accent)' },
  { tag: [t.atom, t.bracket], color: 'var(--warn)' },
  { tag: [t.number, t.string], color: 'var(--ok)' },
  { tag: t.comment, color: 'var(--muted)', fontStyle: 'italic' },
  { tag: t.invalid, color: 'var(--error)' },
]);
const theme = EditorView.theme({
  '&': { height: '100%', backgroundColor: 'var(--surface)', color: 'var(--text)', fontSize: 'var(--editor-font, 13px)' },
  '.cm-scroller': { fontFamily: "'JetBrains Mono', 'Fira Code', 'DejaVu Sans Mono', monospace", lineHeight: '1.6' },
  '.cm-content': { padding: '14px 0', caretColor: 'var(--accent)', maxWidth: '980px' },
  '.cm-line': { padding: '0 18px 0 10px' },
  '.cm-gutters': { backgroundColor: 'var(--surface)', color: 'var(--muted)', border: 'none', opacity: '0.7' },
  '.cm-activeLine': { backgroundColor: 'color-mix(in srgb, var(--surface-2) 45%, transparent)' },
  '.cm-activeLineGutter': { backgroundColor: 'transparent', color: 'var(--text)' },
  '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection': { backgroundColor: 'var(--sel) !important' },
  '.cm-cursor': { borderLeftColor: 'var(--accent)', borderLeftWidth: '2px' },
  '.cm-panels': { backgroundColor: 'var(--panel)', color: 'var(--text)' },
  '.cm-tooltip': { backgroundColor: 'var(--panel)', border: '1px solid var(--border)' },
});
// S18: trechos que o corretor ignora — comandos, chaves de rótulo/citação/arquivo, fórmulas, comentários.
const NO_SPELL = /\\(?:label|ref|eqref|autoref|pageref|cref|Cref|cite[a-zA-Z]*|textcite|parencite|begin|end|usepackage|documentclass|includegraphics|input|include|bibliography|bibliographystyle|addbibresource|url|href|newcommand|renewcommand)\*?(?:\[[^\]]*\])*\{[^}]*\}|\$\$[\s\S]*?\$\$|\$[^$\n]*\$|\\\([\s\S]*?\\\)|\\\[[\s\S]*?\\\]|%.*$|\\[A-Za-z@]+\*?/gm;
const noSpellMark = Decoration.mark({ attributes: { spellcheck: 'false' } });
const noSpell = ViewPlugin.fromClass(class {
  constructor(view) { this.decorations = this.build(view); }
  update(u) { if (u.docChanged || u.viewportChanged) this.decorations = this.build(u.view); }
  build(view) {
    const b = new RangeSetBuilder();
    for (const { from, to } of view.visibleRanges) {
      const text = view.state.sliceDoc(from, to);
      for (const m of text.matchAll(NO_SPELL)) {
        if (m[0].length) b.add(from + m.index, from + m.index + m[0].length, noSpellMark);
      }
    }
    return b.finish();
  }
}, { decorations: (v) => v.decorations });

/** Atributos do corretor conforme preferência e idioma do documento. */
const spellExt = (on, lang) => (on
  ? [EditorView.contentAttributes.of({ spellcheck: 'true', lang, autocorrect: 'off' }), noSpell]
  : [EditorView.contentAttributes.of({ spellcheck: 'false' })]);

/** @typedef {import('../api.js').Completions} Completions */

/**
 * Autocompletar LaTeX (S19): comandos, ambientes, rótulos e citações.
 * @param {() => Completions|null} data
 */
function latexCompletions(data) {
  // aceita a chave e fecha a chave "}" se ainda não houver
  const closing = (key) => (view, completion, from, to) => {
    const next = view.state.sliceDoc(to, to + 1);
    const insert = next === '}' || next === ',' ? key : `${key}}`;
    view.dispatch({ changes: { from, to, insert }, selection: { anchor: from + insert.length }, userEvent: 'input.complete' });
  };
  return (ctx) => {
    const d = data();
    if (!d) return null;
    let m = ctx.matchBefore(/\\(?:ref|eqref|autoref|pageref|cref|Cref|vref)\{[^}]*/);
    if (m) {
      // rótulos do projeto (salvos) + os do texto aberto (ainda não salvos)
      const seen = new Set(d.labels.map((l) => l.label));
      const local = [...ctx.state.doc.toString().matchAll(/\\label\{([^}]+)\}/g)].map((x) => x[1]).filter((k) => !seen.has(k) && seen.add(k));
      const options = [...d.labels.map((l) => ({ label: l.label, detail: l.detail, type: 'variable', apply: closing(l.label) })), ...local.map((k) => ({ label: k, detail: 'neste arquivo', type: 'variable', apply: closing(k) }))];
      return { from: m.from + m.text.indexOf('{') + 1, validFor: /^[^},]*$/, options };
    }
    m = ctx.matchBefore(/\\[A-Za-z]*cite[A-Za-z]*\*?(?:\[[^\]]*\])*\{[^}]*/);
    if (m) {
      const cut = Math.max(m.text.lastIndexOf('{'), m.text.lastIndexOf(',')) + 1;
      const lead = /^\s*/.exec(m.text.slice(cut))[0].length;
      return { from: m.from + cut + lead, validFor: /^[^},\s]*$/, options: d.citations.map((c) => ({ label: c.label, detail: c.detail, type: 'text', apply: closing(c.label) })) };
    }
    m = ctx.matchBefore(/\\begin\{[A-Za-z*]*/);
    if (m) {
      return {
        from: m.from + 7, validFor: /^[A-Za-z*]*$/,
        options: d.environments.map((e) => ({
          label: e.label, detail: e.detail, type: 'class',
          apply: (view, completion, from, to) => {
            const indent = /^\s*/.exec(view.state.doc.lineAt(from).text)[0];
            const end = view.state.sliceDoc(to, to + 1) === '}' ? to + 1 : to;
            const body = (e.snippet || '${}').split('\n').map((l) => `${indent}  ${l}`).join('\n');
            snippet(`${e.label}}\n${body}\n${indent}\\end{${e.label}}`)(view, completion, from, end);
          },
        })),
      };
    }
    m = ctx.matchBefore(/\\[A-Za-z@]*/);
    if (m && (m.text.length > 1 || ctx.explicit)) {
      return {
        from: m.from, validFor: /^\\[A-Za-z@]*$/,
        options: d.commands.map((c) => (c.snippet
          ? snippetCompletion(c.snippet, { label: c.label, detail: c.detail, type: 'function' })
          : { label: c.label, detail: c.detail, type: 'keyword' })),
      };
    }
    return null;
  };
}

export class LatexEditor {
  view;
  states = new Map();
  extensions;
  path = '';
  wrapping = new Compartment();
  spelling = new Compartment();
  lang = 'pt-BR';
  /** @type {{file: string, line: number, severity: string, message: string}[]} */
  issues = [];
  constructor(host, hooks) {
    // fonte criada uma vez: o CodeMirror compara a identidade da função
    const complete = [{ autocomplete: latexCompletions(() => hooks.completions?.() ?? null) }];
    this.extensions = [
      Prec.highest(keymap.of([
        { key: 'Mod-s', run: () => (hooks.onSave(), true), preventDefault: true },
        { key: 'Mod-b', run: () => (hooks.onBold(), true), preventDefault: true },
        { key: 'Mod-i', run: () => (hooks.onItalic(), true), preventDefault: true },
      ])),
      basicSetup,
      this.wrapping.of(getPrefs().wrap ? EditorView.lineWrapping : []),
      this.spelling.of(spellExt(getPrefs().spell, this.lang)),
      StreamLanguage.define(stex),
      syntaxHighlighting(highlight),
      theme,
      // S19: autocompletar e erros na margem
      EditorState.languageData.of(() => complete),
      lintGutter(),
      EditorView.updateListener.of((u) => {
        if (u.docChanged && this.path)
          hooks.onChange(this.path, u.state.doc.toString());
        if ((u.docChanged || u.selectionSet) && this.path)
          hooks.onCursor?.();
      }),
    ];
    this.view = new EditorView({ parent: host, state: EditorState.create({ extensions: this.extensions }) });
    // gancho p/ testes e2e e depuração
    window.overtexEditor = this.view;
    // S15: fonte/quebra de linha mudam na hora
    this.onPrefs = () => {
      this.applyWrap();
      this.view.requestMeasure();
    };
    window.addEventListener('overtex:prefs', this.onPrefs);
  }
  /** Quebra de linha e corretor conforme preferências (estados guardados podem estar desatualizados). */
  applyWrap() {
    const { wrap, spell } = getPrefs();
    const effects = [this.spelling.reconfigure(spellExt(spell, this.lang))];
    const wrapping = this.wrapping.get(this.view.state) === EditorView.lineWrapping;
    if (wrapping !== wrap) effects.push(this.wrapping.reconfigure(wrap ? EditorView.lineWrapping : []));
    this.view.dispatch({ effects });
  }
  /** Problemas da compilação marcados nas linhas (S19 CA4). @param {{file: string, line: number, severity: string, message: string}[]} issues */
  setIssues(issues) {
    this.issues = issues;
    this.applyIssues();
  }
  applyIssues() {
    const doc = this.view.state.doc;
    const diags = this.issues.filter((i) => i.file === this.path && i.line > 0 && i.line <= doc.lines).map((i) => {
      const l = doc.line(i.line);
      return { from: l.from, to: l.to, severity: i.severity === 'error' ? 'error' : 'warning', message: i.message };
    });
    this.view.dispatch(setDiagnostics(this.view.state, diags));
  }
  /** Idioma do corretor (S18). @param {string} lang ex.: pt-BR, en */
  setLanguage(lang) {
    this.lang = lang;
    this.applyWrap();
  }
  destroy() {
    window.removeEventListener('overtex:prefs', this.onPrefs);
    this.view.destroy();
  }
  /** Abre arquivo; reaproveita estado (histórico de desfazer) se já aberto. */
  open(path, text) {
    if (this.path)
      this.states.set(this.path, this.view.state);
    const st = this.states.get(path) ?? EditorState.create({ doc: text, extensions: this.extensions });
    this.path = path;
    this.view.setState(st);
    this.applyWrap();
    this.applyIssues();
  }
  isCached(path) { return this.states.has(path) || this.path === path; }
  /** Substitui conteúdo (arquivo mudou no disco). */
  reload(path, text) {
    if (path === this.path) {
      const cur = this.view.state.doc.toString();
      if (cur !== text)
        this.view.dispatch({ changes: { from: 0, to: cur.length, insert: text } });
    }
    else {
      this.states.delete(path);
    }
  }
  /** Esquece estados guardados dos arquivos que não estão abertos (após restaurar versão). */
  dropCache() { this.states.clear(); }
  get text() { return this.view.state.doc.toString(); }
  gotoLine(line) {
    const doc = this.view.state.doc;
    const l = doc.line(Math.max(1, Math.min(line, doc.lines)));
    this.view.dispatch({ selection: { anchor: l.from }, effects: EditorView.scrollIntoView(l.from, { y: 'center' }) });
    this.view.focus();
  }
  /** Texto do início do documento até o cursor. */
  prefix() {
    const st = this.view.state;
    return st.sliceDoc(0, st.selection.main.from);
  }
  /** Insere texto no cursor (substitui seleção). */
  insertText(text) {
    const r = this.view.state.selection.main;
    this.view.dispatch({ changes: { from: r.from, to: r.to, insert: text }, selection: { anchor: r.from + text.length }, scrollIntoView: true });
    this.view.focus();
  }
  /** Envolve a seleção: before + sel + after. Sem seleção usa placeholder selecionado. */
  wrap(before, after, placeholder = 'texto') {
    const st = this.view.state;
    this.view.dispatch(st.changeByRange((r) => {
      const sel = st.sliceDoc(r.from, r.to) || placeholder;
      const insert = before + sel + after;
      const start = r.from + before.length;
      return { changes: { from: r.from, to: r.to, insert }, range: EditorSelection.range(start, start + sel.length) };
    }));
    this.view.focus();
  }
  /** Insere bloco em linha própria. "‸…‸" marca o trecho a selecionar. */
  insertBlock(text) {
    const st = this.view.state;
    const pos = st.selection.main.head;
    const line = st.doc.lineAt(pos);
    let prefix = '';
    let at = pos;
    if (line.text.trim() !== '') {
      at = line.to;
      prefix = '\n';
    }
    const a = text.indexOf('‸');
    const b = text.indexOf('‸', a + 1);
    const clean = text.replaceAll('‸', '');
    const insert = prefix + clean + (clean.endsWith('\n') ? '' : '\n');
    const selFrom = a >= 0 ? at + prefix.length + a : at + insert.length;
    const selTo = b >= 0 ? at + prefix.length + b - 1 : selFrom;
    this.view.dispatch({
      changes: { from: at, insert },
      selection: { anchor: selFrom, head: selTo },
      scrollIntoView: true,
    });
    this.view.focus();
  }
}
