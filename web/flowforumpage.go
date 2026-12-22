package main

// The page of Flowforum (/forum): one small single-page app, shown inside the Flowsearch frame (header, footer, theme). Every address starts with /forum.

const ffPage = `<style>
.ff{max-width:1000px;margin:0 auto;display:grid;grid-template-columns:minmax(0,1fr) 230px;gap:26px;align-items:start}
.ffbar{grid-column:1 / -1;display:flex;align-items:center;gap:14px;flex-wrap:wrap;padding:6px 0 4px}
.ffbar h1{margin:0;font-size:24px;letter-spacing:-.03em}
.ffbar h1 a{color:inherit;text-decoration:none}.ffbar h1 span{color:var(--nv-acc,#1a73e8)}
.ffbar nav{margin-left:auto;display:flex;gap:10px;align-items:center;font-size:14px;color:var(--nv-dim,#666)}
.ff .card{margin:0 0 12px;padding:15px 18px}
.ff .card h3{margin:0 0 4px;font-size:17px}.ff .card h3 a{color:inherit;text-decoration:none}
.ff .meta{color:var(--nv-dim,#666);font-size:13px}
.ff .prev{color:var(--nv-dim,#666);font-size:14px;margin:4px 0 0}
.ff button,.ff .btn{font:inherit;border:1px solid var(--nv-line,#ddd);background:var(--nv-surface,#fff);color:var(--nv-ink,#222);border-radius:10px;padding:7px 14px;cursor:pointer;text-decoration:none;display:inline-block}
.ff button.go{background:var(--nv-acc,#1a73e8);color:var(--nv-bg,#fff);border-color:var(--nv-acc,#1a73e8);font-weight:700}
.ff input,.ff textarea,.ff select{font:inherit;width:100%;background:var(--nv-bg,#fff);color:var(--nv-ink,#222);border:1px solid var(--nv-line,#ddd);border-radius:10px;padding:9px 12px;margin:0 0 10px;box-sizing:border-box}
.ff textarea{min-height:120px}
.ff .vote{display:inline-flex;gap:4px;align-items:center}.ff .vote button{padding:1px 8px}.ff .vote .on{background:var(--nv-acc,#1a73e8);color:var(--nv-bg,#fff)}
.ff .side a{display:block;padding:4px 0;text-decoration:none}
.ff .cm{margin:10px 0 0 16px;padding-left:12px;border-left:2px solid var(--nv-line,#ddd)}
.ff .body{white-space:pre-wrap;word-wrap:break-word}
.ff .th{float:right;width:84px;height:64px;object-fit:cover;border-radius:8px;margin-left:10px}
.ff .pimg{max-width:100%;border-radius:10px;margin-top:10px;display:block}
.ff .tabs a{margin-right:12px;text-decoration:none;color:var(--nv-dim,#666)}.ff .tabs a.on{color:var(--nv-acc,#1a73e8);font-weight:700}
.ff .err{color:#d93025;min-height:1.4em}
@media(max-width:760px){.ff{grid-template-columns:1fr}}
</style>
<div class="ff"><div class="ffbar"><h1><a href="/forum" data-l>Flow<span>forum</span></a></h1><nav id="ffnav"></nav></div>
<main id="ffmain"></main><aside class="side card" id="ffside"></aside></div>
<script>(function(){
var B="/forum";
var $=function(s){return document.querySelector(s)},ME=null,COMMS=[];
var esc=function(s){return String(s==null?"":s).replace(/[&<>"']/g,function(c){return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]})};
var lnk=function(s){return esc(s).replace(/https?:\/\/[^\s<]+/g,function(u){return '<a href="'+u+'" rel="nofollow noopener ugc" target="_blank">'+u+'</a>'})};
var ago=function(t){var s=Math.max(1,Math.floor(Date.now()/1000-t));return s<3600?Math.floor(s/60)+" min ago":s<86400?Math.floor(s/3600)+" h ago":Math.floor(s/86400)+" d ago"};
async function api(p,body){var o=body?{method:"POST",headers:{"content-type":"application/json","x-ff":"1"},body:JSON.stringify(body)}:{};var r=await fetch(B+p,o);var j=await r.json().catch(function(){return {error:"bad answer"}});if(!r.ok)throw new Error(j.error||"error");return j}
function go(u){history.pushState(null,"",B+u);route()}
document.addEventListener("click",function(e){var a=e.target.closest&&e.target.closest("#ffmain a[data-l],#ffside a[data-l],#ffnav a[data-l],.ffbar a[data-l]");if(a){e.preventDefault();var h=a.getAttribute("href");go(h.indexOf(B)===0?h.slice(B.length)||"/":h)}});
addEventListener("popstate",route);
function nav(){$("#ffnav").innerHTML=ME?'<span>'+esc(ME.name)+(ME.role==="admin"?" (admin)":"")+'</span><a data-l href="/new">New post</a><button id="lo">Log out</button><button id="da">Delete account</button>':'<a data-l href="/login">Log in</a><a data-l href="/signup">Sign up</a>';if(ME){$("#lo").onclick=async function(){await api("/api/logout",{});ME=null;nav();go("/")};$("#da").onclick=async function(){var p=prompt("This deletes your account for good. Your posts stay as [deleted]; delete them first if you want them gone. Type your password to confirm:");if(!p)return;try{await api("/api/account/delete",{password:p});ME=null;nav();go("/")}catch(e){alert(e.message)}}}}
function side(){$("#ffside").innerHTML='<b>Communities</b>'+COMMS.map(function(c){return '<a data-l href="/c/'+esc(c.name)+'">c/'+esc(c.name)+' <span class="meta">'+c.posts+'</span></a>'}).join("")+'<a data-l href="/newc">+ New community</a>'}
function card(p){return '<div class="card">'+(p.img?'<img class="th" src="'+B+'/img/'+p.img+'" alt="" loading="lazy">':'')+'<h3><a data-l href="/p/'+p.id+'">'+esc(p.title)+'</a></h3><div class="meta">'+p.score+' points · c/'+esc(p.community)+' · '+esc(p.author)+' · '+ago(p.created)+' · '+p.ncomments+' comments</div>'+(p.preview?'<p class="prev">'+esc(p.preview)+'</p>':'')+'</div>'}
async function feed(c,sort,page){var q=new URLSearchParams({sort:sort,page:page});if(c)q.set("c",c);var r=await api("/api/posts?"+q);var base=c?"/c/"+c:"/";
 $("#ffmain").innerHTML='<div class="tabs card">'+["hot","new","top"].map(function(s){return '<a data-l class="'+(s===sort?"on":"")+'" href="'+B+base+'?sort='+s+'">'+s+'</a>'}).join("")+(c?'<b>c/'+esc(c)+'</b>':'')+'</div>'+(r.posts.map(card).join("")||'<div class="card meta">No posts yet. <a data-l href="/new">Write the first one.</a></div>')+(r.more?'<a data-l class="btn" href="'+B+base+'?sort='+sort+'&page='+(page+1)+'">Older</a>':'')}
function votes(kind,id,score,mine){var v=mine[kind+id]||0;return '<span class="vote" data-k="'+kind+'" data-i="'+id+'"><button data-d="1" class="'+(v===1?"on":"")+'">▲</button><b>'+score+'</b><button data-d="-1" class="'+(v===-1?"on":"")+'">▼</button></span>'}
function tree(cs,mine,parent,pid){cs=cs||[];return cs.filter(function(c){return (c.parent_id||null)===parent}).map(function(c){return '<div class="cm"><div class="meta">'+esc(c.author)+' · '+ago(c.created)+'</div><div class="body">'+lnk(c.body)+'</div><div class="meta">'+votes("c",c.id,c.score,mine)+(ME?' <a href="#" data-reply="'+c.id+'">reply</a> <a href="#" data-del="c'+c.id+'">delete</a> <a href="#" data-rep="c'+c.id+'">report</a>':'')+'</div><div id="r'+c.id+'"></div>'+tree(cs,mine,c.id,pid)+'</div>'}).join("")}
async function post(id){var r=await api("/api/post?id="+id);var p=r.post;
 $("#ffmain").innerHTML='<div class="card"><h3>'+esc(p.title)+'</h3><div class="meta">'+votes("p",p.id,p.score,r.mine)+' c/'+esc(p.community)+' · '+esc(p.author)+' · '+ago(p.created)+(ME?' · <a href="#" data-del="p'+p.id+'">delete</a> <a href="#" data-rep="p'+p.id+'">report</a>':'')+'</div><div class="body">'+lnk(p.body)+'</div>'+(r.images||[]).map(function(i){return '<img class="pimg" src="'+B+'/img/'+i+'" alt="" loading="lazy">'}).join("")+'</div>'+
 (ME?'<div class="card"><textarea id="cb" placeholder="Write a comment"></textarea><button class="go" id="cs">Comment</button> <span class="err" id="ce"></span></div>':'<div class="card meta"><a data-l href="/login">Log in</a> to comment.</div>')+tree(r.comments,r.mine,null,p.id);
 if(ME)$("#cs").onclick=async function(){try{await api("/api/comment",{post_id:p.id,body:$("#cb").value});post(id)}catch(e){$("#ce").textContent=e.message}};
 $("#ffmain").onclick=async function(e){var t=e.target;
  if(t.dataset.d){var v=t.closest(".vote");if(!ME)return go("/login");var cur=t.classList.contains("on");try{await api("/api/vote",{kind:v.dataset.k,id:+v.dataset.i,dir:cur?0:+t.dataset.d});post(id)}catch(x){alert(x.message)}}
  if(t.dataset.reply){e.preventDefault();$("#r"+t.dataset.reply).innerHTML='<textarea id="rb"></textarea><button class="go" id="rs">Reply</button>';$("#rs").onclick=async function(){try{await api("/api/comment",{post_id:p.id,parent_id:+t.dataset.reply,body:$("#rb").value});post(id)}catch(x){alert(x.message)}}}
  if(t.dataset.del){e.preventDefault();if(confirm("Delete this?")){await api("/api/delete",{kind:t.dataset.del[0],id:+t.dataset.del.slice(1)});t.dataset.del[0]==="p"?go("/"):post(id)}}
  if(t.dataset.rep){e.preventDefault();var why=prompt("Why report this?");if(why){await api("/api/report",{kind:t.dataset.rep[0],id:+t.dataset.rep.slice(1),reason:why});alert("Thank you. It was reported.")}}}}
function form(kind){var login=kind==="login";$("#ffmain").innerHTML='<div class="card"><h3>'+(login?"Log in":"Sign up")+'</h3><input id="u" placeholder="Username" autocomplete="username" maxlength="20"><input id="pw" type="password" placeholder="Password" autocomplete="'+(login?"current-password":"new-password")+'" maxlength="200">'+(login?"":'<p class="meta">3 to 20 letters, digits or underscores. The password has at least 8 characters. No email is needed, so a lost password cannot be recovered.</p>')+'<button class="go" id="go">'+(login?"Log in":"Create account")+'</button> <span class="err" id="e"></span></div>';
 $("#go").onclick=async function(){try{await api(login?"/api/login":"/api/signup",{username:$("#u").value,password:$("#pw").value});ME=(await api("/api/me")).user;nav();go("/")}catch(e){$("#e").textContent=e.message}}}
function newPost(){if(!ME)return go("/login");var pre=new URLSearchParams(location.search).get("c")||"";$("#ffmain").innerHTML='<div class="card"><h3>New post</h3><select id="c">'+COMMS.map(function(c){return '<option value="'+esc(c.name)+'"'+(c.name===pre?" selected":"")+'>c/'+esc(c.name)+'</option>'}).join("")+'</select><input id="t" placeholder="Title" maxlength="300"><textarea id="b" placeholder="Text (optional)"></textarea><input id="f" type="file" accept="image/*" multiple><p class="meta">Up to 4 pictures. They are made smaller and turned into JPEG XL in your browser before they are sent (Firefox and Safari show JPEG XL).</p><button class="go" id="s">Post</button> <span class="err" id="e"></span></div>';
 $("#s").onclick=async function(){var btn=$("#s");btn.disabled=true;try{var ids=[];var fs=[].slice.call($("#f").files).slice(0,4);for(var i=0;i<fs.length;i++){$("#e").textContent="Converting picture "+(i+1)+" of "+fs.length+" …";var blob=await jxl(fs[i]);var r=await fetch(B+"/api/image",{method:"POST",headers:{"x-ff":"1","content-type":"image/jxl"},body:blob});var j=await r.json();if(!r.ok)throw new Error(j.error||"upload failed");ids.push(j.id)}
  $("#e").textContent="";var r2=await api("/api/post",{community:$("#c").value,title:$("#t").value,body:$("#b").value,images:ids});go("/p/"+r2.id)}catch(e){$("#e").textContent=e.message;btn.disabled=false}}}
var ENC=null;
async function jxl(file){var bmp=await createImageBitmap(file);var k=Math.min(1,1600/Math.max(bmp.width,bmp.height));var w=Math.max(1,Math.round(bmp.width*k)),h=Math.max(1,Math.round(bmp.height*k));
 var cv=document.createElement("canvas");cv.width=w;cv.height=h;var cx=cv.getContext("2d");cx.drawImage(bmp,0,0,w,h);var d=cx.getImageData(0,0,w,h);
 if(!ENC){var m=await import(B+"/jsquash/jxl_enc.js");ENC=await m.default({noInitialRun:true})}
 var out=ENC.encode(d.data,w,h,{effort:5,quality:80,progressive:false,epf:-1,lossyPalette:false,decodingSpeedTier:0,photonNoiseIso:0,lossyModular:false,lossless:false});
 if(!out)throw new Error("The picture could not be converted.");return new Blob([out.slice().buffer],{type:"image/jxl"})}
function newCommunity(){if(!ME)return go("/login");$("#ffmain").innerHTML='<div class="card"><h3>New community</h3><input id="n" placeholder="name (letters, digits, underscores)" maxlength="24"><input id="t" placeholder="Title" maxlength="60"><textarea id="d" placeholder="What is it about?" maxlength="300"></textarea><button class="go" id="s">Create</button> <span class="err" id="e"></span></div>';
 $("#s").onclick=async function(){try{var r=await api("/api/community",{name:$("#n").value,title:$("#t").value,descr:$("#d").value});COMMS=(await api("/api/communities")).communities;side();go("/c/"+r.name)}catch(e){$("#e").textContent=e.message}}}
async function route(){var p=location.pathname.replace(/^\/forum/,"")||"/",q=new URLSearchParams(location.search);try{
 if(p==="/newc")return newCommunity();
 if(p==="/login")return form("login");if(p==="/signup")return form("signup");if(p==="/new")return newPost();
 var m;if((m=p.match(/^\/p\/(\d+)$/)))return await post(m[1]);
 if((m=p.match(/^\/c\/([A-Za-z0-9_]+)$/)))return await feed(m[1],q.get("sort")||"hot",+q.get("page")||0);
 await feed("",q.get("sort")||"hot",+q.get("page")||0)}catch(e){$("#ffmain").innerHTML='<div class="card">'+esc(e.message)+'</div>'}}
(async function(){try{ME=(await api("/api/me")).user;COMMS=(await api("/api/communities")).communities}catch(e){}nav();side();route()})();
})();</script>`
