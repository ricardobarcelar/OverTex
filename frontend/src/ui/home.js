import { FileArchive, FolderOpen, Plus, Upload } from '../../vendor/lucide.js';
import { api, desktop, isDesktop, toUpload } from '../api.js';
import { h, icon } from './dom.js';
import { themeButton } from './theme.js';
import { prefsButton } from './prefs.js';

const fmtDate = (s) => new Date(s).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

/** Tela inicial: projetos + novo projeto a partir de template enviado (S01 CA1, S02). */
export async function renderHome(root) {
  const projects = await api.listProjects();
  const formBox = h('div');
  const showForm = () => formBox.replaceChildren(newProjectForm());

  const list = projects.length
    ? h('div.cards', { 'data-testid': 'project-list' },
        ...projects.map((p) =>
          h('button.card', { type: 'button', 'data-testid': 'project-card', onclick: () => (location.hash = `#/p/${p.id}`) },
            h('div.card-title', {}, p.name),
            h('div.card-sub', {}, `${p.main} · ${fmtDate(p.modified)}`))))
    : h('div.empty', {}, 'Nenhum projeto ainda. Envie o template da sua universidade, editora ou evento.');

  root.append(
    h('div.home', {},
      h('div.home-inner', {},
        h('div.home-head', {},
          h('div.brand', {}, 'Over', h('b', {}, 'Tex')),
          h('div.spacer'),
          themeButton(),
          prefsButton(),
          h('button.btn-primary', { type: 'button', 'data-testid': 'new-project', onclick: showForm }, icon(Plus), 'Novo projeto')),
        formBox,
        h('h2', {}, 'Meus projetos'),
        list)));
  if (!projects.length) showForm();
}

/**
 * Arquivos soltos na área de template. Pastas são percorridas (S14 CA1):
 * `dataTransfer.files` traz a pasta como item vazio.
 * @param {DataTransfer} dt
 * @returns {Promise<{file: File, name: string}[]>}
 */
async function droppedFiles(dt) {
  const entries = [...dt.items].map((i) => i.webkitGetAsEntry?.()).filter(Boolean);
  if (!entries.some((e) => e.isDirectory)) return [...dt.files].map((file) => ({ file, name: file.name }));
  /** @type {{file: File, name: string}[]} */
  const out = [];
  const walk = async (entry, prefix) => {
    if (entry.isFile) {
      const file = await new Promise((res, rej) => entry.file(res, rej));
      out.push({ file, name: prefix + entry.name });
      return;
    }
    const reader = entry.createReader();
    for (;;) {
      const batch = await new Promise((res, rej) => reader.readEntries(res, rej));
      if (!batch.length) break;
      for (const e of batch) await walk(e, `${prefix}${entry.name}/`);
    }
  };
  for (const e of entries) await walk(e, '');
  return out;
}

const baseName = (p) => p.split('/').filter(Boolean).pop() ?? p;

