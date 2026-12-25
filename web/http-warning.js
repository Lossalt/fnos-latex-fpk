/* fnOS LaTeX: show a clear warning when the page is not a secure context. */
(function () {
  'use strict';

  function isInsecure() {
    if (typeof window.isSecureContext === 'boolean') return !window.isSecureContext;
    if (location.protocol === 'https:') return false;
    var host = location.hostname;
    return host !== 'localhost' && host !== '127.0.0.1' && host !== '[::1]';
  }

  if (!isInsecure()) return;

  var httpsUrl = 'https://' + location.hostname + ':5667/';

  function show() {
    if (document.getElementById('fnos-latex-http-warning')) return;
    var banner = document.createElement('div');
    banner.id = 'fnos-latex-http-warning';
    banner.setAttribute('role', 'alert');
    banner.style.cssText = [
      'position:fixed',
      'z-index:2147483647',
      'left:0',
      'right:0',
      'top:0',
      'box-sizing:border-box',
      'padding:12px 16px',
      'background:#b42318',
      'color:#fff',
      'font:14px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI","Noto Sans CJK SC",sans-serif',
      'box-shadow:0 2px 8px rgba(0,0,0,.35)'
    ].join(';') + ';';

    var row = document.createElement('div');
    row.style.cssText = 'max-width:1200px;margin:0 auto;display:flex;flex-wrap:wrap;align-items:center;gap:8px 16px;';

    var message = document.createElement('div');
    message.style.cssText = 'flex:1 1 420px;';
    message.textContent = '当前通过 HTTP 访问飞牛 LaTeX：浏览器禁用了 Web Crypto，访客、注册/登录和编译会报错。请改用 HTTPS 打开 fnOS（自签证书需先接受），再从桌面打开本应用；若使用 HTTPS 反向代理/域名，请用那个地址。';

    var link = document.createElement('a');
    link.href = httpsUrl;
    link.target = '_top';
    link.textContent = '打开 HTTPS 版 fnOS（默认 5667）';
    link.style.cssText = 'color:#fff;font-weight:600;text-decoration:underline;white-space:nowrap;';

    row.appendChild(message);
    row.appendChild(link);
    banner.appendChild(row);
    (document.body || document.documentElement).appendChild(banner);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', show);
  } else {
    show();
  }
})();
