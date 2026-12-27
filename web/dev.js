(() => {
  const tools = [/*tools*/];
  if (window.top !== window || !tools.length || document.querySelector('nz-dev-tools')) return;
  const host = document.createElement('nz-dev-tools'), root = host.attachShadow({ mode: 'open' }), css = new CSSStyleSheet();
  // a sheet from JavaScript also works on pages that block inline styles
  css.replaceSync(`
:host{all:initial;position:fixed;right:16px;bottom:16px;z-index:2147483000;color-scheme:var(--nz-scheme,light dark);font:13px/1.4 var(--nz-font,Iosevka,ui-monospace,Menlo,Consolas,monospace)}
details{display:flex;flex-direction:column;align-items:flex-end}
nav{background:var(--nz-panel,#fff);color:var(--nz-text,#222);border:1px solid var(--nz-line,#c8c8c8)}
summary{list-style:none;cursor:pointer;display:grid;place-items:center;width:56px;height:56px;margin-left:auto;background:#1f2d3d;color:#6fd39a;border:2px solid #ffc531}
svg{width:38px;height:38px;fill:none;stroke:currentColor;stroke-width:1.8;stroke-linecap:square}
summary::-webkit-details-marker{display:none}
nav{position:absolute;right:0;bottom:calc(100% + 6px);width:max-content;max-width:calc(100vw - 32px)}
a{display:flex;justify-content:space-between;gap:24px;padding:8px 12px;color:inherit;text-decoration:none}
a+a{border-top:1px solid var(--nz-line2,#dcdcdc)}
a span{color:var(--nz-muted,#636363)}
a:hover,a[aria-current]{background:var(--nz-head,#e9e9e9)}
a[aria-current]{font-weight:700}
summary:hover{filter:brightness(1.2)}
:focus-visible{outline:2px solid var(--nz-primary,#1f5fa8);outline-offset:-2px}
summary:focus-visible{outline-offset:2px}
@media print{:host{display:none}}`);
  root.adoptedStyleSheets = [css];
  const make = (tag, text = '') => Object.assign(document.createElement(tag), { textContent: text });
  const box = make('details'), button = make('summary'), list = make('nav');
  button.title = 'Developer tools';
  button.setAttribute('aria-label', 'Developer tools');
  button.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9.5 5.5L7.5 3M14.5 5.5l2-2.5M7 11L3.5 8.5M17 11l3.5-2.5M7 14.5H3M17 14.5h4M7.5 17.5L4.5 20.5M16.5 17.5l3 3"/><path fill="#ffc531" stroke="none" d="M8 10V8.5a4 4 0 0 1 8 0V10z"/><path fill="#f0443a" stroke="none" d="M6.5 10h11v5a5.5 5.5 0 0 1-11 0z"/><path stroke="#1f2d3d" stroke-width="1.2" d="M12 10v10.5"/><path fill="#1f2d3d" stroke="none" d="M8.2 12h2v2h-2zM13.8 12h2v2h-2zM8.8 16h2v2h-2zM13.2 16h2v2h-2z"/></svg>';
  list.setAttribute('aria-label', 'Developer tools');
  for (const { name, url } of tools) {
    const link = make('a', name);
    link.href = url;
    link.append(make('span', url));
    if (location.pathname === url) link.setAttribute('aria-current', 'page');
    list.append(link);
  }
  box.append(button, list);
  root.append(box);
  document.addEventListener('click', event => { if (event.target !== host) box.open = false; });
  root.addEventListener('keydown', event => { if (event.key === 'Escape') { box.open = false; button.focus(); } });
  document.body.append(host);
})();
