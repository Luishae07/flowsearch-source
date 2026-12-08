package main

// The scripts of NOVA (nova.go). Plain JavaScript, no libraries. Everything is kept in this browser only (localStorage), nothing is sent anywhere.
//   * theme button: light / dark / system, remembered
//   * quick menu (Ctrl+K or the ⌘K button): a filter over a list of places; Enter on a text that matches nothing searches for it
//   * home page: the mode chips (Web, Forums, Videos ...) set the tab of the search; the last searches as chips; the Surprise me dropdown
//   * results page: the last searches are remembered, list / grid switch (key g), copy link / about site / new tab under each result
//   * back to top button
const novaJS = `<script>(function(){
  var doc=document,root=doc.documentElement;
  function $(i){return doc.getElementById(i)}
  function get(k,d){try{var v=localStorage.getItem(k);return v==null?d:v}catch(e){return d}}
  function set(k,v){try{localStorage.setItem(k,v)}catch(e){}}

  /* ---- theme: system -> light -> dark -> system ---- */
  var themes=['','light','dark'],tb=$('nvtheme');
  function applyTheme(t){if(t)root.setAttribute('data-theme',t);else root.removeAttribute('data-theme')}
  var saved=get('nv_theme','');if(themes.indexOf(saved)<0)saved='';applyTheme(saved);
  function themeLabel(){if(!tb)return;tb.title='Theme: '+(saved||'system')+' (click to change)';tb.textContent=saved==='dark'?'●':saved==='light'?'○':'◐'}
  themeLabel();
  if(tb)tb.addEventListener('click',function(){saved=themes[(themes.indexOf(saved)+1)%3];set('nv_theme',saved);applyTheme(saved);themeLabel()});

  /* ---- quick menu ---- */
  var pal=$('nvpalbox'),pq=$('nvpalq'),pl=$('nvpallist'),pb=$('nvpal'),sel=0;
  function rows(){return [].slice.call(pl.querySelectorAll('li')).filter(function(l){return !l.hidden})}
  function mark(){var r=rows();r.forEach(function(l,i){l.classList.toggle('on',i===sel)});if(r[sel])r[sel].scrollIntoView({block:'nearest'})}
  function openPal(){if(!pal)return;pal.hidden=false;pq.value='';filter();pq.focus()}
  function closePal(){if(pal)pal.hidden=true}
  function filter(){
    var v=pq.value.trim().toLowerCase();
    [].forEach.call(pl.querySelectorAll('li'),function(l){l.hidden=v!==''&&l.textContent.toLowerCase().indexOf(v)<0});
    sel=0;mark();
  }
  if(pal){
    pb&&pb.addEventListener('click',openPal);
    pq.addEventListener('input',filter);
    pal.addEventListener('mousedown',function(e){if(e.target===pal)closePal()});
    pq.addEventListener('keydown',function(e){
      var r=rows();
      if(e.key==='ArrowDown'){e.preventDefault();sel=Math.min(r.length-1,sel+1);mark()}
      else if(e.key==='ArrowUp'){e.preventDefault();sel=Math.max(0,sel-1);mark()}
      else if(e.key==='Escape'){closePal()}
      else if(e.key==='Enter'){
        e.preventDefault();
        if(r[sel]){location.href=r[sel].querySelector('a').href}
        else if(pq.value.trim()){location.href='/search?q='+encodeURIComponent(pq.value.trim())}
      }
    });
  }
  doc.addEventListener('keydown',function(e){
    if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();pal&&pal.hidden?openPal():closePal()}
  });

  /* ---- home: modes, recent searches, surprise me ---- */
  var modes=$('nvmodes');
  if(modes){
    var form=doc.querySelector('.nv-hero .nv-sbox'),tab=null,inp=form&&form.querySelector('input[name=q]');
    var holders={'':'Search the web',forums:'Search forum posts',videos:'Search videos',shopping:'Search products',stack:'Search Stack Overflow',packages:'Search packages (npm, Rust, Python)',webcams:'Search public cameras (volcanoes, roads)'};
    modes.addEventListener('click',function(e){
      var b=e.target.closest('button');if(!b||!form)return;
      [].forEach.call(modes.children,function(x){x.classList.toggle('on',x===b)});
      var m=b.dataset.m;if(m==='webcams'){if(e.isTrusted)location.href='/search?q=cameras&tab=webcams';return}
      if(!tab){tab=doc.createElement('input');tab.type='hidden';tab.name='tab';form.appendChild(tab)}
      tab.disabled=m==='';tab.value=m;
      if(inp){inp.placeholder=holders[m]||holders[''];inp.focus()}
      set('nv_mode',m);
    });
    var sm=get('nv_mode','');if(sm==='webcams'){set('nv_mode','');sm=''}var first=modes.querySelector('button[data-m="'+sm+'"]');if(first&&sm)first.click();
  }
  var rec=$('nvrecent');
  if(rec){
    var draw=function(){
      var l=[];try{l=JSON.parse(get('fs_recent','[]'))}catch(e){}
      rec.textContent='';
      l.slice(0,6).forEach(function(q){var a=doc.createElement('a');a.href='/search?q='+encodeURIComponent(q);a.textContent=q;rec.appendChild(a)});
      if(l.length){var x=doc.createElement('button');x.type='button';x.textContent='clear';x.onclick=function(){set('fs_recent','[]');draw()};rec.appendChild(x)}
    };draw();
  }
  var ps=$('nvpick'),pi=$('nvsite');
  if(ps&&pi){
    var f=function(){pi.hidden=ps.value!=='site';pi.disabled=ps.value!=='site';if(!pi.hidden)pi.focus()};
    ps.addEventListener('change',f);
    var k=get('surprise_pick','');if(k&&ps.querySelector('option[value="'+k+'"]'))ps.value=k;f();
    ps.form.addEventListener('submit',function(){set('surprise_pick',ps.value)});
  }

  /* ---- results: remember the search, list / grid, buttons under each result ---- */
  var lay=doc.querySelector('.layout'),res=doc.querySelector('.results');
  if(lay&&lay.dataset.q){
    var q=lay.dataset.q,l2=[];try{l2=JSON.parse(get('fs_recent','[]')).filter(function(x){return x!==q})}catch(e){}
    l2.unshift(q);set('fs_recent',JSON.stringify(l2.slice(0,8)));
  }
  var tabs=doc.querySelector('.seg2'),mode=get('nv_view','list');
  var views=doc.createElement('span');views.className='nv-views';
  views.innerHTML='<button type=button data-v=list>List</button><button type=button data-v=grid>Grid</button>';
  function setView(v){mode=v;if(res)res.classList.toggle('nv-grid',v==='grid');[].forEach.call(views.children,function(x){x.classList.toggle('on',x.dataset.v===v)});set('nv_view',v)}
  if(tabs&&res&&tabs.parentNode){
    var row=doc.createElement('div');row.className='nv-toprow';tabs.parentNode.insertBefore(row,tabs);row.appendChild(tabs);row.appendChild(views);
    views.addEventListener('click',function(e){var v=e.target.dataset&&e.target.dataset.v;if(v)setView(v)});setView(mode);
  }
  [].forEach.call(doc.querySelectorAll('article.nv-r'),function(a){
    var t=a.querySelector('a.t'),body=a.querySelector('.nv-body');if(!t||!body)return;
    var h=t.getAttribute('href'),host='';try{host=new URL(h).hostname.replace(/^www\./,'')}catch(e){}
    var d=doc.createElement('div');d.className='nv-acts';
    var c=doc.createElement('button');c.type='button';c.textContent='Copy link';
    c.addEventListener('click',function(){
      (navigator.clipboard?navigator.clipboard.writeText(h):Promise.reject()).then(function(){c.textContent='Copied';setTimeout(function(){c.textContent='Copy link'},1400)}).catch(function(){});
    });
    d.appendChild(c);
    if(host){var s=doc.createElement('a');s.href='/site/'+encodeURIComponent(host);s.textContent='About '+host;d.appendChild(s)}
    var n=doc.createElement('a');n.href=h;n.target='_blank';n.rel='noopener noreferrer';n.textContent='New tab';d.appendChild(n);
    body.appendChild(d);
  });
  doc.addEventListener('keydown',function(e){
    if(e.ctrlKey||e.metaKey||e.altKey||/INPUT|TEXTAREA|SELECT/.test((doc.activeElement||{}).tagName))return;
    if(e.key==='g'&&res&&tabs){setView(mode==='grid'?'list':'grid')}
  });

  /* ---- greeting by the time of day, example searches in the home search box ---- */
  var gr=$('nvgreet');
  if(gr){var hr=new Date().getHours();gr.textContent=hr<5?'Still up?':hr<12?'Good morning':hr<18?'Good afternoon':'Good evening'}
  var hin=doc.querySelector('.nv-hero .nv-sbox input[name=q]');
  if(hin&&!(window.matchMedia&&matchMedia('(prefers-reduced-motion: reduce)').matches)){
    var ex=['linux kernel scheduler','python asyncio tutorial','site:man7.org mmap','rust borrow checker','how does tcp work','docker permission denied'],xi=0;
    setInterval(function(){if(doc.hidden||doc.activeElement===hin||hin.value||(modes&&modes.querySelector('.on')&&modes.querySelector('.on').dataset.m))return;xi=(xi+1)%ex.length;hin.placeholder=ex[xi]},3200);
  }

  /* ---- small message, key list, theme key, reading progress ---- */
  var toast=$('nvtoast'),tt=0;
  function say(m){if(!toast)return;toast.textContent=m;toast.classList.add('show');clearTimeout(tt);tt=setTimeout(function(){toast.classList.remove('show')},1600)}
  doc.querySelectorAll('.nv-acts button').forEach(function(b){b.addEventListener('click',function(){say('Link copied')})});
  var hp=$('nvhelp');
  doc.addEventListener('keydown',function(e){
    if(e.ctrlKey||e.metaKey||e.altKey)return;
    if(e.key==='Escape'){if(hp)hp.hidden=true;return}
    if(/INPUT|TEXTAREA|SELECT/.test((doc.activeElement||{}).tagName))return;
    if(e.key==='?'&&hp){e.preventDefault();hp.hidden=!hp.hidden}
    else if(e.key==='t'&&tb){tb.click();say('Theme: '+(saved||'system'))}
  });
  if(hp)hp.addEventListener('mousedown',function(e){if(e.target===hp)hp.hidden=true});
  var pg=$('nvprog');
  if(pg)addEventListener('scroll',function(){var h=doc.documentElement.scrollHeight-innerHeight;pg.style.width=h>0?Math.min(100,(window.scrollY/h)*100)+'%':'0'},{passive:true});

  /* ---- back to top ---- */
  var up=$('nvtop');
  if(up){
    var on=function(){up.classList.toggle('show',(window.scrollY||0)>700)};
    addEventListener('scroll',on,{passive:true});on();
    up.addEventListener('click',function(){window.scrollTo({top:0,behavior:'smooth'})});
  }
})();</script>`
