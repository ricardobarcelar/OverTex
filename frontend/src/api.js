// Ponte única com o backend Go (D-006): Wails no desktop, HTTP no navegador.
// Tipos documentados em JSDoc (espelham as structs Go em internal/).

/** @typedef {{id: string, name: string, main: string, source: string, created: string, modified: string}} ProjectInfo */
/** @typedef {{name: string, data: string}} UploadFile  data em base64 */
/** @typedef {{path: string, isDir: boolean, size: number}} FileNode */
/** @typedef {{level: number, kind: string, title: string, file: string, line: number}} Section */
/** @typedef {{severity: 'error'|'warning', file: string, line: number, message: string, hint: string, context?: string}} Issue */
/**
 * @typedef {{ok: boolean, pdf: string, issues: Issue[], log: string,
 *   durationMs: number, missing: boolean, message: string, installed?: string[], partial?: string, engine?: string}} CompileResult
 */
/** @typedef {{text: string, colSpan?: number, rowSpan?: number}} Cell */
/** @typedef {'l'|'c'|'r'|'j'} Align */
/**
 * @typedef {{rows: Cell[][], align: Align[], header: boolean,
 *   style: 'booktabs'|'grid'|'plain', kind: 'tabular'|'tabularx'|'longtable',
 *   caption: string, label: string, source: string, placement: string}} TableSpec
 */
/** @typedef {{latex: string, packages: string[]}} Snippet */
/** @typedef {{type: string, attrs?: Object<string, any>, content?: PMNode[], text?: string, marks?: {type: string}[]}} PMNode */
/** @typedef {{enabled: boolean, hasKey: boolean, consent: boolean, model: string}} AssistStatus */
/** @typedef {{name: string, file?: string, program?: string, tl?: string, debian?: string}} Dep */
/** @typedef {{label: string, file?: string, line?: number, old?: string, new?: string, packages?: string[], install?: Dep}} Fix */
/** @typedef {{severity: string, title: string, explanation: string, file?: string, line?: number, fix?: Fix}} Advice */
/** @typedef {{id: string, short: string, message: string, when: string, auto: boolean}} Version */
/** @typedef {{kind: 'add'|'del'|'ctx'|'sep', text: string}} DiffLine */
/** @typedef {{path: string, status: 'added'|'modified'|'deleted', binary: boolean, added: number, removed: number, lines: DiffLine[]|null}} FileDiff */
/** @typedef {{type: string, key: string, fields: Record<string, string>, file?: string, line?: number}} BibEntry */
/** @typedef {{inText: string, paren: string, package: string}} CiteStyle */
/** @typedef {{key: string, kind: string, file: string, line: number, context: string}} Label */
/** @typedef {{kind: 'cite'|'ref', key: string, file: string, line: number}} RefWarning */
/**
 * @typedef {{name: string, category: string, description: string, choices?: {label: string, options: string}[],
 *   conflicts?: string[], active: boolean, options: string}} PackageState
 */
/** @typedef {{mode: 'inline'|'numbered'|'unnumbered'|'align', body: string, label: string}} EquationSpec */
/** @typedef {{char: string, latex: string, name: string, package: string}} MathSymbol */
/** @typedef {{name: string, symbols: MathSymbol[]}} SymbolGroup */
/**
 * @typedef {{path: string, width: number, caption: string, label: string,
 *   source: string, placement: string}} FigureSpec
 */

/**
 * Chama método de core.Service.
 * @param {string} name
 * @param {...unknown} args
 */
