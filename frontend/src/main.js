import { applyTheme } from './ui/theme.js';
import { renderHome } from './ui/home.js';
import { renderProject } from './ui/project.js';
applyTheme();
const root = document.getElementById('app');
let dispose;
/** Rotas: #/ (início) e #/p/<id> (projeto). */
async function route() {
  dispose?.();
  dispose = undefined;
  const m = location.hash.match(/^#\/p\/([^/]+)/);
  root.replaceChildren();
  if (m)
    dispose = await renderProject(root, decodeURIComponent(m[1]));
  else
    await renderHome(root);
}
window.addEventListener('hashchange', route);
route();
