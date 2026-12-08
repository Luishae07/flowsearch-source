package main

// "Cosmos": the look of every inner page (header, search results, side boxes). The rules carry the prefix "html body " so they beat the older styles.
// The search page has its own markup (sx-*): result rows, tabs, the count line, notes, page buttons, related searches, and a small script (sxJS).

const sxCSS = `
html body .sx-head{position:sticky;top:0;z-index:40;background:rgba(3,4,12,.82);backdrop-filter:blur(14px);-webkit-backdrop-filter:blur(14px);border:0;box-shadow:none}
html body .sx-bar{max-width:1200px;margin:0 auto;padding:12px 20px;display:flex;align-items:center;gap:20px}
html body .sx-bar .sbox{flex:1;min-width:0;max-width:640px;margin:0;position:relative;display:block}
html body .sx-bar .sbox input{width:100%;height:46px;padding:0 100px 0 20px;border-radius:23px;border:0;background:rgba(40,46,92,.55);color:#f2f4ff;font-size:16.5px;box-shadow:none}
html body .sx-bar .sbox input::placeholder{color:#8b93bd}
html body .sx-bar .sbox input:focus{outline:none;background:rgba(52,60,118,.7);box-shadow:0 0 0 2px rgba(150,170,255,.5)}
html body .sx-bar .sbox button{position:absolute;right:5px;top:5px;bottom:5px;height:auto;border:0;border-radius:18px;padding:0 20px;background:#dfe5ff;color:#06081a;font-weight:700;cursor:pointer}
html body .sx-nav{margin-left:auto;display:flex;gap:2px;flex-wrap:wrap}
html body .sx-nav a{padding:8px 12px;border-radius:12px;color:#9aa3cc;text-decoration:none;font-size:14.5px}
html body .sx-nav a:hover{color:#fff;background:rgba(70,80,150,.35)}
html body .sx-wrap{max-width:1200px;margin:0 auto;padding:12px 20px 48px}
html body .sx-wrap .layout{display:grid;grid-template-columns:minmax(0,1fr) 340px;gap:32px;align-items:start;justify-content:stretch}
html body .sx-wrap .layout:has(.side:empty){grid-template-columns:minmax(0,900px);justify-content:center}
html body .sx-wrap .side{min-width:0}
html body .sx-wrap .side:empty{display:none}
html body .sx-wrap .side>*{margin-bottom:14px}
/* tabs, the count line, notes */
html body .sx-tabs{display:flex;flex-wrap:wrap;gap:4px;margin:6px 0 0}
html body .sx-tabs a{padding:8px 16px;border-radius:999px;color:#a3acd4;font-size:15px;text-decoration:none;background:none;border:0}
html body .sx-tabs a:hover{color:#fff;background:rgba(60,70,140,.35)}
html body .sx-tabs a.on{background:#dfe5ff;color:#06081a;font-weight:700}
html body .sx-meta{margin:14px 4px 16px;color:#8b93bd;font-size:14px}
html body .sx-note{margin:12px 0;padding:12px 18px;border-radius:16px;background:rgba(40,46,100,.45);color:#d6dbf5;font-size:15px}
html body .sx-note a{color:#a9c1ff}
/* a result: text on the left, the preview on the right */
html body .sx-wrap article.sx-r{display:flex;align-items:flex-start;gap:20px;position:relative;margin:0 0 14px;padding:20px 22px;border:0;border-radius:20px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78));box-shadow:0 12px 34px -20px #000;animation:none;transition:background .15s,transform .15s}
html body .sx-wrap article.sx-r::before{display:none}
html body .sx-wrap article.sx-r:hover{background:linear-gradient(145deg,rgba(32,38,82,.8),rgba(14,18,42,.84));transform:translateY(-2px)}
html body .sx-main{flex:1;min-width:0}
html body .sx-wrap article.sx-r .shot{flex:0 0 auto;order:2;float:none;width:172px;height:108px;margin:0;border:0;border-radius:14px;object-fit:cover;background:#0b0e24}
html body .sx-src{display:flex;align-items:center;gap:8px;margin:0 0 6px;font-size:13px;color:#8b93bd;overflow:hidden;white-space:nowrap}
html body .sx-src b{color:#d9defa;font-weight:600}
html body .sx-src i{font-style:normal;opacity:.7;overflow:hidden;text-overflow:ellipsis}
html body .sx-wrap a.sx-t{display:block;font-size:21px;line-height:1.3;font-weight:600;letter-spacing:-.01em;color:#b6c7ff;text-decoration:none;overflow-wrap:anywhere;margin:0}
html body .sx-wrap a.sx-t:hover{color:#8fb0ff;text-decoration:underline}
html body .sx-wrap a.sx-t:visited{color:#c4b5ff}
html body .sx-snip{margin:8px 0 0;font-size:15.5px;line-height:1.6;color:#c9cfee;opacity:1}
html body .sx-wrap mark{background:rgba(255,205,130,.25);color:#fff;box-shadow:none;border-radius:3px}
/* side boxes, blocks, empty page */
html body .sx-wrap .kp,html body .sx-wrap .vblock,html body .sx-wrap .fcard,html body .sx-empty{border:0;border-radius:20px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78));box-shadow:0 12px 34px -20px #000}
html body .sx-empty{padding:26px 28px;margin-top:16px}
html body .sx-empty h2{margin:0 0 10px}
/* page buttons, related searches */
html body .sx-pager{display:flex;gap:6px;justify-content:center;flex-wrap:wrap;margin:28px 0}
html body .sx-pager .pbtn{min-width:40px;text-align:center;border:0;border-radius:999px;background:rgba(30,35,76,.6);color:#c9cfee;padding:9px 14px}
html body .sx-pager .pbtn:hover{background:rgba(70,82,170,.65);color:#fff;text-decoration:none}
html body .sx-pager .pbtn.cur{background:#dfe5ff;color:#06081a;font-weight:700}
html body .sx-related{margin:10px 0 0;padding:20px 22px;border-radius:20px;background:rgba(20,24,52,.55)}
html body .sx-related h4{margin:0 0 12px;font-size:13px;letter-spacing:.08em;text-transform:uppercase;color:#8b93bd;font-weight:600}
html body .sx-related .chips2{display:flex;flex-wrap:wrap;gap:8px}
/* view switch (list / grid), action row under a result, shortcut panel */
html body .sx-views{display:inline-flex;gap:2px;margin-left:auto;padding:3px;border-radius:999px;background:rgba(30,35,76,.6)}
html body .sx-views button{padding:6px 14px;font-size:13.5px;background:none;color:#a3acd4}
html body .sx-views button.on{background:#dfe5ff;color:#06081a;font-weight:700}
html body .sx-toprow{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
html body .sx-acts{display:flex;gap:6px;margin-top:12px;opacity:0;transition:opacity .15s}
html body .sx-wrap article.sx-r:hover .sx-acts,html body .sx-wrap article.sx-r:focus-within .sx-acts{opacity:1}
html body .sx-acts a,html body .sx-acts button{padding:5px 12px;font-size:12.5px;border-radius:999px;background:rgba(50,58,120,.5);color:#c9d2f5;border:0;cursor:pointer;text-decoration:none}
html body .sx-acts a:hover,html body .sx-acts button:hover{background:rgba(80,95,190,.6);color:#fff;text-decoration:none}
html body .sx-grid .sx-wrap article.sx-r,html body .results.sx-grid article.sx-r{display:block}
html body .results.sx-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}
html body .results.sx-grid>*{grid-column:1 / -1}
html body .results.sx-grid>article.sx-r{grid-column:auto;margin:0;display:flex;flex-direction:column}
html body .results.sx-grid>article.sx-r .shot{order:-1;width:100%;height:150px;margin-bottom:12px}
html body .sx-help{position:fixed;inset:0;z-index:90;display:none;align-items:center;justify-content:center;background:rgba(2,3,10,.7);backdrop-filter:blur(6px)}
html body .sx-help.show{display:flex}
html body .sx-help div{width:min(440px,92vw);padding:26px 28px;border-radius:22px;background:#0d1030;box-shadow:0 30px 80px -20px #000}
html body .sx-help h3{margin:0 0 14px}
html body .sx-help p{margin:8px 0;display:flex;justify-content:space-between;gap:14px;color:#c9cfee}
html body .sx-help kbd{padding:2px 9px;border-radius:8px;background:rgba(70,80,160,.5);color:#fff;font:600 13px ui-monospace,Menlo,monospace}
/* room to breathe on the search page */
html body .sx-bar{padding:18px 28px}
html body .sx-wrap{padding:24px 28px 70px}
html body .sx-wrap .layout{gap:44px}
html body .sx-wrap article.sx-r{padding:28px 30px;margin-bottom:22px;gap:28px}
html body .sx-src{margin-bottom:10px}
html body .sx-wrap a.sx-t{line-height:1.4}
html body .sx-snip{margin-top:12px;line-height:1.7}
html body .sx-acts{margin-top:18px}
html body .sx-meta{margin:22px 4px 26px}
html body .sx-tabs{gap:8px;margin-top:10px}
html body .sx-tabs a{padding:10px 20px}
html body .sx-note{padding:16px 22px;margin:20px 0}
html body .sx-pager{margin:44px 0;gap:10px}
html body .sx-box{padding:26px 28px;margin-bottom:22px}
html body .sx-rail h4,html body .sx-box h4{margin:30px 0 12px}
html body .sx-kinds a,html body .sx-hosts a,html body .sx-rel a{padding:12px 14px}
html body .sx-tips{gap:18px}
html body .sx-related{padding:28px 30px;margin-top:20px}
html body .results.sx-grid{gap:22px}
/* fix for "cramped": fewer columns until the screen is really wide, thinner extras, smaller previews */
html body .sx-wrap{max-width:1240px;padding:20px 24px 60px}
html body .sx-wrap .layout.sx-3{grid-template-columns:minmax(0,1fr) 320px;gap:36px}
html body .sx-rail{display:none}
html body .sx-3 .sx-tabs{display:flex}
html body .sx-wrap article.sx-r{padding:24px 26px;gap:22px}
html body .sx-wrap article.sx-r .shot{width:150px;height:94px}
@media (min-width:1500px){html body .sx-wrap{max-width:1500px}html body .sx-wrap .layout.sx-3{grid-template-columns:200px minmax(0,1fr) 340px}html body .sx-rail{display:block}html body .sx-3 .sx-tabs{display:none}}
@media (max-width:1000px){html body .sx-wrap .layout.sx-3{display:flex;flex-direction:column}}
/* phones: shorter results page */
@media (max-width:700px){
 html body .sx-wrap{padding:8px 12px 30px}
 html body .sx-wrap article.sx-r{padding:14px 14px;margin-bottom:10px;gap:10px}
 html body .sx-snip{-webkit-line-clamp:3;display:-webkit-box;-webkit-box-orient:vertical;overflow:hidden;margin-top:6px;line-height:1.5}
 html body .sx-acts{display:none}
 html body .sx-meta{margin:10px 2px 10px}
 html body .sx-related,html body .sx-3 .side .sx-box{display:none}
 html body .sx-pager{margin:20px 0}
 html body .sx-tabs{flex-wrap:nowrap;overflow-x:auto;gap:4px}html body .sx-tabs a{white-space:nowrap;padding:8px 14px}
 html body .sx-views{display:none}
}
/* back to top button (sxJS) */
html body .sx-top{position:fixed;right:22px;bottom:22px;z-index:50;width:46px;height:46px;border-radius:50%;padding:0;background:#dfe5ff;color:#06081a;font-size:20px;font-weight:700;opacity:0;pointer-events:none;transform:translateY(8px);transition:opacity .2s,transform .2s;cursor:pointer;border:0}
html body .sx-top.show{opacity:1;pointer-events:auto;transform:none}
html body .sx-top:hover{background:#fff}
@media (max-width:900px){
 html body .sx-bar{flex-wrap:wrap;gap:10px}
 html body .sx-bar .sbox{order:3;flex-basis:100%;max-width:none}
 html body .sx-nav{margin-left:auto}
 html body .sx-wrap .layout{display:flex;flex-direction:column;gap:16px}
 html body .sx-wrap article.sx-r{padding:15px 16px;gap:12px}
 html body .sx-wrap article.sx-r .shot{width:92px;height:58px}
 html body .sx-wrap a.sx-t{font-size:18px}
}
@media (prefers-reduced-motion:reduce){html body .sx-wrap article.sx-r,html body .sx-top{transition:none}html body .sx-wrap article.sx-r:hover{transform:none}}
`