async function call(name, ...args) {
  const bound = window.go?.core?.Service;
  if (bound?.[name]) {
    try {
      return (await bound[name](...args));
    }
    catch (e) {
      throw new Error(String(e));
    }
  }
  const r = await fetch(`/api/${name}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(args),
  });
  const data = await r.json().catch(() => null);
  if (!r.ok)
    throw new Error(data?.error ?? r.statusText);
  return data;
}
/** App desktop (Wails)? No navegador (make web/e2e) é false. */
export const isDesktop = () => !!window.go?.main?.Desktop;
/** Recursos só do desktop: diálogos nativos e caminhos de arquivos soltos (S14, S15). */
export const desktop = {
  /** @returns {Promise<string>} pasta escolhida ou "" */
  /** @param {string} [title] */
  pickFolder: (title = '') => window.go.main.Desktop.PickFolder(title),
  /** @param {string} project @returns {Promise<string>} onde salvou ou "" */
  savePDF: (project) => window.go.main.Desktop.SavePDF(project),
  /** Imagem da área de transferência → projeto (S23). @returns {Promise<string>} caminho ou "" */
  pasteImage: (project) => window.go.main.Desktop.PasteImage(project),
  /** @returns {Promise<string>} caminho do .bib escolhido ou "" (S22) */
  pickBib: () => window.go.main.Desktop.PickBib(),
  /** Salvar como… de um arquivo gerado (S21). @returns {Promise<string>} onde salvou ou "" */
  saveFile: (project, rel) => window.go.main.Desktop.SaveFile(project, rel),
  /**
   * Caminhos de arquivos/pastas soltos na janela.
   * @param {(paths: string[]) => void} cb
   * @returns {() => void} cancela
   */
  onFileDrop: (cb) => {
    const rt = /** @type {any} */ (window).runtime;
    if (!rt?.EventsOn) return () => {};
    return rt.EventsOn('wails:file-drop', (_x, _y, paths) => cb(paths ?? [])) ?? (() => {});
  },
};
/** @typedef {{name: string, state: 'system'|'managed'|'missing', path?: string, hint?: string}} Tool */
/**
 * @typedef {{tex: Tool, pandoc: Tool, latexdiff: Tool, synctex: Tool, installing?: string,
 *   progress?: string, error?: string, autoPackages: boolean, canApt: boolean}} ToolsStatus
 */
/** @typedef {{label: string, detail?: string, snippet?: string}} Completion */
/** @typedef {{commands: Completion[], environments: Completion[], labels: Completion[], citations: Completion[]}} Completions */
/** @typedef {{source: string, target: string, synced: string, error?: string}} LinkedBib */
/** @typedef {{folder?: string, remote?: string, hasToken: boolean, last?: string, error?: string}} BackupConfig */
/**
 * @typedef {{total: number, parts: {title: string, words: number, file?: string, line?: number}[],
 *   abstracts: {title: string, words: number, warning?: string}[], figures: number, tables: number,
 *   equations: number, citations: number}} WordCount
 */
export const api = {
  /** .bib externo (S22). @returns {Promise<LinkedBib>} */
  linkBib: (p, source) => call('LinkBib', p, source),
  unlinkBib: (p) => call('UnlinkBib', p),
  /** @returns {Promise<LinkedBib>} source "" = sem vínculo */
  syncBib: (p) => call('SyncBib', p),
  /** Comentários \todo (S27). */
  commentSnippet: (text) => call('CommentSnippet', text),
  /** @returns {Promise<import('./ui/review.js').Comment[]>} */
  comments: (p) => call('Comments', p),
  resolveComment: (p, file, line, text) => call('ResolveComment', p, file, line, text),
  /** PDF com diferenças desde a versão (S27). @returns {Promise<string>} caminho relativo */
  diffPDF: (p, version) => call('DiffPDF', p, version),
  /** Backup (S29). @returns {Promise<BackupConfig>} */
  backup: (p) => call('Backup', p),
  /** @returns {Promise<BackupConfig>} */
  setBackup: (p, folder, remote, token) => call('SetBackup', p, folder, remote, token),
  /** @returns {Promise<BackupConfig>} */
  backupNow: (p) => call('BackupNow', p),
  /** Compila só o capítulo (S26). @returns {Promise<CompileResult>} */
  compilePartial: (p, file) => call('CompilePartial', p, file),
  /** Reordena seções (S25). @returns {Promise<string>} arquivo alterado */
  moveSection: (p, srcFile, srcLine, dstFile, dstLine) => call('MoveSection', p, srcFile, srcLine, dstFile, dstLine),
  /** Busca no projeto (S24). @returns {Promise<import('./ui/search.js').SearchHit[]>} */
  search: (p, query, opts) => call('Search', p, query, opts),
  /** @returns {Promise<number>} */
  replace: (p, query, repl, opts, file, line, col) => call('Replace', p, query, repl, opts, file, line, col),
  /** @returns {Promise<number>} */
  replaceAll: (p, query, repl, opts) => call('ReplaceAll', p, query, repl, opts),
  /** Contagem de palavras (S20). @returns {Promise<WordCount>} */
  wordCount: (p) => call('WordCount', p),
  /** Gera .docx (S21). @returns {Promise<string>} caminho relativo (build/x.docx) */
  exportWord: (p) => call('ExportWord', p),
  /** Sugestões do autocompletar (S19). @returns {Promise<Completions>} */
  completions: (p) => call('Completions', p),
  /** Idioma do documento p/ o corretor (S18). @returns {Promise<string>} */
  docLanguage: (p) => call('DocLanguage', p),
  /** PDF → texto (S17). @returns {Promise<{file: string, line: number}>} */
  syncToSource: (p, page, x, y) => call('SyncToSource', p, page, x, y),
  /** Texto → PDF (S17). @returns {Promise<{page: number, x: number, y: number, w: number, h: number}>} */
  syncToPDF: (p, file, line) => call('SyncToPDF', p, file, line),
  /** @returns {Promise<ToolsStatus>} */
  toolsStatus: () => call('ToolsStatus'),
  /** Instala em segundo plano (S30). @param {'tex'|'pandoc'|'latexdiff'} name */
  installTool: (name) => call('InstallTool', name),
  /** S31: instala o arquivo/programa que falta ao LaTeX (em segundo plano; ver toolsStatus). */
  installDep: (file = '', program = '') => call('InstallDep', file, program),
  listProjects: () => call('ListProjects'),
  /** @param {string} name @param {UploadFile[]} files */
  createProject: (name, files) => call('CreateProject', name, files),
  /** Pastas/arquivos do disco (só desktop: caminhos do arrastar ou do diálogo). @param {string} name @param {string[]} paths */
  createProjectFromPaths: (name, paths) => call('CreateProjectFromPaths', name, paths),
  setMainFile: (p, path) => call('SetMainFile', p, path),
  getProject: (id) => call('GetProject', id),
  listFiles: (p) => call('ListFiles', p),
  readFile: (p, path) => call('ReadFile', p, path),
  writeFile: (p, path, content) => call('WriteFile', p, path, content),
  createFile: (p, path) => call('CreateFile', p, path),
  outline: (p) => call('Outline', p),
  compile: (p) => call('Compile', p),
  buildTable: (p, spec) => call('BuildTable', p, spec),
  ensurePackages: (p, pkgs) => call('EnsurePackages', p, pkgs),
  /** @param {string} p @param {string} name @param {string} data base64 */
  uploadImage: (p, name, data) => call('UploadImage', p, name, data),
  /** @param {string} p @param {FigureSpec} spec */
  buildFigure: (p, spec) => call('BuildFigure', p, spec),
  /** @param {EquationSpec} spec */
  buildEquation: (spec) => call('BuildEquation', spec),
  /** @returns {Promise<SymbolGroup[]>} */
  symbols: () => call('Symbols'),
  /** @param {string} prefix texto até o cursor */
  inMath: (prefix) => call('InMath', prefix),
  /** @returns {Promise<BibEntry[]>} field: all|author|title|year|journal */
  references: (p, query, field) => call('References', p, query, field),
  /** @param {BibEntry} entry @returns {Promise<BibEntry>} */
  addReference: (p, entry) => call('AddReference', p, entry),
  /** @returns {Promise<string[]>} chaves gravadas */
  importBibTeX: (p, text) => call('ImportBibTeX', p, text),
  /** @returns {Promise<BibEntry>} */
  lookupDOI: (doi) => call('LookupDOI', doi),
  /** @returns {Promise<CiteStyle>} */
  citeCommands: (p) => call('CiteCommands', p),
  /** @returns {Promise<Label[]>} */
  labels: (p) => call('Labels', p),
  /** @returns {Promise<string>} */
  buildCrossRef: (p, key) => call('BuildCrossRef', p, key),
  /** @returns {Promise<RefWarning[]>} */
  checkReferences: (p) => call('CheckReferences', p),
  /** @returns {Promise<PackageState[]>} */
  packages: (p) => call('Packages', p),
  /** @returns {Promise<string[]>} avisos de conflito */
  setPackage: (p, name, active, options) => call('SetPackage', p, name, active, options),
  /** @returns {Promise<Version|null>} null quando nada mudou. message vazio = automática. */
  snapshot: (p, message) => call('Snapshot', p, message),
  /** @returns {Promise<Version[]>} mais recentes primeiro */
  history: (p) => call('History', p),
  /** @returns {Promise<FileDiff[]>} */
  versionDiff: (p, versionId) => call('VersionDiff', p, versionId),
  /** @returns {Promise<Version>} */
  restoreFile: (p, versionId, path) => call('RestoreFile', p, versionId, path),
  /** @returns {Promise<Version>} */
  restoreVersion: (p, versionId) => call('RestoreVersion', p, versionId),
  /** @returns {Promise<Advice[]>} uma por problema, na mesma ordem */
  advise: (p, issues) => call('Advise', p, issues),
  /** @returns {Promise<Advice[]>} */
  review: (p, path) => call('Review', p, path),
  /** @param {Fix} fix */
  applyFix: (p, fix) => call('ApplyFix', p, fix),
  /** @returns {Promise<number>} quantas correções */
  fixAll: (p, path) => call('FixAll', p, path),
  /** @returns {Promise<string>} dica para o texto antes do cursor */
  tip: (prefix) => call('Tip', prefix),
  /** Dica no editor visual (S16): prefix = LaTeX equivalente ao contexto. @param {string} prefix @returns {Promise<string>} */
  tipVisual: (prefix) => call('TipVisual', prefix),
  /** @returns {Promise<PMNode>} documento do editor visual (S09) */
  visualParse: (latex) => call('VisualParse', latex),
  /** @returns {Promise<string>} LaTeX */
  visualRender: (doc) => call('VisualRender', doc),
  /** @returns {Promise<PMNode[]>} nós inline */
  visualInline: (latex) => call('VisualInline', latex),
  /** @returns {Promise<AssistStatus>} assistente IA (S13) */
  assistStatus: () => call('AssistStatus'),
  /** @returns {Promise<AssistStatus>} apiKey vazia mantém a atual */
  assistConfigure: (apiKey, consent) => call('AssistConfigure', apiKey, consent),
  /** @returns {Promise<AssistStatus>} */
  assistDisable: () => call('AssistDisable'),
  /** @returns {Promise<{system: string, message: string}>} exatamente o que sairá da máquina */
  assistPreview: (question, excerpt) => call('AssistPreview', question, excerpt),
  /** @returns {Promise<{text: string}>} */
  assistAsk: (question, excerpt) => call('AssistAsk', question, excerpt),
};
/** Extensões de imagem aceitas pelo LaTeX (S06). */
export const IMAGE_EXT = /\.(png|jpe?g|pdf|eps)$/i;

/** URL de um arquivo do projeto (PDF, imagem), servido pelo backend. */
export const fileURL = (project, path, bust = true) => `/files/${encodeURIComponent(project)}/${path.split('/').map(encodeURIComponent).join('/')}` +
  (bust ? `?v=${Date.now()}` : '');

/**
 * Lê um File do navegador como UploadFile (base64). Mantém caminho relativo
 * quando vem de seleção de pasta.
 * @param {File} file
 * @param {string} [name] caminho relativo (pasta percorrida no arrastar)
 * @returns {Promise<UploadFile>}
 */
export function toUpload(file, name = file.webkitRelativePath || file.name) {
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve({
      name,
      data: String(r.result).split(',', 2)[1] ?? '',
    });
    r.onerror = () => reject(r.error);
    r.readAsDataURL(file);
  });
}
