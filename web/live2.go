package main

// /live, the new design (replaces livePage). One page, no tabs: everything Flowsearch knows about itself.
//   * the numbers come over the WebSocket /ws/stats, plus /api/stats (characters, segments), /api/crawlrun (the GitHub crawl) and /api/youtube
//   * the page moves ONLY when a batch of 10,000 new pages has been added; every batch is written into the batch list and the batch charts
//   * every website in a list keeps its favicon: /flowcdn/fav/<host>.jxl on top of a coloured initial

import (
	"fmt"
	"net/http"
	"strings"
)

const live2CSS = `<style>
.wrap:has(.lx){max-width:1380px}
body:has(.lx)::before{content:"";position:fixed;inset:0;z-index:-1;pointer-events:none;background:
 radial-gradient(900px 500px at 8% -8%,color-mix(in srgb,var(--aero1) 42%,transparent),transparent 70%),
 radial-gradient(800px 520px at 96% 6%,color-mix(in srgb,var(--acc) 22%,transparent),transparent 70%),
 radial-gradient(700px 600px at 50% 110%,color-mix(in srgb,#7c5cff 20%,transparent),transparent 70%);animation:lxaur 22s ease-in-out infinite alternate}
@keyframes lxaur{from{transform:translate3d(0,0,0) scale(1)}to{transform:translate3d(-2%,2%,0) scale(1.06)}}
body:has(.lx)::after{content:"";position:fixed;inset:0;z-index:-1;pointer-events:none;opacity:.35;background-image:linear-gradient(rgba(255,255,255,.04) 1px,transparent 1px),linear-gradient(90deg,rgba(255,255,255,.04) 1px,transparent 1px);background-size:44px 44px;mask-image:radial-gradient(ellipse at 50% 0,#000 0,transparent 70%)}
.lx{display:grid;gap:18px}
.lx-head{display:flex;align-items:flex-end;justify-content:space-between;gap:14px;flex-wrap:wrap;padding-top:6px}
.lx-head h1{margin:0;font-size:46px;line-height:1;letter-spacing:-.04em;background:linear-gradient(100deg,var(--ink),color-mix(in srgb,var(--acc) 80%,var(--ink)) 60%,var(--link));-webkit-background-clip:text;background-clip:text;color:transparent}
.lx-head p{margin:6px 0 0;color:var(--dim);font-size:15px}
.lx-pill{display:inline-flex;align-items:center;gap:9px;border-radius:99px;padding:7px 16px;font-size:14px;border:1px solid rgba(255,255,255,.22);background:color-mix(in srgb,var(--card) 55%,transparent);backdrop-filter:blur(14px) saturate(1.6);box-shadow:0 8px 24px -14px rgba(0,0,0,.7)}
.lx-pill i{width:9px;height:9px;border-radius:50%;background:#3ecf8e;animation:lxp 1.6s infinite}
.lx-pill[data-s=reconnecting] i,.lx-pill[data-s=connecting] i{background:var(--acc);animation:none}
.lx-pill[data-s=paused] i{background:var(--dim);animation:none}
@keyframes lxp{0%{box-shadow:0 0 0 0 rgba(62,207,142,.6)}70%{box-shadow:0 0 0 10px rgba(62,207,142,0)}100%{box-shadow:0 0 0 0 rgba(62,207,142,0)}}
.lx-card{position:relative;border-radius:28px;border:1px solid rgba(255,255,255,.17);background:linear-gradient(180deg,rgba(255,255,255,.07),rgba(255,255,255,.02)),color-mix(in srgb,var(--card) 62%,transparent);backdrop-filter:blur(18px) saturate(1.6);-webkit-backdrop-filter:blur(18px) saturate(1.6);box-shadow:0 24px 54px -34px rgba(0,0,0,.85),0 1px 0 rgba(255,255,255,.14) inset;padding:22px 24px;min-width:0;transition:transform .25s ease,border-color .25s ease}
.lx-card:hover{transform:translateY(-2px);border-color:rgba(255,255,255,.3)}
.lx-card h3{margin:0 0 16px;font-size:15px;letter-spacing:.02em;display:flex;align-items:center;gap:9px;flex-wrap:wrap}.lx-card h3 small{color:var(--dim);font-weight:400}
.lx-ico{width:26px;height:26px;border-radius:9px;display:inline-flex;align-items:center;justify-content:center;font-size:14px;background:color-mix(in srgb,var(--acc) 22%,transparent)}
.lx-hero{display:grid;grid-template-columns:minmax(0,1.45fr) minmax(0,1fr);gap:18px}
.lx-big{overflow:hidden;background:linear-gradient(135deg,color-mix(in srgb,var(--aero1) 40%,transparent),color-mix(in srgb,var(--acc) 16%,transparent)),var(--card)}
.lx-big::after{content:"";position:absolute;right:-60px;top:-60px;width:260px;height:260px;border-radius:50%;background:radial-gradient(circle,color-mix(in srgb,var(--acc) 38%,transparent),transparent 68%);filter:blur(8px);opacity:.7;pointer-events:none}
.lx-big small{color:var(--dim);letter-spacing:.14em;text-transform:uppercase;font-size:12px}
.lx-num{font-size:clamp(48px,9vw,110px);line-height:1;font-weight:800;letter-spacing:-.05em;font-variant-numeric:tabular-nums;margin:10px 0 8px;background:linear-gradient(180deg,#ffd28a,var(--acc));-webkit-background-clip:text;background-clip:text;color:transparent;filter:drop-shadow(0 6px 22px color-mix(in srgb,var(--acc) 38%,transparent))}
.lx-sub{color:var(--dim);font-size:16px}.lx-sub b{color:var(--ink);font-variant-numeric:tabular-nums}
.lx-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(176px,1fr));gap:12px}
.lx-k{position:relative;border-radius:20px;border:1px solid rgba(255,255,255,.14);background:linear-gradient(180deg,rgba(255,255,255,.06),rgba(255,255,255,.015)),color-mix(in srgb,var(--card) 52%,transparent);padding:15px 17px;min-width:0;overflow:hidden}
.lx-k::before{content:"";position:absolute;left:0;top:14px;bottom:14px;width:3px;border-radius:0 3px 3px 0;background:var(--acc);opacity:.85}
.lx-k small{display:block;color:var(--dim);font-size:11.5px;letter-spacing:.08em;text-transform:uppercase}
.lx-k b{display:block;font-size:27px;font-variant-numeric:tabular-nums;letter-spacing:-.025em;margin-top:4px;overflow:hidden;text-overflow:ellipsis}
.lx-k em{display:block;font-style:normal;color:var(--dim);font-size:12.5px;margin-top:2px}
.lx-two{display:grid;grid-template-columns:repeat(auto-fit,minmax(400px,1fr));gap:18px}
.lx-three{display:grid;grid-template-columns:repeat(auto-fit,minmax(310px,1fr));gap:18px}
.lx-bars{display:flex;align-items:flex-end;gap:7px;height:160px}
.lx-bar{flex:1;display:flex;flex-direction:column;justify-content:flex-end;align-items:center;height:100%;min-width:0}
.lx-bar i{display:block;width:100%;border-radius:9px 9px 3px 3px;min-height:3px;background:linear-gradient(180deg,var(--acc),color-mix(in srgb,var(--acc) 42%,transparent));transition:height .5s cubic-bezier(.2,.8,.2,1);box-shadow:0 0 18px -6px var(--acc)}
.lx-bar.now i{opacity:.65;background-image:repeating-linear-gradient(135deg,rgba(255,255,255,.28) 0 6px,transparent 6px 12px),linear-gradient(180deg,var(--acc),var(--acc))}
.lx-bar span{font-size:10.5px;color:var(--dim);margin-top:6px;white-space:nowrap}.lx-bar b{font-size:10.5px;color:var(--dim);font-weight:400;margin-bottom:4px;white-space:nowrap;font-variant-numeric:tabular-nums}
.lx-bars.cool .lx-bar i{background:linear-gradient(180deg,var(--link),color-mix(in srgb,var(--aero1) 55%,transparent));box-shadow:0 0 18px -6px var(--link)}
ul.lx-l{list-style:none;margin:0;padding:0;counter-reset:r}
.lx-l li{position:relative;display:flex;align-items:center;gap:11px;padding:9px 12px;margin:5px 0;border-radius:15px;background:color-mix(in srgb,var(--line) 36%,transparent);overflow:hidden;min-width:0;transition:background .2s}
.lx-l li:hover{background:color-mix(in srgb,var(--line) 62%,transparent)}
.lx-l li.none{color:var(--dim);justify-content:center}
.lx-l .fill{position:absolute;left:0;top:0;bottom:0;background:linear-gradient(90deg,color-mix(in srgb,var(--acc) 26%,transparent),color-mix(in srgb,var(--acc) 6%,transparent));border-right:2px solid var(--acc);transition:width .5s ease}
.lx-l .l,.lx-l .r{position:relative}.lx-l .l{flex:1;min-width:0;display:flex;align-items:center;gap:10px;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}.lx-l .r{flex:none;color:var(--dim);font-variant-numeric:tabular-nums}
.lx-rank{position:relative;flex:none;width:22px;text-align:center;color:var(--dim);font-size:12px;font-variant-numeric:tabular-nums}
.lx-feed li{background:none;border-radius:0;border-bottom:1px solid color-mix(in srgb,var(--line) 70%,transparent);margin:0;padding:10px 4px}
.lx-feed li:hover{background:color-mix(in srgb,var(--line) 30%,transparent)}
.lx-feed li.new{animation:lxin .55s ease both}
.pl{display:inline-block;border-radius:99px;padding:1px 9px;font-size:11.5px;font-weight:700;color:#fff;letter-spacing:.02em}.pl-lemmy{background:#00a86b}.pl-discourse{background:#e0a100}.pl-flowforum{background:#7b5cff}
.lx-feed .pl{flex:none;margin-right:8px}
@keyframes lxin{from{opacity:0;transform:translateY(-10px);background:color-mix(in srgb,var(--acc) 24%,transparent)}to{opacity:1;transform:none}}
.lx-feed a{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;text-decoration:none;color:var(--link);font-weight:500}.lx-feed a:hover{text-decoration:underline}
.lx-feed .h{flex:none;color:var(--dim);font-size:12.5px;max-width:38%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.lx-av{position:relative;flex:none;width:26px;height:26px;border-radius:8px;display:inline-flex;align-items:center;justify-content:center;font-size:13px;font-weight:700;color:#fff;overflow:hidden;box-shadow:0 4px 10px -5px rgba(0,0,0,.6)}
.lx-av img{position:absolute;inset:0;width:100%;height:100%;object-fit:contain;background:#fff;border-radius:8px}
.lx-tag{display:inline-block;border-radius:99px;padding:3px 11px;font-size:12px;border:1px solid var(--line);position:relative}
.lx-tag.ok{border-color:#3ecf8e;color:#3ecf8e;background:rgba(62,207,142,.1)}.lx-tag.bad{border-color:#ff6b6b;color:#ff6b6b;background:rgba(255,107,107,.1)}.lx-tag.run{border-color:var(--acc);color:var(--acc);background:color-mix(in srgb,var(--acc) 12%,transparent)}
.lx-feed{max-height:600px;overflow:hidden}
.lx-card.shim .lx-num,.lx-card.shim .lx-k b{animation:lxsh 1.6s ease-in-out infinite}
@keyframes lxsh{50%{opacity:.55}}
.lx-tabs{display:flex;flex-wrap:wrap;gap:6px;padding:6px;border-radius:99px;border:1px solid rgba(255,255,255,.2);background:color-mix(in srgb,var(--card) 52%,transparent);backdrop-filter:blur(16px) saturate(1.6);width:fit-content;max-width:100%;box-shadow:0 12px 30px -18px rgba(0,0,0,.7)}
.lx-tabs button{border:0;background:transparent;color:var(--dim);font:inherit;font-size:15px;padding:9px 18px;border-radius:99px;cursor:pointer;transition:background .2s,color .2s,transform .15s}
.lx-tabs button:hover{color:var(--ink);transform:translateY(-1px)}
.lx-tabs button.on{background:var(--acc);color:var(--acc-ink);font-weight:700;box-shadow:0 8px 20px -10px rgba(0,0,0,.7)}
.lx-pbar{height:9px;border-radius:99px;background:rgba(128,128,128,.25);margin-top:10px;overflow:hidden}.lx-pbar i{display:block;height:100%;width:0;background:linear-gradient(90deg,var(--acc),var(--link));transition:width .5s ease}
[hidden]{display:none!important}
.qu-now{--q:var(--acc);display:grid;grid-template-columns:auto minmax(0,1fr) auto;gap:24px;align-items:center;background:radial-gradient(600px 240px at 0 0,color-mix(in srgb,var(--q) 24%,transparent),transparent 70%),color-mix(in srgb,var(--card) 70%,transparent)}
.qu-ico{width:92px;height:92px;border-radius:50%;display:grid;place-items:center;font-size:42px;background:color-mix(in srgb,var(--q) 22%,transparent);border:3px solid var(--q)}
.qu-now.on .qu-ico{animation:qupulse 2s infinite}@keyframes qupulse{0%{box-shadow:0 0 0 0 color-mix(in srgb,var(--q) 60%,transparent)}100%{box-shadow:0 0 0 18px transparent}}
.qu-mid small{color:var(--q);font-weight:700;text-transform:uppercase;letter-spacing:.1em;font-size:12px}.qu-mid h2{margin:4px 0 2px;font-size:clamp(26px,4vw,40px);letter-spacing:-.03em}.qu-mid p{margin:0 0 14px;color:var(--dim)}
.qu-bar{height:12px;border-radius:99px;background:rgba(128,128,128,.22);overflow:hidden}.qu-bar i{display:block;height:100%;width:0;border-radius:99px;background:repeating-linear-gradient(115deg,var(--q) 0 14px,color-mix(in srgb,var(--q) 65%,#fff) 14px 24px);transition:width 1s linear}
.qu-now.on .qu-bar i{animation:qumove 1s linear infinite;background-size:200% 100%}@keyframes qumove{to{background-position:48px 0}}
.qu-times{display:flex;justify-content:space-between;gap:10px;margin-top:8px;font-size:13px;color:var(--dim);font-variant-numeric:tabular-nums}
.qu-nums{display:grid;gap:12px;text-align:right}.qu-nums b{display:block;font-size:34px;line-height:1.05;letter-spacing:-.03em;font-variant-numeric:tabular-nums}.qu-nums span{color:var(--dim);font-size:12px;text-transform:uppercase;letter-spacing:.08em}
@media(max-width:700px){.qu-now{grid-template-columns:1fr}.qu-ico{width:64px;height:64px;font-size:30px}.qu-nums{grid-auto-flow:column;text-align:left}}
.qu-line{list-style:none;margin:0;padding:0}.qu-line li{position:relative;display:flex;gap:14px;align-items:center;padding:12px 0}
.qu-line li::before{content:"";position:absolute;left:20px;top:0;bottom:0;width:2px;background:var(--line)}.qu-line li:first-child::before{top:50%}.qu-line li:last-child::before{bottom:50%}
.qu-line i{position:relative;flex:none;width:42px;height:42px;border-radius:50%;display:grid;place-items:center;font-style:normal;font-size:19px;background:var(--card);border:2px solid var(--q)}
.qu-line div{flex:1;min-width:0}.qu-line b{display:block}.qu-line span{display:block;color:var(--dim);font-size:13.5px}.qu-line em{font-style:normal;font-size:11.5px;color:var(--q)}.qu-line time{flex:none;font-size:13px;color:var(--dim);font-variant-numeric:tabular-nums}
.qu-time{position:relative;height:56px;border-radius:12px;background:rgba(128,128,128,.14);overflow:hidden}
.qu-time button{position:absolute;top:6px;bottom:6px;min-width:5px;padding:0;border:0;border-right:2px solid var(--card);border-radius:7px;cursor:pointer}.qu-time button:hover,.qu-time button:focus-visible{filter:brightness(1.2);top:2px;bottom:2px}.qu-time button.live{animation:qublink 1.4s ease-in-out infinite}@keyframes qublink{50%{opacity:.55}}
.qu-axis{display:flex;justify-content:space-between;margin-top:6px;font-size:12px;color:var(--dim);font-variant-numeric:tabular-nums}.qu-tip{margin:10px 0 0;font-size:13.5px;color:var(--dim)}
.qu-cols{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:24px;margin-top:14px}@media(max-width:700px){.qu-cols{grid-template-columns:1fr}}.qu-cols h4{margin:0 0 6px;font-size:12px;text-transform:uppercase;letter-spacing:.08em;color:var(--dim)}
.qu-feed{list-style:none;margin:0;padding:0}.qu-feed li{display:flex;align-items:center;gap:10px;padding:7px 8px;border-radius:10px}.qu-feed li.bar{background:linear-gradient(90deg,rgba(224,161,0,.22) var(--share),transparent var(--share))}
.qu-feed i{flex:none;width:28px;height:28px;border-radius:8px;display:grid;place-items:center;font-style:normal;font-weight:700;font-size:13px;color:#fff}.qu-feed a{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:inherit;text-decoration:none}.qu-feed a:hover{text-decoration:underline}.qu-feed span{flex:none;font-size:12.5px;color:var(--dim);font-variant-numeric:tabular-nums}
.qu-gal{position:relative;height:clamp(380px,68vh,640px);margin-bottom:16px;border-radius:22px;overflow:hidden;background:#04050d;box-shadow:0 20px 60px rgba(20,30,90,.35)}.qu-gal canvas{display:block;width:100%;height:100%;touch-action:pan-y}.qu-gal:fullscreen{height:100vh;border-radius:0}
.qu-gal button{position:absolute;right:14px;top:14px;border:1px solid rgba(255,255,255,.28);background:rgba(10,14,36,.65);color:#fff;border-radius:99px;padding:7px 14px;font:600 12.5px system-ui,sans-serif;cursor:pointer}.qu-gal button:hover{background:rgba(60,100,220,.7)}
.qu-top{position:sticky;top:8px;z-index:5;display:flex;gap:8px;align-items:center;flex-wrap:wrap;padding:8px 10px;margin-bottom:16px;border-radius:99px;background:var(--card);border:1px solid var(--line);box-shadow:0 10px 30px -18px rgba(0,0,0,.6)}
.qu-top button{border:0;border-radius:99px;padding:7px 13px;background:rgba(128,128,128,.16);color:inherit;font:600 12.5px system-ui,sans-serif;cursor:pointer}.qu-top button:hover{background:var(--acc);color:var(--acc-ink)}
.qu-fresh{display:flex;align-items:center;gap:8px;margin-right:auto;padding-left:6px;font-size:12.5px;color:var(--dim);font-variant-numeric:tabular-nums}.qu-fresh i{width:9px;height:9px;border-radius:50%;background:#3ecf8e}.qu-fresh.bad i{background:#ff6b6b}
@media(max-width:700px){.qu-top{border-radius:16px;flex-wrap:nowrap;overflow-x:auto}.qu-top button,.qu-fresh{flex:none}}
#quGal,#quForum,#quNextBox,#quTimeBox,#quArt{scroll-margin-top:70px}
.qu-site{display:flex;align-items:center;gap:14px}.qu-site>i{flex:none;width:46px;height:46px;border-radius:12px;display:grid;place-items:center;font-style:normal;font-weight:800;font-size:20px;color:#fff}
.qu-site div{flex:1;min-width:0}.qu-site small{display:block;color:var(--dim);font-size:12px;text-transform:uppercase;letter-spacing:.08em}.qu-site a{display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:inherit;text-decoration:none;font-weight:800;font-size:clamp(18px,3vw,26px)}.qu-site a:hover{text-decoration:underline}
.qu-site p{flex:none;margin:0;text-align:right}.qu-site p b{display:block;font-size:15px}.qu-site p span{color:var(--dim);font-size:12.5px;font-variant-numeric:tabular-nums}
.qu-h{margin:18px 0 8px;font-size:12px;text-transform:uppercase;letter-spacing:.08em;color:var(--dim)}.qu-h span{text-transform:none;letter-spacing:0;font-weight:400}
.qu-wall{display:grid;grid-template-columns:repeat(auto-fill,minmax(13px,1fr));gap:3px}.qu-wall i{aspect-ratio:1;border-radius:3px;background:rgba(128,128,128,.18);cursor:pointer}.qu-wall i:hover{outline:2px solid currentColor;outline-offset:1px}
.qu-wall i.t1,.qu-scale span:nth-child(2)::before{background:rgba(224,161,0,.28)}.qu-wall i.t2{background:rgba(224,161,0,.6)}.qu-wall i.t3{background:#e0a100}.qu-wall i.t4{background:#ff6b35;box-shadow:0 0 8px rgba(255,107,53,.8)}
.qu-wall i.new{animation:qupop .5s backwards}@keyframes qupop{0%{transform:scale(0);opacity:0}70%{transform:scale(1.35)}}.qu-wall i.now{background:#fff;box-shadow:0 0 0 2px #e0a100;animation:qublink .8s ease-in-out infinite}
.qu-scale{display:flex;flex-wrap:wrap;gap:14px;margin-top:8px;font-size:12px;color:var(--dim)}.qu-scale span::before{content:"";display:inline-block;width:11px;height:11px;border-radius:3px;margin-right:6px;vertical-align:-1px;background:var(--c)}
@media(prefers-reduced-motion:reduce){.qu-wall i,.qu-ico,.qu-bar i,.qu-time button{animation:none!important}}
.qu-key{display:flex;flex-wrap:wrap;gap:8px;margin-top:10px}.qu-key span{font-size:12.5px;padding:4px 11px;border-radius:99px;border:1px solid var(--q);background:color-mix(in srgb,var(--q) 16%,transparent)}
.lx-foot{text-align:center;color:var(--dim);font-size:13px;padding:8px 0 4px}
@media(max-width:900px){.lx-hero{grid-template-columns:1fr}.lx-two{grid-template-columns:1fr}.lx-head h1{font-size:36px}}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}}
</style>`

