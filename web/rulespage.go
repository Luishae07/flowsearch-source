package main

// /rules: the page where a person edits their own block / boost lists, installs lists that others published, and publishes their own.
// Everything a person uses is kept in the browser (localStorage "fs_rules"):
//   {"mine":{"block":["pinterest.com"],"boost":["wikipedia.org"]},"lists":[{"id":3,"name":"...","block":[...],"boost":[...],"on":true}]}
// rulesJS (below) is on every page: on a results page it hides blocked results, moves boosted ones up, and adds small "Block" / "Boost" buttons.

import (
	"fmt"
	"net/http"
)

func init() { http.HandleFunc("/rules", rulesPage) }

const rulesPageCSS = `<style>
.rl{max-width:860px;margin:0 auto;padding:6px 4px 60px}
.rl h1{margin:0 0 6px;font-size:clamp(30px,4.4vw,44px);letter-spacing:-.04em}
.rl .lead{opacity:.75;font-size:17px;max-width:40em;margin:0 0 22px}
.rl h2{margin:34px 0 10px;font-size:22px;letter-spacing:-.02em}
.rl p,.rl li{line-height:1.6}
.rl .box{padding:18px 20px;border:1px solid rgba(127,127,127,.28);border-radius:16px;margin:0 0 14px}
.rl .two{display:grid;grid-template-columns:1fr 1fr;gap:14px}
.rl label{display:block;font-weight:600;margin:0 0 6px}
.rl textarea,.rl input[type=text]{width:100%;box-sizing:border-box;padding:10px 12px;border:1px solid rgba(127,127,127,.35);border-radius:10px;background:transparent;color:inherit;font:14px ui-monospace,Menlo,monospace}
.rl textarea{min-height:150px}
.rl input[type=text]{font:inherit;margin-bottom:10px}
.rl button,.rl .btn{font:inherit;padding:8px 16px;border-radius:999px;border:1px solid rgba(127,127,127,.4);background:none;color:inherit;cursor:pointer;text-decoration:none;display:inline-block}
.rl button.go{background:var(--nv-acc,#1a73e8);color:var(--nv-bg,#fff);border-color:transparent;font-weight:700}
.rl .meta{opacity:.7;font-size:13.5px}
.rl .row{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin-top:10px}
.rl .card h3{margin:0 0 2px;font-size:17px}
.rl .tag{display:inline-block;margin-left:6px;padding:1px 9px;border-radius:999px;background:rgba(127,127,127,.18);font-size:12px}
.rl .err{color:#d93025}
.rl .ok{color:#1e8e3e}
@media(max-width:700px){.rl .two{grid-template-columns:1fr}}
</style>`

func rulesPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	body := rulesPageCSS + `<div class=rl>
<h1>Rules</h1>
<p class=lead>Block websites you never want to see, and boost the ones you trust. Your rules stay in this browser and are applied here, so nobody learns what you block. You can also install lists that other people made, or publish your own.</p>

<h2>My rules</h2>
<div class=box>
<div class=two>
<div><label for=rlBlock>Block (one website a line)</label><textarea id=rlBlock placeholder="pinterest.com&#10;quora.com" spellcheck=false></textarea></div>
<div><label for=rlBoost>Boost (shown first)</label><textarea id=rlBoost placeholder="wikipedia.org&#10;man7.org" spellcheck=false></textarea></div>
</div>
<div class=row><button class=go id=rlSave type=button>Save</button><button id=rlExport type=button>Export file</button><label class=btn style="margin:0;font-weight:400">Import file<input id=rlImport type=file accept=".json,application/json" hidden></label><span class=meta id=rlMsg></span></div>
<p class=meta>Write a website like <code>example.com</code>. A rule for a website also covers its subdomains. Blocked results are hidden on the results page, with a note that shows how many; they can be shown again with one click.</p>
</div>

<h2>Installed lists</h2>
<div id=rlInst><p class=meta>No lists installed.</p></div>

<h2>Lists from other people</h2>
<div id=rlAll><p class=meta>Loading ...</p></div>

<h2>Publish my rules</h2>
<div class=box>
<p class=meta>This publishes the two lists above as a list that anybody can install. It needs a <a href="/forum/signup">Flowforum</a> account (a name and a password). The name of the account is shown as the author, and the websites in the list are public.</p>
<label for=rlName>Name of the list</label><input type=text id=rlName maxlength=60 placeholder="Anti-SEO-spam">
<label for=rlDescr>What it is for</label><input type=text id=rlDescr maxlength=300 placeholder="Content farms and copy sites I never want in results">
<div class=row><button class=go id=rlPub type=button>Publish</button><span class=meta id=rlPubMsg></span></div>
</div>
</div>
<script>(function(){
var $=function(i){return document.getElementById(i)};
function get(){var o={mine:{block:[],boost:[]},lists:[]};try{var s=JSON.parse(localStorage.getItem('fs_rules')||'null');if(s&&s.mine)o=s}catch(e){}o.lists=o.lists||[];return o}
function put(o){try{localStorage.setItem('fs_rules',JSON.stringify(o))}catch(e){}}
function clean(t){var seen={},out=[];String(t||'').split(/[\s,]+/).forEach(function(x){x=x.toLowerCase().replace(/^https?:\/\//,'').replace(/^www\./,'').replace(/\/.*$/,'');if(x&&x.indexOf('.')>0&&!seen[x]){seen[x]=1;out.push(x)}});return out}
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function ago(t){var d=Math.max(1,Math.floor(Date.now()/1000-t));return d<86400?'today':Math.floor(d/86400)+' d ago'}
var all=[];
function drawMine(){var o=get();$('rlBlock').value=o.mine.block.join('\n');$('rlBoost').value=o.mine.boost.join('\n')}
function drawInst(){
  var o=get(),box=$('rlInst');box.textContent='';
  if(!o.lists.length){box.innerHTML='<p class=meta>No lists installed.</p>';return}
  o.lists.forEach(function(l,i){
    var d=document.createElement('div');d.className='box card';
    d.innerHTML='<h3>'+esc(l.name)+'</h3><div class=meta>'+(l.block||[]).length+' blocked · '+(l.boost||[]).length+' boosted</div><div class=row><label style="margin:0;font-weight:400"><input type=checkbox '+(l.on!==false?'checked':'')+'> in use</label><button type=button>Uninstall</button></div>';
    d.querySelector('input').onchange=function(){var s=get();s.lists[i].on=this.checked;put(s)};
    d.querySelector('button').onclick=function(){var s=get();s.lists.splice(i,1);put(s);drawInst();drawAll()};
    box.appendChild(d);
  });
}
function drawAll(){
  var box=$('rlAll'),o=get();box.textContent='';
  if(!all.length){box.innerHTML='<p class=meta>No lists have been published yet. Be the first.</p>';return}
  all.forEach(function(l){
    var have=o.lists.some(function(x){return x.id===l.id});
    var d=document.createElement('div');d.className='box card';
    d.innerHTML='<h3>'+esc(l.name)+'<span class=tag>'+l.blocks+' blocked</span><span class=tag>'+l.boosts+' boosted</span></h3><p style="margin:4px 0">'+esc(l.descr)+'</p><div class=meta>by '+esc(l.author)+' · '+ago(l.created)+' · '+l.installs+' installs</div><div class=row><button type=button class='+(have?'':'go')+'>'+(have?'Installed':'Install')+'</button><a class=btn href="/forum/api/rules/list?id='+l.id+'" target=_blank rel=noopener>See the websites</a></div>';
    var b=d.querySelector('button');
    b.onclick=function(){
      if(have)return;
      b.disabled=true;
      fetch('/forum/api/rules/list?id='+l.id).then(function(r){return r.json()}).then(function(x){
        var s=get();s.lists.push({id:x.id,name:x.name,block:x.block||[],boost:x.boost||[],on:true});put(s);
        fetch('/forum/api/rules/installed',{method:'POST',headers:{'content-type':'application/json','x-ff':'1'},body:JSON.stringify({id:x.id})}).catch(function(){});
        l.installs++;drawInst();drawAll();
      }).catch(function(){b.disabled=false});
    };
    box.appendChild(d);
  });
}
$('rlSave').onclick=function(){var o=get();o.mine.block=clean($('rlBlock').value);o.mine.boost=clean($('rlBoost').value);put(o);drawMine();$('rlMsg').textContent='Saved. '+o.mine.block.length+' blocked, '+o.mine.boost.length+' boosted.'};
$('rlExport').onclick=function(){var o=get();var a=document.createElement('a');a.href=URL.createObjectURL(new Blob([JSON.stringify({name:'my rules',block:o.mine.block,boost:o.mine.boost},null,2)],{type:'application/json'}));a.download='flowsearch-rules.json';a.click()};
$('rlImport').onchange=function(){var f=this.files[0];if(!f)return;var rd=new FileReader();rd.onload=function(){try{var j=JSON.parse(rd.result),o=get();o.mine.block=clean((o.mine.block.concat(j.block||[])).join('\n'));o.mine.boost=clean((o.mine.boost.concat(j.boost||[])).join('\n'));put(o);drawMine();$('rlMsg').textContent='Imported.'}catch(e){$('rlMsg').textContent='That file is not a rules file.'}};rd.readAsText(f)};
$('rlPub').onclick=function(){
  var o=get(),m=$('rlPubMsg');m.className='meta';m.textContent='Publishing ...';
  fetch('/forum/api/rules/publish',{method:'POST',headers:{'content-type':'application/json','x-ff':'1'},body:JSON.stringify({name:$('rlName').value,descr:$('rlDescr').value,block:o.mine.block,boost:o.mine.boost})})
   .then(function(r){return r.json().then(function(j){return {ok:r.ok,status:r.status,j:j}})})
   .then(function(x){
     if(x.ok){m.className='meta ok';m.textContent='Published. Thank you.';load()}
     else if(x.status===401){m.className='meta err';m.innerHTML='Log in to Flowforum first: <a href="/forum/login">log in</a> or <a href="/forum/signup">sign up</a>, then come back.'}
     else{m.className='meta err';m.textContent=x.j.error||'It did not work.'}
   }).catch(function(){m.className='meta err';m.textContent='It did not work.'});
};
function load(){fetch('/forum/api/rules/lists').then(function(r){return r.json()}).then(function(j){all=j.lists||[];drawAll()}).catch(function(){$('rlAll').innerHTML='<p class=meta>The lists could not be loaded.</p>'})}
drawMine();drawInst();load();
})();</script>`
	fmt.Fprint(w, page("Rules - Flowsearch", "", body))
}