// sxJS: a round "back to top" button that shows after the page has been scrolled, and the key "g" then "g"... kept simple: only the button.
const sxJS = `<button class=sx-top id=sxtop type=button aria-label="Back to top">↑</button><div class=sx-help id=sxhelp><div><h3>Keyboard</h3><p><span>Search</span><kbd>/</kbd></p><p><span>Next / previous result</span><span><kbd>j</kbd> <kbd>k</kbd></span></p><p><span>Open the result</span><kbd>Enter</kbd></p><p><span>List or grid</span><kbd>g</kbd></p><p><span>This help</span><kbd>?</kbd></p><p><span>Close</span><kbd>Esc</kbd></p></div></div><script>(function(){
  var b=document.getElementById('sxtop'),help=document.getElementById('sxhelp'),res=document.querySelector('.results');
  function on(){if(b)b.classList.toggle('show',(window.scrollY||0)>700)}
  addEventListener('scroll',on,{passive:true});on();
  if(b)b.addEventListener('click',function(){window.scrollTo({top:0,behavior:'smooth'})});
  // the searches of this browser, kept here only: the home page shows them
  try{var lay=document.querySelector('.layout'),q=lay&&lay.dataset.q;if(q){var l=JSON.parse(localStorage.getItem('fs_recent')||'[]').filter(function(x){return x!==q});l.unshift(q);localStorage.setItem('fs_recent',JSON.stringify(l.slice(0,8)))}}catch(e){}
  // list / grid
  var tabs=document.querySelector('.sx-tabs'),mode='list';try{mode=localStorage.getItem('fs_view')||'list'}catch(e){}
  var views=document.createElement('span');views.className='sx-views';
  views.innerHTML='<button type=button data-v=list>List</button><button type=button data-v=grid>Grid</button>';
  function setMode(m){mode=m;if(res)res.classList.toggle('sx-grid',m==='grid');[].forEach.call(views.children,function(x){x.classList.toggle('on',x.dataset.v===m)});try{localStorage.setItem('fs_view',m)}catch(e){}}
  if(tabs&&res){var row=document.createElement('div');row.className='sx-toprow';tabs.parentNode.insertBefore(row,tabs);row.appendChild(tabs);row.appendChild(views);
    views.addEventListener('click',function(e){var v=e.target.dataset&&e.target.dataset.v;if(v)setMode(v)});setMode(mode)}
  // under every result: copy the link, the page about the website, open in a new tab
  [].forEach.call(document.querySelectorAll('article.sx-r'),function(a){
    var t=a.querySelector('a.t'),m=a.querySelector('.sx-main');if(!t||!m)return;
    var h=t.getAttribute('href'),host='';try{host=new URL(h).hostname.replace(/^www\./,'')}catch(e){}
    var d=document.createElement('div');d.className='sx-acts';
    var c=document.createElement('button');c.type='button';c.textContent='Copy link';
    c.addEventListener('click',function(){(navigator.clipboard?navigator.clipboard.writeText(h):Promise.reject()).then(function(){c.textContent='Copied';setTimeout(function(){c.textContent='Copy link'},1400)}).catch(function(){})});
    d.appendChild(c);
    if(host){var s=document.createElement('a');s.href='/site/'+encodeURIComponent(host);s.textContent='About '+host;d.appendChild(s)}
    var n=document.createElement('a');n.href=h;n.target='_blank';n.rel='noopener noreferrer';n.textContent='New tab';d.appendChild(n);
    m.appendChild(d);
  });
  // keys: g switches the view, ? shows the help
  document.addEventListener('keydown',function(e){
    if(e.ctrlKey||e.metaKey||e.altKey||/INPUT|TEXTAREA|SELECT/.test((document.activeElement||{}).tagName))return;
    if(e.key==='?'){e.preventDefault();help.classList.toggle('show')}
    else if(e.key==='Escape')help.classList.remove('show');
    else if(e.key==='g'&&res){setMode(mode==='grid'?'list':'grid')}
  });
  help.addEventListener('click',function(e){if(e.target===help)help.classList.remove('show')});
})();</script>`