const live2Body = `<div class=lx>
<div class=lx-head><div><h1>Live</h1><p>Everything Flowsearch knows. The page moves each time a new batch of pages has been stored.</p></div><span id=lxstate class=lx-pill data-s=connecting><i></i><span>Connecting…</span></span></div>

<nav class=lx-tabs aria-label="What to watch">
<button id=lxt-all class=on>🌐 Overview</button><button id=lxt-fo>💬 Forums</button><button id=lxt-yt>▶ YouTube</button><button id=lxt-de>🇩🇪 Deutsch</button><button id=lxt-am>🛒 Amazon</button><button id=lxt-rb>🎮 Games</button><button id=lxt-pk>📦 Packages</button><button id=lxt-qu>⏳ Queue</button>
</nav>

<div id=lxall class=lx>
<section class=lx-hero>
<div class="lx-card lx-big shim" id=lxbig>
<small>Pages Flowsearch knows</small>
<div class=lx-num id=lxpages>0</div>
<div class=lx-sub><b id=lxsites>0</b> websites · <b id=lxterms>0</b> different words</div>
</div>
<div class=lx-card>
<h3><span class=lx-ico>📦</span>Batches <small id=lxrunnote></small></h3>
<div class=lx-grid>
<div class=lx-k><small>Batches seen</small><b id=lxnb2>0</b><em>since this page was opened</em></div>
<div class=lx-k><small>Last batch</small><b id=lxlbp>–</b><em id=lxlbs>pages</em></div>
<div class=lx-k><small>Stored in</small><b id=lxlbw>–</b><em>for the last batch</em></div>
<div class=lx-k><small id=lxrunn>This run</small><b id=lxrun>0</b><em>pages added by the crawl</em></div>
</div>
</div>
</section>

<section class=lx-grid>
<div class=lx-k><small>Text read</small><b id=lxchars>0</b><em>characters in the index</em></div>
<div class=lx-k><small>Index files</small><b id=lxseg>0</b><em>segments on disk</em></div>
<div class=lx-k><small>Pages per site</small><b id=lxavg>0</b><em>on average</em></div>
<div class=lx-k><small>Words per page</small><b id=lxwpp>0</b><em>different words, on average</em></div>
<div class=lx-k><small>Deutsche Seiten</small><b id=lxde>0</b><em id=lxdesub></em></div>
<div class=lx-k><small>YouTube videos</small><b id=lxyt>0</b><em>Flowsearch knows about</em></div>
</section>

<section class=lx-three>
<div class=lx-card><h3><span class=lx-ico>📊</span>Pages per batch <small>every batch seen on this page</small></h3><div class=lx-bars id=lxbh></div></div>
<div class=lx-card><h3><span class=lx-ico>⏱</span>Minutes between batches <small>how fast they come</small></h3><div class="lx-bars cool" id=lxbt></div></div>
<div class=lx-card><h3><span class=lx-ico>📅</span>Pages per day <small>last 8 days</small></h3><div class=lx-bars id=lxh3></div></div>
</section>

<section class=lx-two>
<div class=lx-card><h3><span class=lx-ico>🆕</span>Newest pages <small>from the latest batch</small></h3><ul class="lx-l lx-feed" id=lxrecent></ul></div>
<div style="display:grid;gap:18px;align-content:start">
<div class=lx-card><h3><span class=lx-ico>📥</span>Batches that arrived <small><span id=lxnb>0</span> in all · the page moves when a new one is stored</small></h3><ul class="lx-l lx-feed" id=lxbatches><li class=none>Waiting for the next 10,000 pages…</li></ul></div>
<div class=lx-card><h3><span class=lx-ico>🏆</span>Biggest websites</h3><ul class=lx-l id=lxtop></ul></div>
<div class=lx-card><h3><span class=lx-ico>🔁</span>Collection rounds</h3><ul class=lx-l id=lxruns></ul></div>
</div>
</section>

<section class=lx-two>
<div class=lx-card>
<h3><span class=lx-ico>🕷</span>The forum crawl <small>Discourse forums, read from Scrapy Cloud, 1,000 posts per request</small></h3>
<div class=lx-grid style="margin-bottom:12px">
<div class=lx-k><small>State</small><b id=lxcrstate>…</b><em id=lxcrsub></em></div>
<div class=lx-k><small>Posts sent</small><b id=lxcrposts>0</b><em>by the newest job</em></div>
<div class=lx-k><small>Forums done</small><b id=lxcrdone>0</b><em>by the newest job</em></div>
<div class=lx-k><small>Forum list</small><b id=lxcrlist>0</b><em>Discourse forums</em></div>
</div>
<ul class=lx-l id=lxcrruns></ul>
</div>
<div class=lx-card>
<h3><span class=lx-ico>🇩🇪</span>German pages <small>.de .at .ch .li</small></h3>
<div class=lx-grid style="margin-bottom:12px">
<div class=lx-k><small>Pages</small><b id=lxdp>0</b></div>
<div class=lx-k><small>Websites</small><b id=lxds>0</b></div>
</div>
<ul class=lx-l id=lxdtop></ul>
</div>
</section>
</div>

<div id=lxfo class=lx hidden>
<!--FORUMTAB-->
</div>

<div id=lxytv hidden class=lx>
<section class=lx-grid>
<div class=lx-k><small>YouTube videos</small><b id=lxyttot>0</b><em>Flowsearch knows about</em></div>
<div class=lx-k><small>Random video</small><b style="font-size:1rem"><a class=lx-tag href="/surprise?site=youtube.com&kind=video">Surprise me</a></b></div>
</section>
<div class=lx-card><h3><span class=lx-ico>▶</span>12 random videos <small>reload for new ones</small></h3><ul class="lx-l lx-feed" id=lxytlist></ul></div>
</div>

<div id=lxdev hidden class=lx>
<section class=lx-grid>
<div class=lx-k><small>Deutsche Seiten</small><b id=lxdepages>0</b><em>.de .at .ch .li</em></div>
<div class=lx-k><small>Websites</small><b id=lxdesites>0</b></div>
</section>
<section class=lx-two>
<div class=lx-card><h3><span class=lx-ico>🏆</span>Größte Websites</h3><ul class=lx-l id=lxdetop></ul></div>
<div class=lx-card><h3><span class=lx-ico>🆕</span>Neueste Seiten <small>aus dem letzten Batch</small></h3><ul class="lx-l lx-feed" id=lxderecent></ul></div>
</section>
</div>

<div id=lxam hidden class=lx>
<section class=lx-grid>
<div class=lx-k><small>Products</small><b id=lxamtot>0</b><em>Amazon pages in the index</em></div>
<div class=lx-k><small>amazon.com</small><b id=lxamcom>0</b></div>
<div class=lx-k><small>amazon.de</small><b id=lxamde>0</b></div>
<div class=lx-k><small>With a price</small><b id=lxampriced>0</b></div>
</section>
<div class=lx-card><h3><span class=lx-ico>🛒</span>Newest products</h3><ul class="lx-l lx-feed" id=lxamlist></ul></div>
</div>

<div id=lxrb hidden class=lx>
<section class=lx-grid>
<div class=lx-k><small>Roblox games read</small><b id=lxrbgames>0</b><em>with creator, genre, players and visits</em></div>
<div class=lx-k><small>Players right now</small><b id=lxrbplayers>0</b><em>in these games</em></div>
</section>
<section class=lx-two>
<div class=lx-card><h3><span class=lx-ico>🔥</span>Most players right now</h3><ul class="lx-l lx-feed" id=lxrbtop></ul></div>
<div class=lx-card><h3><span class=lx-ico>🆕</span>Newest games</h3><ul class="lx-l lx-feed" id=lxrbrecent></ul></div>
</section>
</div>

<div id=lxqu hidden class=lx>
<nav class=qu-top><span class=qu-fresh id=quFresh><i></i><span id=quAge>connecting…</span></span>
<button type=button data-go=quGal>🌌 Galaxy</button><button type=button data-go=quForum>💬 Forums</button><button type=button data-go=quNextBox>🧭 Queue</button><button type=button data-go=quTimeBox>📊 Timeline</button><button type=button data-go=quArt>🎨 Art</button></nav>
<section class="lx-card qu-now" id=quNow>
<div class=qu-ico id=quIco>⏳</div>
<div class=qu-mid>
<small id=quState>Asking the crawl machine…</small>
<h2 id=quWhat>…</h2>
<p id=quDetail></p>
<div class=qu-bar><i id=quBar></i></div>
<div class=qu-times><span id=quPast></span><span id=quLeft></span></div>
</div>
<div class=qu-nums id=quNums></div>
</section>
<section class="lx-card qu-site" id=quSite hidden><i id=quSiteIco></i><div><small>Last site crawled</small><a id=quSiteName target=_blank rel="noopener nofollow"></a></div><p><b id=quSiteNew></b><span id=quSiteAgo></span></p></section>
<section class=qu-gal id=quGal hidden><canvas id=quGalCv aria-label="Animation of the forum crawl: every forum is a star, new topics fly into the middle"></canvas><button type=button id=quGalFull>⛶ Full screen</button></section>
<script src="/queue-galaxy.js?v=7" defer></script>
<section class=lx-grid>
<div class=lx-k><small>Waiting</small><b id=lxqun>0</b><em>jobs in the queue · done in <span id=quAll>–</span></em></div>
<div class=lx-k><small>Posts, last 24 h</small><b id=quPosts>–</b><em>collected from forums</em></div>
<div class=lx-k><small>Machine busy</small><b id=quBusy>–</b><em>of the shown time</em></div>
<div class=lx-k><small>Success</small><b id=quOk>–</b><em>of the jobs ran to the end</em></div>
</section>
<section class=lx-card id=quForum hidden><h3><span class=lx-ico>💬</span>Inside the forum job <small id=quForumWhen></small></h3>
<div class=qu-bar style="--q:#e0a100"><i id=quForumBar></i></div><div class=qu-times><span id=quForumDone></span><span id=quForumPosts></span></div>
<h4 class=qu-h>Forum wall <span>one square for each forum</span></h4>
<div class=qu-wall id=quWall></div><p class=qu-tip id=quWallTip>Point at a square, or tap it.</p>
<div class=qu-scale><span style="--c:rgba(128,128,128,.18)">waiting</span><span style="--c:rgba(224,161,0,.28)">nothing new</span><span style="--c:rgba(224,161,0,.6)">1–4 topics</span><span style="--c:#e0a100">5–19</span><span style="--c:#ff6b35">20 or more</span></div>
<div class=qu-cols><div><h4 id=quLatestHead>Just read</h4><ul class=qu-feed id=quLatest></ul></div><div><h4>Busiest forums</h4><ul class=qu-feed id=quMost></ul></div></div>
</section>
<section class=lx-two id=quNextBox>
<div class=lx-card><h3><span class=lx-ico>🧭</span>Up next <small>one job runs at a time</small></h3><ol class=qu-line id=lxqulist></ol></div>
<div class=lx-card><h3><span class=lx-ico>✅</span>Finished <small>newest first</small></h3><ul class=lx-l id=lxqudone></ul></div>
</section>
<section class=lx-card id=quTimeBox><h3><span class=lx-ico>📊</span>Timeline <small id=quSpanText></small></h3>
<div class=qu-time id=quTime></div><div class=qu-axis id=quAxis></div>
<p class=qu-tip id=quTip>Tap a block to see the job.</p>
<div class=qu-key id=quKey></div>
<p class=qu-tip><span id=lxqugr>0</span> websites are being gathered for the next privacy grade job.</p>
</section>
</div>

<div id=lxpk hidden class=lx>
<section class=lx-grid>
<div class=lx-k><small>Packages</small><b id=lxpktot>0</b><em>in the Packages tab</em></div>
<div class=lx-k><small>npm</small><b id=lxpknpm>0</b></div>
<div class=lx-k><small>Rust (crates.io)</small><b id=lxpkcr>0</b></div>
<div class=lx-k><small>Python (PyPI)</small><b id=lxpkpy>0</b></div>
</section>
<section class=lx-two>
<div class=lx-card><h3><span class=lx-ico>🔥</span>Most downloaded</h3><ul class="lx-l lx-feed" id=lxpktop></ul></div>
<div class=lx-card><h3><span class=lx-ico>🆕</span>Newest added</h3><ul class="lx-l lx-feed" id=lxpkrecent></ul></div>
</section>
</div>
</div>`

