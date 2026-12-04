// Assistente de figuras (S06). LaTeX gerado no backend (BuildFigure).
import { File as FileIcon, ImagePlus, X } from '../../vendor/lucide.js';
import { api, fileURL, IMAGE_EXT, toUpload } from '../api.js';
import { debounce, h, icon, iconButton } from './dom.js';

/** @typedef {import('../api.js').Snippet} Snippet */
/** @typedef {import('../api.js').FigureSpec} FigureSpec */

/**
 * Envia imagens ao projeto. Erros (ex.: SVG) sobem como exceção.
 * @param {string} project
 * @param {File[]} files
 * @returns {Promise<string[]>} caminhos gravados
 */
export async function uploadImages(project, files) {
  const out = [];
  for (const f of files) {
    const up = await toUpload(f);
    out.push(await api.uploadImage(project, f.name, up.data));
  }
  return out;
}

/**
 * Abre o diálogo de figura.
 * @param {string} project
 * @param {{preselect?: string, spec?: FigureSpec}} [opts] spec: figura existente (editor visual)
 * @returns {Promise<Snippet|null>}
 */
export function openFigureDialog(project, opts = {}) {
  return new Promise((resolve) => {
    /** @type {FigureSpec} */
    const spec = opts.spec ? { caption: '', label: '', source: '', ...opts.spec }
      : { path: opts.preselect ?? '', width: 0.8, caption: '', label: '', source: '', placement: 'htbp' };
    const gallery = h('div.gallery', { 'data-testid': 'gallery' });
    const preview = h('pre.preview-code', { 'data-testid': 'figure-preview' });
    const err = h('div.error-text', { 'data-testid': 'figure-error' });
    const insertBtn = h('button.btn-primary', { type: 'button', 'data-testid': 'figure-insert', disabled: !spec.path }, 'Inserir figura');

    const close = (v) => {
      backdrop.remove();
      document.removeEventListener('keydown', onKey);
      resolve(v);
    };
    const onKey = (e) => e.key === 'Escape' && close(null);
    document.addEventListener('keydown', onKey);

    const refresh = debounce(async () => {
      insertBtn.disabled = !spec.path;
      if (!spec.path) return void (preview.textContent = '% escolha ou envie uma imagem');
      try {
        preview.textContent = (await api.buildFigure(project, spec)).latex;
        err.textContent = '';
      } catch (e) {
        err.textContent = e.message;
      }
    }, 100);

    const renderGallery = async () => {
      const files = (await api.listFiles(project)).filter((f) => !f.isDir && IMAGE_EXT.test(f.path) && !f.path.startsWith('build/'));
      gallery.replaceChildren(...(files.length
        ? files.map((f) => {
            const thumb = /\.(png|jpe?g)$/i.test(f.path)
              ? h('img', { src: fileURL(project, f.path, false), alt: '', loading: 'lazy' })
              : h('div.thumb-icon', {}, icon(FileIcon, 28));
            return h('button', {
              type: 'button', class: `gallery-item${f.path === spec.path ? ' selected' : ''}`,
              'data-testid': 'gallery-item', 'data-path': f.path, title: f.path,
              onclick: () => { spec.path = f.path; renderGallery(); refresh(); },
            }, thumb, h('span', {}, f.path.split('/').pop()));
          })
        : [h('div.empty', {}, 'Nenhuma imagem no projeto. Envie uma.')]));
    };

    const upIn = h('input', { type: 'file', multiple: true, hidden: true, accept: '.png,.jpg,.jpeg,.pdf,.eps,.svg', 'data-testid': 'image-file' });
    upIn.onchange = async () => {
      try {
        const paths = await uploadImages(project, [...(upIn.files ?? [])]);
        if (paths.length) spec.path = paths[paths.length - 1];
        err.textContent = '';
      } catch (e) {
        err.textContent = e.message;
      }
      upIn.value = '';
      await renderGallery();
      refresh();
    };

    const pct = Math.round((spec.width || 0.8) * 100);
    const widthLabel = h('span', { 'data-testid': 'width-label' }, `${pct}%`);
    const width = h('input', { type: 'range', min: 10, max: 100, step: 5, value: pct, 'data-testid': 'figure-width' });
    width.oninput = () => {
      spec.width = Number(width.value) / 100;
      widthLabel.textContent = `${width.value}%`;
      refresh();
    };
    const text = (key, label, ph) => {
      const i = h('input', { type: 'text', placeholder: ph, 'data-testid': `figure-${key}`, value: spec[key] ?? '' });
      i.oninput = () => { spec[key] = i.value; refresh(); };
      return h('div.field', {}, h('label', {}, label), i);
    };

    insertBtn.onclick = async () => {
      try {
        close(await api.buildFigure(project, spec));
      } catch (e) {
        err.textContent = e.message;
      }
    };

    const backdrop = h('div.backdrop', { 'data-testid': 'figure-dialog' },
      h('div.dialog', { role: 'dialog', 'aria-label': 'Inserir figura' },
        h('div.dialog-head', {}, 'Inserir figura', h('div.spacer'), iconButton(X, 'Fechar', () => close(null))),
        h('div.dialog-body', {},
          h('div', {},
            h('div.row', { style: 'display:flex;align-items:center;margin-bottom:10px' },
              h('div.side-title', { style: 'margin:0' }, 'Imagens do projeto'),
              h('div.spacer'),
              h('button.btn', { type: 'button', 'data-testid': 'image-upload', onclick: () => upIn.click() }, icon(ImagePlus, 15), 'Enviar imagem'),
              upIn),
            gallery,
            h('div.opts', { style: 'margin-top:14px' },
              h('div.field', {}, h('label', {}, 'Largura (da linha)'), h('div', { style: 'display:flex;gap:8px;align-items:center' }, width, widthLabel)),
              text('caption', 'Legenda', 'Ex.: Arquitetura do sistema'),
              text('label', 'Rótulo (para referenciar)', 'Ex.: arquitetura'),
              text('source', 'Fonte', 'Ex.: Elaborado pelo autor'))),
          h('div', {}, h('div.side-title', {}, 'LaTeX gerado'), preview, err)),
        h('div.dialog-foot', {},
          h('button.btn', { type: 'button', onclick: () => close(null) }, 'Cancelar'),
          insertBtn)));

    document.body.append(backdrop);
    renderGallery();
    refresh();
  });
}