// rulesJS is on every page. On a results page: blocked results are hidden (a note says how many and shows them again), boosted results move up,
// and every result gets small "Block" and "Boost" buttons. The rules are read from localStorage only; nothing is sent anywhere.
const rulesJS = `<style>.fs-rl{margin-left:8px;opacity:0;transition:opacity .15s;white-space:nowrap}article.r:hover .fs-rl,article.r:focus-within .fs-rl{opacity:1}.fs-rl a{margin-left:8px;font-size:12px;cursor:pointer;color:inherit;opacity:.7;text-decoration:underline}.fs-rl a:hover{opacity:1}.fs-note{margin:0 0 12px;padding:9px 14px;border-radius:12px;background:rgba(127,127,127,.14);font-size:13.5px}.fs-note a{cursor:pointer;text-decoration:underline}.fs-boost{border-left:3px solid var(--nv-acc,#1a73e8)}@media(hover:none){.fs-rl{opacity:.8}}</style><script>(function(){
var arts=[].slice.call(document.querySelectorAll('article.r'));if(!arts.length)return;
var holder=arts[0].parentNode;
function get(){var o={mine:{block:[],boost:[]},lists:[]};try{var s=JSON.parse(localStorage.getItem('fs_rules')||'null');if(s&&s.mine)o=s}catch(e){}o.lists=o.lists||[];return o}
function put(o){try{localStorage.setItem('fs_rules',JSON.stringify(o))}catch(e){}}
function sets(o){var b={},u={};function add(m,a){(a||[]).forEach(function(h){m[h]=1})}add(b,o.mine.block);add(u,o.mine.boost);o.lists.forEach(function(l){if(l.on!==false){add(b,l.block);add(u,l.boost)}});return {b:b,u:u}}
function hit(m,host){var h=host.toLowerCase().replace(/^www\./,'');while(h.indexOf('.')>0){if(m[h])return true;h=h.slice(h.indexOf('.')+1)}return false}
function hostOf(a){var t=a.querySelector('a.t');try{return new URL(t.href).hostname}catch(e){return ''}}
var showAll=false,note=null,order=arts.slice();
function apply(){
  var o=get(),s=sets(o),hidden=0,boosted=[];
  order.forEach(function(a){
    var h=hostOf(a);a.classList.remove('fs-boost');
    var bl=h&&hit(s.b,h);
    a.style.display=bl&&!showAll?'none':'';
    if(bl)hidden++;
    if(!bl&&h&&hit(s.u,h)){a.classList.add('fs-boost');boosted.push(a)}
  });
  boosted.slice().reverse().forEach(function(a){holder.insertBefore(a,order.filter(function(x){return x.parentNode===holder})[0]||a)});
  var first=holder.querySelector('article.r');
  if(!note){note=document.createElement('p');note.className='fs-note'}
  if(hidden||boosted.length){
    note.innerHTML=(hidden?hidden+' result'+(hidden>1?'s':'')+' hidden by your rules. <a data-k=show>'+(showAll?'Hide them':'Show them')+'</a> · ':'')+(boosted.length?boosted.length+' boosted · ':'')+'<a href="/rules">Edit rules</a>';
    if(!note.parentNode&&first)holder.insertBefore(note,first);
    var sh=note.querySelector('[data-k=show]');if(sh)sh.onclick=function(){showAll=!showAll;apply()};
  }else if(note.parentNode)note.parentNode.removeChild(note);
}
function addBtn(a){
  var site=a.querySelector('.site');if(!site)return;var h=hostOf(a).replace(/^www\./,'');if(!h)return;
  var sp=document.createElement('span');sp.className='fs-rl';
  function mk(t,k){var x=document.createElement('a');x.textContent=t;x.onclick=function(){var o=get(),l=o.mine[k];if(l.indexOf(h)<0)l.push(h);if(k==='block')o.mine.boost=o.mine.boost.filter(function(y){return y!==h});else o.mine.block=o.mine.block.filter(function(y){return y!==h});put(o);apply()};return x}
  sp.appendChild(mk('Block site','block'));sp.appendChild(mk('Boost','boost'));site.appendChild(sp);
}
arts.forEach(addBtn);apply();
})();</script>`
