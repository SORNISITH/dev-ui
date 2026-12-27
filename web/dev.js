(() => {
  const tools = [/*tools*/];
  if (window.top !== window || !tools.length || document.querySelector('nz-dev-tools')) return;
  const host = document.createElement('nz-dev-tools'), root = host.attachShadow({ mode: 'open' }), css = new CSSStyleSheet();
  // a sheet from JavaScript also works on pages that block inline styles
  css.replaceSync(`
:host{all:initial;position:fixed;right:16px;bottom:16px;z-index:2147483000;color-scheme:var(--nz-scheme,light dark);font:13px/1.4 var(--nz-font,Iosevka,ui-monospace,Menlo,Consolas,monospace)}
details{display:flex;flex-direction:column;align-items:flex-end}
summary,nav{background:var(--nz-panel,#fff);color:var(--nz-text,#222);border:1px solid var(--nz-line,#c8c8c8)}
summary{list-style:none;cursor:pointer;padding:6px 12px;font-weight:700;width:max-content;margin-left:auto}
summary::-webkit-details-marker{display:none}
nav{position:absolute;right:0;bottom:calc(100% + 6px);width:max-content;max-width:calc(100vw - 32px)}
a{display:flex;justify-content:space-between;gap:24px;padding:8px 12px;color:inherit;text-decoration:none}
a+a{border-top:1px solid var(--nz-line2,#dcdcdc)}
a span{color:var(--nz-muted,#636363)}
a:hover,a[aria-current],summary:hover{background:var(--nz-head,#e9e9e9)}
a[aria-current]{font-weight:700}
:focus-visible{outline:2px solid var(--nz-primary,#1f5fa8);outline-offset:-2px}
@media print{:host{display:none}}`);
  root.adoptedStyleSheets = [css];
  const make = (tag, text = '') => Object.assign(document.createElement(tag), { textContent: text });
  const box = make('details'), button = make('summary', 'Dev'), list = make('nav');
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