const live2JS = `<script>
(function(){
const $=id=>document.getElementById(id);
const fmt=x=>Math.round(x).toLocaleString('en-US');
const big=n=>n>=1e12?(n/1e12).toFixed(2)+' T':n>=1e9?(n/1e9).toFixed(2)+' G':n>=1e6?(n/1e6).toFixed(1)+' M':n>=1e3?(n/1e3).toFixed(1)+' k':String(n);
const set=(id,v)=>{const e=$(id);if(e&&e.textContent!==v)e.textContent=v};
const hm=t=>new Date(t).toLocaleTimeString('en-GB',{hour:'2-digit',minute:'2-digit'});
const hue=h=>{let x=0;for(const c of h)x=(x*31+c.charCodeAt(0))>>>0;return x%360};
// a website's icon: its own favicon from our server on top of a coloured initial (the initial shows if the icon cannot load)
function av(host){
  host=(host||'').replace(/^www\./,'');
  const s=document.createElement('span');s.className='lx-av';s.style.background='linear-gradient(135deg,hsl('+hue(host)+' 60% 50%),hsl('+((hue(host)+40)%360)+' 55% 38%))';s.textContent=(host[0]||'?').toUpperCase();
  const i=document.createElement('img');i.src='/flowcdn/fav/'+encodeURIComponent(host)+'.jxl';i.alt='';i.loading='lazy';i.referrerPolicy='no-referrer';i.onerror=()=>i.remove();
  s.append(i);return s;
}
// a number that glides to its new value
const shown={};
function glide(id,to){
  const e=$(id);if(!e)return;const from=shown[id]===undefined?to:shown[id];shown[id]=to;
  if(from===to||Math.abs(to-from)>1e8){e.textContent=fmt(to);return}
  const t0=performance.now(),d=900;
  (function step(t){const k=Math.min(1,(t-t0)/d),ease=1-Math.pow(1-k,3);e.textContent=fmt(from+(to-from)*ease);if(k<1&&shown[id]===to)requestAnimationFrame(step)})(t0);
}
function bars(el,vals,labels){
  if(!el)return;
  if(el.children.length!==vals.length){el.textContent='';vals.forEach(()=>{const c=document.createElement('div');c.className='lx-bar';const b=document.createElement('b'),i=document.createElement('i'),s=document.createElement('span');c.append(b,i,s);el.append(c)})}
  const mx=Math.max(1,...vals);
  vals.forEach((n,k)=>{const c=el.children[k];c.classList.toggle('now',k===vals.length-1);c.children[0].textContent=fmt(n);c.children[1].style.height=Math.max(2,Math.round(100*n/mx))+'%';c.children[2].textContent=labels[k]});
}
function list(ul,rows,mk){ul.textContent='';if(!rows.length){const li=document.createElement('li');li.className='none';li.textContent='Nothing yet';ul.append(li);return}for(const r of rows)ul.append(mk(r))}
function toplist(ul,tops){
  const mx=tops.length?Math.max(1,tops[0].pages):1;let n=0;
  list(ul,tops,s=>{const li=document.createElement('li'),f=document.createElement('i');f.className='fill';f.style.width=(100*s.pages/mx)+'%';
    const k=document.createElement('span');k.className='lx-rank';k.textContent=++n;
    const l=document.createElement('span');l.className='l';l.append(av(s.host),document.createTextNode(s.host.replace(/^www\./,'')));
    const r=document.createElement('span');r.className='r';r.textContent=fmt(s.pages);li.append(f,k,l,r);return li});
}
const seen=new Set();
let S={},pend=null,ws=null;
function status(s){const el=$('lxstate');el.dataset.s=s;el.lastChild.textContent=s==='live'?'Live':s==='paused'?'Paused while the tab is hidden':s==='connecting'?'Connecting…':'Reconnecting…'}
function connect(){
  if(document.hidden)return;
  ws=new WebSocket((location.protocol==='https:'?'wss':'ws')+'://'+location.host+'/ws/stats');
  ws.onopen=()=>status('live');
  ws.onclose=()=>{if(!document.hidden){status('reconnecting');setTimeout(connect,1000)}};
  ws.onmessage=e=>{const m=JSON.parse(e.data);pend=Object.assign(pend||{},m)};
}
function draw(d){
  Object.assign(S,d);
  if(d.p!==undefined){
    $('lxbig').classList.remove('shim');
    glide('lxpages',d.p);set('lxsites',fmt(d.s));set('lxterms',fmt(d.w));
    set('lxrun',fmt(d.run));set('lxrunn',d.ra?'This run':'Last run');
    set('lxrunnote',d.ra?'crawler running':'crawler idle');
    set('lxavg',d.s?(d.p/d.s).toFixed(1):'0');set('lxwpp',d.p?Math.round(d.w/d.p*10)/10+'':'0');
  }
  if(d.dhist){const day=864e5,base=Math.floor(d.t/day)*day,n=d.dhist.length;bars($('lxh3'),d.dhist,d.dhist.map((_,i)=>new Date(base-(n-1-i)*day).toLocaleDateString(undefined,{month:'short',day:'numeric'})))}
  if(d.runs){
    const mx=Math.max(1,...d.runs.map(r=>r.n)),day=ms=>new Date(ms).toLocaleDateString('en-GB',{weekday:'short'});
    list($('lxruns'),d.runs.slice().reverse(),r=>{const li=document.createElement('li'),f=document.createElement('i');f.className='fill';f.style.width=(100*r.n/mx)+'%';
      const l=document.createElement('span');l.className='l';l.textContent=day(r.s)+' '+hm(r.s)+' to '+hm(r.e)+(r.a?'  ● running':'');
      const rr=document.createElement('span');rr.className='r';rr.textContent=fmt(r.n);li.append(f,l,rr);return li});
  }
  if(d.top)toplist($('lxtop'),d.top);
  if(d.recent){
    const ul=$('lxrecent');ul.textContent='';
    for(const p of d.recent.slice().reverse()){
      const li=document.createElement('li');if(!seen.has(p.url)){li.className='new';seen.add(p.url)}
      const a=document.createElement('a');a.href=p.url;a.target='_blank';a.rel='noopener noreferrer';a.textContent=p.title||p.url;
      const h=document.createElement('span');h.className='h';h.textContent=p.host.replace(/^www\./,'');
      li.append(av(p.host),a,h);ul.append(li);
    }
    if(seen.size>500)seen.clear();
  }
  if(d.fo&&d.fo.languages!==undefined)set('fbProg',fmt(d.fo.languages));
  if(d.de){
    glide('lxdp',d.de.p);set('lxds',fmt(d.de.s));
    set('lxde',fmt(d.de.p));set('lxdesub',fmt(d.de.s)+' Websites');
    set('lxdepages',fmt(d.de.p));set('lxdesites',fmt(d.de.s));
    if(d.de.top){toplist($('lxdtop'),d.de.top);toplist($('lxdetop'),d.de.top)}
    if(d.de.recent){const ul=$('lxderecent');ul.textContent='';for(const p of d.de.recent.slice().reverse()){const li=document.createElement('li'),a=document.createElement('a');a.href=p.url;a.target='_blank';a.rel='noopener noreferrer';a.textContent=p.title||p.url;const h=document.createElement('span');h.className='h';h.textContent=p.host.replace(/^www\./,'');li.append(av(p.host),a,h);ul.append(li)}
      if(!d.de.recent.length){const li=document.createElement('li');li.className='none';li.textContent='Noch keine deutschen Seiten';ul.append(li)}}
  }
}
// the batches come from the file batches.json (written by the ingest after every stored batch; /api/batches). The page moves ONLY when that
// file shows a new batch: then everything is drawn at once (counters, charts, lists). The WebSocket only keeps the latest numbers ready.
let acc={},firstDrawn=false,knownCount=null;
function gate(m){
  Object.assign(acc,m);
  if(!firstDrawn&&acc.p!==undefined){draw(acc);firstDrawn=true}
}
function renderBatches(d){
  const bs=d.batches||[],n=bs.length;
  set('lxnb',fmt(d.count||0));set('lxnb2',fmt(d.count||0));
  if(n){const last=bs[n-1];set('lxlbp',fmt(last.pages));set('lxlbs','pages · '+fmt(last.added)+' new, '+fmt(last.duplicates)+' already known');set('lxlbw',(last.ms/1000).toFixed(0)+' s')}
  const chart=bs.slice(-16),lab=chart.map(b=>'#'+b.seq);
  bars($('lxbh'),chart.map(b=>b.pages),lab);
  bars($('lxbt'),chart.map((b,i)=>i?Math.round((b.at-chart[i-1].at)/600)/100:0),lab);
  const ul=$('lxbatches');
  list(ul,bs.slice(-12).reverse(),b=>{const li=document.createElement('li'),l=document.createElement('span'),r=document.createElement('span');
    l.className='l';l.textContent='#'+b.seq+'  +'+fmt(b.added)+' new pages'+(b.duplicates?' · '+fmt(b.duplicates)+' already known':'')+' · stored in '+Math.round(b.ms/1000)+' s';
    r.className='r';r.textContent=new Date(b.at).toLocaleString('en-GB',{day:'2-digit',month:'short',hour:'2-digit',minute:'2-digit'});li.append(l,r);return li});
  if(!n){ul.textContent='';const li=document.createElement('li');li.className='none';li.textContent='No batch stored yet';ul.append(li)}
}
function pollBatches(){
  fetch('/api/batches?last=60').then(r=>r.json()).then(d=>{
    renderBatches(d);
    if(knownCount!==null&&d.count>knownCount&&acc.p!==undefined)draw(acc); // a new batch was stored: the page moves
    knownCount=d.count;
  }).catch(()=>{});
}
function loop(){if(pend){const m=pend;pend=null;gate(m)}requestAnimationFrame(loop)}
document.addEventListener('visibilitychange',()=>{if(document.hidden){if(ws){ws.onclose=null;ws.close()}status('paused')}else{status('connecting');connect()}});

// slower numbers (every 20 seconds): the size of the index, the crawl, YouTube
function slow(){
  fetch('/api/stats').then(r=>r.json()).then(d=>{set('lxchars',big(d.characters||0));set('lxseg',fmt(d.segments||0))}).catch(()=>{});
  fetch('/api/youtube').then(r=>r.json()).then(d=>set('lxyt',fmt(d.count||0))).catch(()=>{});
  fetch('/api/crawlrun').then(r=>r.json()).then(d=>{
    const runs=d.runs||[],cur=runs[0],ago=t=>{if(!t)return '';const s=Math.max(0,(Date.now()-new Date(t))/1000);return s<90?Math.round(s)+' s ago':s<5400?Math.round(s/60)+' min ago':s<172800?Math.round(s/3600)+' h ago':Math.round(s/86400)+' days ago'};
    const word=r=>r.state==='finished'?(/^(finished|closespider_timeout)$/.test(r.reason)?'finished':/^(cancelled|shutdown)$/.test(r.reason)?'cancelled':'failed'):r.state==='running'?'running':'waiting';
    const done=cur&&cur.state==='finished';
    set('lxcrstate',cur?word(cur):'no job yet');
    set('lxcrsub',cur&&(done?cur.updated:cur.started)?(done?'ended ':'started ')+ago(done?cur.updated:cur.started):'');
    set('lxcrposts',fmt(cur?cur.posts:0));set('lxcrdone',fmt(cur?cur.forums:0));set('lxcrlist',fmt(d.forums||0));
    list($('lxcrruns'),runs,r=>{const li=document.createElement('li'),l=document.createElement('span'),rr=document.createElement('span'),t=document.createElement('span');
      l.className='l';l.textContent='job '+r.id.split('/').pop()+' · '+fmt(r.posts)+' posts from '+fmt(r.forums)+' forums';
      const w=word(r);t.className='lx-tag '+(w==='finished'?'ok':w==='failed'?'bad':w==='running'?'run':'');t.textContent=w;rr.className='r';rr.textContent=ago(r.started);li.append(l,t,rr);return li});
  }).catch(()=>{});
}
slow();setInterval(slow,20000);
pollBatches();setInterval(pollBatches,4000);

// ---- the tabs: Forums, YouTube, Deutsch, Amazon, Games. Each one loads its own data only while it is open ----
const TABS=[['lxt-all','lxall'],['lxt-fo','lxfo'],['lxt-yt','lxytv'],['lxt-de','lxdev'],['lxt-am','lxam'],['lxt-rb','lxrb'],['lxt-pk','lxpk'],['lxt-qu','lxqu']];
let fws=null,amT=null,rbT=null,pkT=null,quT=null,fPrev=null,fSeen=null;
const QU={forum:['💬','#e0a100'],flow:['🕷','#2d7ff9'],grade:['🔒','#3ecf8e'],scan:['🗺','#7b5cff']};
let quData=null,quTick=null;
const quEl=(tag,cls,text)=>{const e=document.createElement(tag);if(cls)e.className=cls;if(text!==undefined)e.textContent=text;return e};
const quAgo=t=>{if(!t)return '';const s=Math.max(0,(Date.now()-new Date(t))/1000);return s<90?Math.round(s)+' s ago':s<5400?Math.round(s/60)+' min ago':Math.round(s/3600)+' h ago'};
const quSpan=s=>{s=Math.max(0,Math.round(s));return s>=3600?Math.floor(s/3600)+' h '+Math.floor(s%3600/60)+' min':s>=60?Math.floor(s/60)+' min '+String(s%60).padStart(2,'0')+' s':s+' s'};
const quResult=j=>/^(finished|closespider_timeout)$/.test(j.reason)?['finished','ok']:/^(cancelled|shutdown)$/.test(j.reason)?['cancelled','']:['failed','bad'];
const quAmount=j=>j.kind==='forum'?fmt(j.posts)+' posts':fmt(j.read)+' pages read';
// the forum wall: squares fill up in the order the forums are done; those new since the last look light up one after another
let quWallJob='',quWallSeen=0;
function quWallDraw(f){
  const w=$('quWall'),done=f.wall||[],all=Math.max(f.all||0,done.length);
  if(f.id!==quWallJob||w.children.length!==all){w.textContent='';for(let i=0;i<all;i++)w.append(quEl('i'));quWallJob=f.id;quWallSeen=0}
  let fresh=0;
  for(let i=0;i<all;i++){const s=w.children[i],x=done[i];
    const cls=x?'t'+(x[1]>=20?4:x[1]>=5?3:x[1]>=1?2:1):'';
    const next=f.running&&i===done.length?' now':'';
    const lit=x&&i>=quWallSeen;if(lit)s.style.animationDelay=Math.min(1500,fresh++*12)+'ms';
    s.className=cls+next+(lit?' new':'');
    const text=x?x[0]+': '+(x[1]?x[1]+(x[1]===1?' new topic':' new topics'):'nothing new'):'not read yet';
    s.title=text;s.onclick=s.onmouseenter=()=>set('quWallTip',text)}
  quWallSeen=done.length;
}
// numbers run up to their new value
function quCount(id,to,tail){const e=$(id),from=+(e.dataset.v||0),start=performance.now();e.dataset.v=to;
  const step=t=>{const k=Math.min(1,(t-start)/700);e.textContent=fmt(Math.round(from+(to-from)*(1-Math.pow(1-k,3))))+(tail||'');if(k<1&&+e.dataset.v===to)requestAnimationFrame(step)};requestAnimationFrame(step)}
// the big card moves every second: how long the job has run, and how long it may still take
// the forum the crawler read last (website crawls stay unnamed: they can be somebody's submission)
function quLastSite(d){
  const x=d.forum&&(d.forum.latest||[])[0];$('quSite').hidden=!x;if(!x)return;
  const a=$('quSiteName');a.textContent=x.forum;a.href='https://'+x.forum;
  const ico=$('quSiteIco');ico.textContent=x.forum.replace(/^(forum|forums|community|discuss|discourse)\./,'').charAt(0).toUpperCase();
  ico.style.background='hsl('+[...x.forum].reduce((h,c)=>(h*31+c.charCodeAt(0))%360,7)+' 55% 45%)';
  set('quSiteNew',x.topics?fmt(x.topics)+(x.topics===1?' new topic':' new topics'):'nothing new');
  set('quSiteAgo',x.at?quAgo(x.at):'');
}
function quClock(){
  const d=quData;if(!d||$('lxqu').hidden)return;
  quLastSite(d);
  const j=(d.running||[])[0];
  if(!j||!j.started){ // idle: count down to the timer's next look (every ten minutes after the last job)
    const last=(d.done||[])[0];$('quBar').style.width='0';
    set('quPast',last?'last job: '+last.what+', '+quAgo(last.updated):'');set('quLeft','');return}
  const past=(Date.now()-new Date(j.started))/1000,all=j.minutes*60;
  $('quBar').style.width=Math.max(2,Math.min(100,100*past/all))+'%';
  set('quPast','running for '+quSpan(past));
  set('quLeft',past<all?'at most '+quSpan(all-past)+' left':'finishing');
  // a forum job says how far it is, which gives a better guess than its time limit
  const f=d.forum;
  if(f&&f.running&&f.id===j.id&&f.forums>20&&f.all){
    const left=Math.max(0,Math.min(all-past,past*(f.all-f.forums)/f.forums));
    $('quBar').style.width=Math.max(2,Math.min(100,100*f.forums/f.all))+'%';
    set('quLeft',left>5?'about '+quSpan(left)+' left':'finishing')}
}
// how old the shown numbers are
let quGot=0,quFailed=false;
function quFresh(){const s=Math.round((Date.now()-quGot)/1000);
  $('quFresh').classList.toggle('bad',quFailed||!quGot||s>45);
  set('quAge',quFailed?'no answer, trying again':!quGot?'connecting…':s<2?'live · just updated':'live · updated '+s+' s ago')}
for(const b of document.querySelectorAll('.qu-top button'))b.onclick=()=>{const t=$(b.dataset.go);if(t&&!t.hidden)t.scrollIntoView({behavior:'smooth',block:'start'})};
document.addEventListener('visibilitychange',()=>{if(!document.hidden&&!$('lxqu').hidden)quLoad()});
const quTitle=document.title;
function quLoad(){fetch('/api/queue').then(r=>r.json()).then(d=>{
  quData=d;window.quLast=d;if(window.quGalaxy)window.quGalaxy(d);
  quGot=Date.now();quFailed=!d.ok;quFresh();
  const f0=d.forum,r0=(d.running||[])[0];
  if(!$('lxqu').hidden)document.title=r0?(f0&&f0.running&&f0.all?Math.round(100*f0.forums/f0.all)+'% · ':'▶ ')+r0.what+' · Queue':quTitle;
  const run=d.running||[],next=d.next||[],done=d.done||[],j=run[0];
  const look=QU[j?j.kind:'forum']||['⏳','#888'];
  $('quNow').style.setProperty('--q',j?look[1]:'var(--dim)');$('quNow').classList.toggle('on',!!j);
  $('quIco').textContent=j?look[0]:'💤';
  set('quState',!d.ok?'The crawl machine did not answer':j?'Running now':'Idle');
  set('quWhat',j?j.what:next.length?'Starting soon':'Nothing is running');
  set('quDetail',j?j.detail:next.length?'The first job in the queue is about to begin.':'A forum job starts within ten minutes.');
  const nums=$('quNums');nums.textContent='';
  if(j){const add=(v,t)=>{const b=quEl('div');b.append(quEl('b',null,fmt(v)),quEl('span',null,t));nums.append(b)};
    if(j.kind==='forum'){
      // the posts go out in one piece when the crawl ends: until then, show how many are collected
      const f=d.forum,got=f&&f.id===j.id?(f.wall||[]).reduce((a,x)=>a+x[1],0):0;
      if(j.posts)add(j.posts,'posts sent');else add(got,'posts collected, sent at the end');add(j.forums,'forums done')}else{add(j.read,'pages read');const past=(Date.now()-new Date(j.started))/60000;add(past>0.3?j.read/past:0,'a minute')}}
  // when each waiting job should begin: after what runs now and everything before it (upper limits)
  let wait=j?Math.max(0,j.minutes*60-(Date.now()-new Date(j.started))/1000):0;
  const line=$('lxqulist');line.textContent='';
  next.forEach((n,i)=>{const li=quEl('li'),look=QU[n.kind]||['⏳','#888'],mid=quEl('div');li.style.setProperty('--q',look[1]);
    mid.append(quEl('b',null,n.what),quEl('span',null,n.detail),quEl('em',null,n.why));
    li.append(quEl('i',null,look[0]),mid,quEl('time',null,wait<60?'next':'in up to '+Math.ceil(wait/60)+' min'));line.append(li);wait+=n.minutes*60});
  if(!next.length){const li=quEl('li'),mid=quEl('div');li.style.setProperty('--q','#e0a100');mid.append(quEl('b',null,'Forums'),quEl('span',null,'Discourse forums, newest topics'),quEl('em',null,'started by the timer when nothing else waits'));
    li.append(quEl('i',null,'💬'),mid,quEl('time',null,j?'after this one':'within 10 min'));line.append(li)}
  set('lxqun',fmt(next.length));set('lxqugr',fmt(d.grades_gathering||0));
  set('quAll',wait>0?Math.ceil(wait/60)+' min':'0 min');
  const lasted=x=>x.started&&x.updated?Math.max(0,(new Date(x.updated)-new Date(x.started))/1000):0;
  // the last 24 hours, or less if the jobs known do not reach back that far
  const now=Date.now(),day=now-864e5,recent=done.filter(x=>x.started&&new Date(x.updated)>day);
  const from=Math.max(day,Math.min(now-36e5,...recent.concat(run).filter(x=>x.started).map(x=>+new Date(x.started)))),width=now-from;
  const counted=recent.concat(run);
  quCount('quPosts',counted.reduce((a,x)=>a+(x.posts||0),0));
  let busy=0;counted.forEach(x=>{if(!x.started)return;const a=Math.max(from,+new Date(x.started)),b=x.state==='running'?now:+new Date(x.updated);busy+=Math.max(0,b-a)});
  quCount('quBusy',Math.min(100,Math.round(100*busy/width)),'%');
  set('quOk',recent.length?Math.round(100*recent.filter(x=>quResult(x)[1]!=='bad').length/recent.length)+'%':'–');
  set('quSpanText','the last '+quSpan(width/1000).replace(/ \d+ s$/,''));
  const tl=$('quTime');tl.textContent='';
  counted.forEach(x=>{if(!x.started)return;const live=x.state==='running',a=Math.max(from,+new Date(x.started)),b=live?now:+new Date(x.updated),look=QU[x.kind]||['','#888'];if(b<=from)return;
    const c=quEl('button',live?'live':'');c.type='button';c.style.left=100*(a-from)/width+'%';c.style.width=100*(b-a)/width+'%';c.style.background=!live&&quResult(x)[1]==='bad'?'#ff6b6b':look[1];
    const text=(look[0]||'')+' '+x.what+' · '+new Date(x.started).toLocaleTimeString([],{hour:'2-digit',minute:'2-digit'})+' · '+quSpan((b-new Date(x.started))/1000)+' · '+quAmount(x)+' · '+(live?'running':quResult(x)[0]);
    c.title=text;c.setAttribute('aria-label',text);c.onclick=c.onmouseenter=()=>set('quTip',text);tl.append(c)});
  const axis=$('quAxis');axis.textContent='';for(let i=0;i<=4;i++)axis.append(quEl('span',null,i===4?'now':new Date(from+width*i/4).toLocaleTimeString([],{hour:'2-digit',minute:'2-digit'})));
  const key=$('quKey');key.textContent='';[['forum','Forums'],['flow','Web crawls'],['grade','Privacy grades'],['scan','Sitemap checks']].forEach(k=>{const s=quEl('span',null,QU[k[0]][0]+' '+k[1]);s.style.setProperty('--q',QU[k[0]][1]);key.append(s)});
  $('lxt-qu').textContent=j?'⏳ Queue · '+(next.length+1):'⏳ Queue';
  const f=d.forum;$('quForum').hidden=!f;
  if(f){
    set('quForumWhen',f.running?'live':'the last one');set('quLatestHead',f.running?'Just read':'Read last');
    $('quForumBar').style.width=Math.min(100,100*f.forums/(f.all||1))+'%';
    set('quForumDone',fmt(f.forums)+' of '+fmt(f.all)+' forums');set('quForumPosts',f.running&&!f.posts?fmt((f.latest||[]).length?(f.most||[]).reduce((a,x)=>a+x.topics,0):0)+' new topics in the busiest · posts are sent at the end':fmt(f.posts)+' posts sent');
    quWallDraw(f);
    const top=Math.max(1,...(f.most||[]).map(x=>x.topics));
    const forumRow=(x,right,share)=>{const li=quEl('li'),img=quEl('i',null,x.forum.replace(/^(forum|forums|community|discuss|discourse)\./,'').charAt(0).toUpperCase()),a=quEl('a',null,x.forum),r=quEl('span',null,right);
      a.href='https://'+x.forum;a.target='_blank';a.rel='noopener nofollow';img.style.background='hsl('+[...x.forum].reduce((h,c)=>(h*31+c.charCodeAt(0))%360,7)+' 55% 45%)';
      if(share){li.style.setProperty('--share',Math.round(100*share)+'%');li.className='bar'}li.append(img,a,r);return li};
    fill($('quLatest'),f.latest||[],x=>forumRow(x,x.topics?x.topics+(x.topics===1?' topic':' topics'):'nothing new'),'Starting');
    fill($('quMost'),f.most||[],x=>forumRow(x,fmt(x.topics),x.topics/top),'No new topics yet');
  }
  fill($('lxqudone'),done.slice(0,8),x=>{const li=quEl('li'),l=quEl('span','l'),r=quEl('span','r',quAgo(x.updated)),tag=quEl('span','lx-tag '+quResult(x)[1],quResult(x)[0]);
    l.textContent=(QU[x.kind]||[''])[0]+'  '+x.what+' · '+quAmount(x)+' · '+quSpan(lasted(x));li.append(l,tag,r);return li},'Nothing finished yet');
  quClock();
}).catch(()=>{quFailed=true;quFresh()})}
const nf=x=>(x||0).toLocaleString('en-GB');
function linkRow(a,small){const li=document.createElement('li'),k=document.createElement('a');k.href=a.u;k.target='_blank';k.rel='noopener noreferrer';k.textContent=a.t;if(small){const s=document.createElement('span');s.className='h';s.textContent=small;li.append(k,s)}else li.append(k);return li}
function fill(ul,rows,mk,none){ul.textContent='';if(!rows.length){const li=document.createElement('li');li.className='none';li.textContent=none;ul.append(li);return}for(const r of rows)ul.append(mk(r))}
// the Forums tab is in forumtab.go: its script gives the page window.FZ
function foOpen(){if(window.FZ)window.FZ.open()}
function foClose(){if(window.FZ)window.FZ.close()}
function ytLoad(){fetch('/api/youtube').then(r=>r.json()).then(d=>{set('lxyttot',nf(d.count));fill($('lxytlist'),d.sample||[],v=>linkRow(v),'No videos yet')}).catch(()=>{})}
function amLoad(){fetch('/api/amazon').then(r=>r.json()).then(d=>{set('lxamtot',nf(d.total));set('lxamcom',nf(d.com));set('lxamde',nf(d.de));set('lxampriced',nf(d.priced));
  fill($('lxamlist'),d.recent||[],v=>linkRow({u:v.u,t:(v.price?v.price+'  ':'')+v.t},v.site),'No products yet')}).catch(()=>{})}
function rbLoad(){fetch('/api/roblox').then(r=>r.json()).then(d=>{set('lxrbgames',nf(d.games));set('lxrbplayers',nf(d.players));
  const row=v=>linkRow(v,(v.creator?'by '+v.creator+' · ':'')+(v.active?v.active+' playing':'')+(v.visits?' · '+v.visits+' visits':''));
  fill($('lxrbtop'),d.top||[],row,'No games yet');fill($('lxrbrecent'),d.recent||[],row,'No games yet')}).catch(()=>{})}
function pkLoad(){fetch('/api/packages').then(r=>r.json()).then(d=>{set('lxpktot',nf(d.total));set('lxpknpm',nf(d.npm));set('lxpkcr',nf(d.crates));set('lxpkpy',nf(d.pypi));
  const row=v=>linkRow(v,v.reg+(v.v?' · '+v.v:'')+(v.dl?' · '+nf(v.dl)+' downloads':''));
  fill($('lxpktop'),d.top||[],row,'No packages yet');fill($('lxpkrecent'),d.recent||[],row,'No packages yet')}).catch(()=>{})}
function openTab(id){
  for(const [b,v] of TABS){$(b).classList.toggle('on',b===id);$(v).hidden=TABS.find(t=>t[0]===id)[1]!==v}
  if(id==='lxt-fo')foOpen();else foClose();
  clearInterval(amT);clearInterval(rbT);clearInterval(pkT);clearInterval(quT);clearInterval(quTick);
  if(id!=='lxt-qu')document.title=quTitle;
  if(id==='lxt-qu'){quLoad();quT=setInterval(()=>{if(!document.hidden)quLoad()},10000);quTick=setInterval(()=>{quClock();quFresh()},1000);history.replaceState(null,'','#queue')}
  else if(location.hash==='#queue')history.replaceState(null,'',location.pathname)
  if(id==='lxt-yt')ytLoad();
  if(id==='lxt-am'){amLoad();amT=setInterval(amLoad,10000)}
  if(id==='lxt-rb'){rbLoad();rbT=setInterval(rbLoad,10000)}
  if(id==='lxt-pk'){pkLoad();pkT=setInterval(pkLoad,10000)}
  try{localStorage.setItem('lxtab',id)}catch(e){}
}
for(const [b] of TABS)$(b).onclick=()=>openTab(b);
try{const t=location.hash==='#queue'?'lxt-qu':localStorage.getItem('lxtab');if(t&&TABS.some(x=>x[0]===t)&&t!=='lxt-all')openTab(t)}catch(e){}
loop();connect();
})();
</script>`

func livePage2(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	// the Forums tab has its own file (forumtab.go): its markup goes where <!--FORUMTAB--> is, its script comes before the page script
	body := strings.Replace(live2Body, "<!--FORUMTAB-->", forumTabBody, 1)
	// whether the forum map can show Esri's pictures (through /api/maptile; the key itself never goes into the page)
	esri := ""
	if mapKey() != "" {
		esri = "1"
	}
	body = strings.Replace(body, "<!--ESRIKEY-->", esri, 1)
	fmt.Fprint(w, page("Live - Flowsearch", "", live2CSS+forumTabCSS+body+forumTabJS+live2JS))
}