/** Formulário: nome + envio do template (.zip, .tex, arquivos ou pasta). */
function newProjectForm() {
  /** @type {{file: File, name: string}[]} arquivos do navegador */
  let chosen = [];
  /** @type {string[]} caminhos do disco (desktop) */
  let chosenPaths = [];
  let lastPathsAt = 0;
  let nameTouched = false;

  const name = h('input', { type: 'text', placeholder: 'Ex.: Minha Dissertação', 'data-testid': 'project-name' });
  name.oninput = () => (nameTouched = true);
  const err = h('div.error-text', { 'data-testid': 'create-error' });
  const summary = h('div.drop-summary', { 'data-testid': 'template-summary' });
  const createBtn = h('button.btn-primary', { type: 'button', 'data-testid': 'create-project', disabled: true }, 'Criar projeto');

  const fileIn = h('input', {
    type: 'file', multiple: true, hidden: true, 'data-testid': 'template-file',
    accept: '.zip,.tex,.cls,.sty,.bib,.bst,.bbx,.cbx,.png,.jpg,.jpeg,.pdf,.eps,.svg',
  });
  const folderIn = h('input', { type: 'file', multiple: true, hidden: true, webkitdirectory: true, 'data-testid': 'template-folder' });

  /** @param {string} label @param {string} base nome sugerido */
  const showChoice = (label, base) => {
    err.textContent = '';
    summary.replaceChildren(icon(FileArchive, 16), h('span', {}, label));
    if (!nameTouched) name.value = base.replace(/\.(zip|tex)$/i, '').replace(/[-_]+/g, ' ').trim();
    createBtn.disabled = false;
  };
  /** @param {{file: File, name: string}[]} files */
  const choose = (files) => {
    if (!files.length) return;
    chosen = files;
    chosenPaths = [];
    const root = files[0].name.split('/')[0];
    showChoice(files.length === 1 ? files[0].name : `${files.length} arquivos (${root}…)`, root);
  };
  /** @param {string[]} paths */
  const choosePaths = (paths) => {
    if (!paths.length) return;
    chosenPaths = paths;
    chosen = [];
    lastPathsAt = Date.now();
    showChoice(paths.length === 1 ? baseName(paths[0]) : `${paths.length} itens (${baseName(paths[0])}…)`, baseName(paths[0]));
  };
  const fromInput = (input) => choose([...(input.files ?? [])].map((file) => ({ file, name: file.webkitRelativePath || file.name })));
  fileIn.onchange = () => fromInput(fileIn);
  folderIn.onchange = () => fromInput(folderIn);
  const pickFolder = async () => {
    if (!isDesktop()) return folderIn.click();
    try {
      const p = await desktop.pickFolder();
      if (p) choosePaths([p]);
    } catch (e) {
      err.textContent = /** @type {Error} */ (e).message;
    }
  };

  const drop = h('div.dropzone', { 'data-testid': 'dropzone' },
    icon(Upload, 26),
    h('div.drop-title', {}, 'Arraste o template aqui (.zip, .tex ou pasta)'),
    h('div.card-sub', {}, 'Baixe o modelo oficial no site da universidade, editora ou evento — ou exporte do Overleaf — e envie aqui.'),
    h('div.row', { style: 'justify-content:center' },
      h('button.btn', { type: 'button', onclick: () => fileIn.click() }, icon(FileArchive, 15), 'Escolher .zip ou .tex'),
      h('button.btn', { type: 'button', 'data-testid': 'pick-folder', onclick: pickFolder }, icon(FolderOpen, 15), 'Escolher pasta')),
    summary, fileIn, folderIn);
  drop.addEventListener('dragover', (e) => { e.preventDefault(); drop.classList.add('over'); });
  drop.addEventListener('dragleave', () => drop.classList.remove('over'));
  drop.addEventListener('drop', async (e) => {
    e.preventDefault();
    drop.classList.remove('over');
    if (!e.dataTransfer) return;
    // ler as entradas já (o DataTransfer expira depois do evento)
    const pending = droppedFiles(e.dataTransfer).catch(() => []);
    // desktop: o Wails entrega os caminhos reais (pastas incluídas); preferi-los
    if (isDesktop()) await new Promise((r) => setTimeout(r, 300));
    if (Date.now() - lastPathsAt < 2000) return;
    const files = await pending;
    if (files.length) choose(files);
    else err.textContent = 'Não consegui ler o que foi solto. Use "Escolher pasta".';
  });
  const offDrop = desktop.onFileDrop((paths) => {
    if (!drop.isConnected) return offDrop();
    choosePaths(paths);
  });

  const create = async () => {
    err.textContent = '';
    createBtn.disabled = true;
    createBtn.textContent = 'Enviando…';
    try {
      const p = chosenPaths.length
        ? await api.createProjectFromPaths(name.value, chosenPaths)
        : await api.createProject(name.value, await Promise.all(chosen.map((c) => toUpload(c.file, c.name))));
      location.hash = `#/p/${p.id}`;
    } catch (e) {
      err.textContent = /** @type {Error} */ (e).message;
    } finally {
      createBtn.disabled = !chosen.length && !chosenPaths.length;
      createBtn.textContent = 'Criar projeto';
    }
  };
  createBtn.onclick = create;
  name.addEventListener('keydown', (e) => e.key === 'Enter' && (chosen.length || chosenPaths.length) && create());

  return h('div.new-project', { 'data-testid': 'new-project-form' },
    h('div.side-title', {}, 'Novo projeto a partir do seu template'),
    drop,
    h('div.row', {},
      h('div.field.grow', {}, h('label', {}, 'Nome do projeto'), name),
      createBtn),
    err);
}
