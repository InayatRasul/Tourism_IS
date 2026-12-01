// Language switcher (EN / RU / KZ) that translates the page without touching existing components.
// It walks the DOM, replaces texts found in DICT and re-does it when React updates the page.
// Original English text is remembered, so switching back to EN restores it exactly.
import { LANGS, translateText, type Lang } from './translations';

const KEY = 'tis_lang';
const ATTRS = ['placeholder', 'title', 'aria-label', 'alt'];
const SKIP = new Set(['SCRIPT', 'STYLE', 'TEXTAREA', 'CODE', 'PRE']);

type Saved = { orig: string; applied: string };
const textState = new WeakMap<Text, Saved>();
const attrState = new WeakMap<Element, Record<string, Saved>>();
let lang: Lang = 'en';
let busy = false;

export function getLang(): Lang {
  return lang;
}

function readStored(): Lang {
  try {
    const v = localStorage.getItem(KEY);
    if (v === 'ru' || v === 'kk' || v === 'en') return v;
  } catch {
    /* storage can be blocked */
  }
  return 'en';
}

function skipped(el: Element | null): boolean {
  for (let e = el; e; e = e.parentElement) {
    if (SKIP.has(e.tagName) || e.hasAttribute('data-no-i18n')) return true;
  }
  return false;
}

function doText(node: Text) {
  if (skipped(node.parentElement)) return;
  const st = textState.get(node);
  // if React changed the text after we translated it, the new text is the new original
  const orig = st && node.data === st.applied ? st.orig : node.data;
  const next = translateText(orig, lang);
  if (next !== node.data) node.data = next;
  textState.set(node, { orig, applied: next });
}

function doAttrs(el: Element) {
  if (skipped(el)) return;
  const saved = attrState.get(el) ?? {};
  for (const a of ATTRS) {
    const cur = el.getAttribute(a);
    if (cur == null) continue;
    const st = saved[a];
    const orig = st && cur === st.applied ? st.orig : cur;
    const next = translateText(orig, lang);
    if (next !== cur) el.setAttribute(a, next);
    saved[a] = { orig, applied: next };
  }
  attrState.set(el, saved);
}

function apply(root: Node) {
  busy = true;
  try {
    if (root.nodeType === Node.TEXT_NODE) {
      doText(root as Text);
    } else if (root.nodeType === Node.ELEMENT_NODE) {
      const el = root as Element;
      doAttrs(el);
      el.querySelectorAll('*').forEach(doAttrs);
      const w = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
      for (let n = w.nextNode(); n; n = w.nextNode()) doText(n as Text);
    }
  } finally {
    busy = false;
  }
}

function buildSwitcher() {
  if (document.getElementById('tis-lang-switch')) return;
  const box = document.createElement('div');
  box.id = 'tis-lang-switch';
  box.setAttribute('data-no-i18n', '');
  box.style.cssText =
    'position:fixed;right:12px;bottom:12px;z-index:9999;display:flex;gap:2px;padding:3px;' +
    'background:#fff;border:1px solid #cbd5e1;border-radius:10px;box-shadow:0 2px 8px rgba(0,0,0,.15);' +
    'font:600 12px system-ui,sans-serif';
  for (const l of LANGS) {
    const b = document.createElement('button');
    b.type = 'button';
    b.textContent = l.label;
    b.dataset.lang = l.code;
    b.style.cssText = 'border:0;border-radius:7px;padding:5px 9px;cursor:pointer;';
    b.addEventListener('click', () => setLang(l.code));
    box.appendChild(b);
  }
  document.body.appendChild(box);
  paintSwitcher();
}

function paintSwitcher() {
  document.querySelectorAll<HTMLButtonElement>('#tis-lang-switch button').forEach((b) => {
    const on = b.dataset.lang === lang;
    b.style.background = on ? '#0f172a' : 'transparent';
    b.style.color = on ? '#fff' : '#334155';
  });
}

export function setLang(next: Lang) {
  lang = next;
  try {
    localStorage.setItem(KEY, next);
  } catch {
    /* ignore */
  }
  document.documentElement.lang = next === 'kk' ? 'kk' : next;
  paintSwitcher();
  apply(document.body);
}

export function initAutoTranslate() {
  lang = readStored();
  document.documentElement.lang = lang;
  buildSwitcher();
  apply(document.body);
  let queued = false;
  const pending = new Set<Node>();
  const flush = () => {
    queued = false;
    pending.forEach((n) => document.contains(n) && apply(n));
    pending.clear();
  };
  new MutationObserver((muts) => {
    if (busy) return;
    for (const m of muts) {
      if (m.type === 'childList') m.addedNodes.forEach((n) => pending.add(n));
      else if (m.type === 'characterData') pending.add(m.target);
      else if (m.type === 'attributes') pending.add(m.target);
    }
    if (!queued && pending.size) {
      queued = true;
      queueMicrotask(flush);
    }
  }).observe(document.body, {
    childList: true,
    subtree: true,
    characterData: true,
    attributes: true,
    attributeFilter: ATTRS,
  });
}

if (typeof document !== 'undefined' && document.body) {
  initAutoTranslate();
}
