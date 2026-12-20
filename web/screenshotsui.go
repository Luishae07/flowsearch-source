package main

// /screenshots, the "Wall": a dark, edge to edge mosaic of website pictures.
//   * a floating glass bar on top: title, big search, count, and menus for what is shown (library, time, order, colour, size)
//   * the pictures sit tight together; the name and the age slide up over a picture when the pointer is on it
//   * a picture opens in a viewer: its own blurred picture fills the background, a dock below has the actions, a strip shows the neighbours
//   * endless scrolling, day headings, favourites in this browser, slideshow, new screenshot, copy link, keys

import (
	"fmt"
	"html"
	"net/url"
	"strings"
	"time"
)

const shotUICSS = `<style>
.wrap:has(.wl){max-width:none;padding-left:0;padding-right:0}
.wl{--min:300px;--g:5px;position:relative;padding:0 0 60px}
.wl-bar{position:sticky;top:10px;z-index:30;margin:0 clamp(8px,2vw,28px) 16px;border-radius:22px;border:1px solid var(--line);background:color-mix(in srgb,var(--bg) 70%,transparent);backdrop-filter:blur(18px) saturate(1.4);-webkit-backdrop-filter:blur(18px) saturate(1.4);box-shadow:0 18px 50px -24px #000}
.wl-top{display:flex;align-items:center;gap:14px;padding:12px 16px;flex-wrap:wrap}
.wl-top h1{margin:0;font-size:22px;letter-spacing:-.03em;white-space:nowrap}
.wl-top h1 b{color:var(--acc)}
.wl-n{color:var(--dim);font-size:13.5px;white-space:nowrap;font-variant-numeric:tabular-nums}
.wl-find{flex:1;min-width:200px;position:relative}
.wl-find input{width:100%;box-sizing:border-box;height:42px;border-radius:99px;border:1px solid var(--line);background:color-mix(in srgb,var(--card) 70%,transparent);color:var(--ink);font:inherit;font-size:15.5px;padding:0 18px 0 44px;transition:border-color .2s,box-shadow .2s}
.wl-find input:focus{outline:none;border-color:var(--acc);box-shadow:0 0 0 4px var(--glow)}
.wl-find::before{content:"⌕";position:absolute;left:17px;top:50%;transform:translateY(-55%);font-size:21px;color:var(--dim)}
.wl-btns{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.wl-b{border:1px solid var(--line);background:color-mix(in srgb,var(--card) 70%,transparent);color:var(--ink);font:inherit;font-size:14px;height:42px;padding:0 15px;border-radius:99px;cursor:pointer;display:inline-flex;align-items:center;gap:7px;text-decoration:none;white-space:nowrap}
.wl-b:hover,.wl-b.on{border-color:var(--acc)}
.wl-b.on{background:var(--acc);color:var(--acc-ink);font-weight:700}
.wl-b small{opacity:.7;font-size:12px}
.wl-row{display:flex;gap:6px;align-items:center;overflow-x:auto;padding:2px 16px 12px;scrollbar-width:none}.wl-row::-webkit-scrollbar{display:none}
.wl-row .lab{color:var(--dim);font-size:12px;text-transform:uppercase;letter-spacing:.08em;margin:0 4px 0 8px;flex:none}.wl-row .lab:first-child{margin-left:0}
.wl-p{flex:none;border:1px solid transparent;color:var(--dim);background:none;font:inherit;font-size:13.5px;padding:5px 12px;border-radius:99px;cursor:pointer;text-decoration:none;white-space:nowrap}
.wl-p:hover{color:var(--ink);background:color-mix(in srgb,var(--line) 50%,transparent)}
.wl-p.on{color:var(--ink);border-color:var(--acc);background:color-mix(in srgb,var(--acc) 18%,transparent)}
.wl-p small{opacity:.65;margin-left:3px}
.wl-sw{flex:none;width:20px;height:20px;border-radius:50%;border:2px solid transparent;background:var(--sw);padding:0;cursor:pointer;box-shadow:0 0 0 1px var(--line)}
.wl-sw.on{border-color:var(--ink);transform:scale(1.2)}
.wl-size{flex:none;width:110px;accent-color:var(--acc)}
.wl-new{display:none;margin:0 clamp(8px,2vw,28px) 12px;padding:10px 16px;border-radius:14px;border:1px solid var(--acc);background:color-mix(in srgb,var(--acc) 16%,var(--card));align-items:center;justify-content:center;gap:14px}
.wl-new.on{display:flex}.wl-new a{background:var(--acc);color:var(--acc-ink);border-radius:99px;padding:4px 15px;text-decoration:none;font-weight:700}
.wl-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(var(--min),1fr));grid-auto-flow:dense;gap:var(--g);padding:0 var(--g)}
.wl-grid.feat .wl-t:nth-of-type(1){grid-column:span 2;grid-row:span 2}
.wl-day{grid-column:1/-1;display:flex;align-items:baseline;gap:12px;padding:26px clamp(6px,2vw,24px) 8px;font-size:clamp(20px,2.4vw,30px);font-weight:800;letter-spacing:-.03em}
.wl-day span{color:var(--dim);font-size:14px;font-weight:400;letter-spacing:0}
.wl-t{--h:200;position:relative;display:block;aspect-ratio:16/10;overflow:hidden;background:linear-gradient(140deg,hsl(var(--h) 50% 30%),hsl(calc(var(--h) + 60) 55% 14%));color:#fff;text-decoration:none;content-visibility:auto;contain-intrinsic-size:300px 188px;animation:wlin .5s ease backwards;animation-delay:calc(var(--n,0)*22ms)}
@keyframes wlin{from{opacity:0;transform:scale(.96)}}
.wl-grid.feat .wl-t:nth-of-type(1){aspect-ratio:auto}
.wl-t img.pic{position:absolute;inset:0;width:100%;height:100%;object-fit:cover;object-position:top;opacity:0;transition:opacity .5s,transform .7s cubic-bezier(.2,.7,.2,1)}
.wl-t img.pic.ok{opacity:1}
.wl-t:hover img.pic,.wl-t:focus-visible img.pic{transform:scale(1.07)}
.wl-t:focus-visible{outline:3px solid var(--acc);outline-offset:-3px}
.wl-t .in{position:absolute;left:0;right:0;bottom:0;padding:34px 12px 10px;display:flex;align-items:center;gap:8px;background:linear-gradient(0deg,rgba(0,0,0,.82),transparent);transform:translateY(60%);opacity:0;transition:transform .25s,opacity .25s}
.wl-t:hover .in,.wl-t:focus-visible .in,.wl-t:focus-within .in{transform:none;opacity:1}
.wl-t .in b{font-size:14px;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;min-width:0}
.wl-t .in small{margin-left:auto;font-size:12px;opacity:.8;white-space:nowrap}
.wl-fav{position:relative;flex:none;width:20px;height:20px;border-radius:6px;display:inline-flex;align-items:center;justify-content:center;font-size:10px;font-weight:700;color:#fff;overflow:hidden}
.wl-fav img{position:absolute;inset:0;width:100%;height:100%;object-fit:contain;background:#fff}
.wl-t .nw{position:absolute;left:8px;top:8px;background:var(--acc);color:var(--acc-ink);font-size:10.5px;font-weight:800;letter-spacing:.06em;padding:3px 9px;border-radius:99px;text-transform:uppercase}
.wl-pig{position:absolute;left:8px;top:8px;font-size:12px;font-weight:800;padding:3px 9px;border-radius:99px;color:#fff;backdrop-filter:blur(8px);-webkit-backdrop-filter:blur(8px);border:1px solid rgba(255,255,255,.35);box-shadow:inset 0 1px 0 rgba(255,255,255,.35)}
.wl-pig.g{background:rgba(22,140,82,.72)}.wl-pig.m{background:rgba(190,130,0,.75)}.wl-pig.b{background:rgba(200,50,60,.75)}.wl-t .wl-pig~.nw{top:38px}
.wl-h{position:absolute;right:8px;top:8px;width:34px;height:34px;border-radius:50%;border:0;background:rgba(0,0,0,.55);color:#fff;font-size:17px;cursor:pointer;opacity:0;transform:scale(.8);transition:opacity .2s,transform .2s,background .2s;backdrop-filter:blur(6px)}
.wl-t:hover .wl-h,.wl-t:focus-within .wl-h,.wl-h.on{opacity:1;transform:none}.wl-h.on{background:#e5365b}
@media(hover:none){.wl-h{opacity:1;transform:none}.wl-t .in{transform:none;opacity:1}}
.wl-more{display:flex;justify-content:center;margin:30px 0 0}.wl-more[hidden]{display:none}.wl-more button{border:1px solid var(--line);background:var(--card);color:var(--ink);font:inherit;padding:11px 26px;border-radius:99px;cursor:pointer}
.wl-pg{display:flex;gap:12px;align-items:center;justify-content:center;margin:26px 0 0;color:var(--dim)}.wl-js .wl-pg{display:none}
.wl-empty{color:var(--dim);text-align:center;padding:90px 16px;font-size:17px}
.wl-note{color:var(--dim);font-size:13px;text-align:center;margin:34px 16px 0}
.wv{position:fixed;inset:0;z-index:200;display:none;flex-direction:column;background:#06080c;color:#fff}
.wv.on{display:flex}
.wv .bgp{position:absolute;inset:-5%;background-size:cover;background-position:center top;filter:blur(60px) saturate(1.5) brightness(.5);transform:scale(1.1);transition:background-image .4s;z-index:0}
.wv>*:not(.bgp){position:relative;z-index:1}
.wv .tb{display:flex;align-items:center;gap:12px;padding:14px 20px;min-width:0}
.wv .tb .who{display:flex;align-items:center;gap:10px;min-width:0;flex:1}.wv .tb .who b{font-size:18px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.wv .tb .who small{color:rgba(255,255,255,.62);white-space:nowrap}
.wv .tb .k{color:rgba(255,255,255,.6);font-size:13px;font-variant-numeric:tabular-nums}
.wv .rb{width:42px;height:42px;border-radius:50%;border:1px solid rgba(255,255,255,.2);background:rgba(255,255,255,.1);color:#fff;font-size:18px;cursor:pointer;flex:none}
.wv .rb:hover{background:var(--acc);color:var(--acc-ink);border-color:var(--acc)}
.wv .mid{flex:1;min-height:0;display:flex;align-items:center;justify-content:center;gap:12px;padding:0 12px}
.wv .stage{flex:1;min-width:0;height:100%;display:flex;align-items:center;justify-content:center;overflow:auto}
.wv .stage img{display:block;max-width:min(100%,720px);max-height:100%;border-radius:10px;box-shadow:0 30px 90px -20px #000;transition:opacity .25s}
.wv .stage img.sw{opacity:.15}
.wv .dock{display:flex;gap:8px;justify-content:center;flex-wrap:wrap;padding:12px 16px 6px}
.wv .dock a,.wv .dock button{height:40px;padding:0 16px;border-radius:99px;border:1px solid rgba(255,255,255,.2);background:rgba(255,255,255,.1);color:#fff;font:inherit;font-size:14px;cursor:pointer;text-decoration:none;display:inline-flex;align-items:center;gap:7px;backdrop-filter:blur(8px)}
.wv .dock a:hover,.wv .dock button:hover{border-color:var(--acc)}
.wv .dock .go{background:var(--acc);color:var(--acc-ink);border-color:var(--acc);font-weight:700}
.wv .strip{display:flex;gap:6px;justify-content:center;padding:6px 16px 16px;overflow:hidden}
.wv .strip img{height:54px;aspect-ratio:16/10;object-fit:cover;object-position:top;border-radius:6px;opacity:.5;cursor:pointer;border:2px solid transparent;background:#222}
.wv .strip img.cur{opacity:1;border-color:var(--acc)}
.wv .bar{position:absolute;left:0;top:0;height:3px;background:var(--acc);width:0;z-index:5}.wv .bar.go{animation:wlbar 4s linear forwards}@keyframes wlbar{to{width:100%}}
.wvh{position:fixed;inset:0;z-index:300;background:rgba(6,8,12,.8);display:grid;place-items:center}.wvh[hidden]{display:none}
.wvh div{background:var(--card);color:var(--ink);border:1px solid var(--line);border-radius:20px;padding:22px 28px;min-width:280px}
.wvh h3{margin:0 0 10px}.wvh p{margin:7px 0;display:flex;gap:18px;justify-content:space-between}.wvh kbd{border:1px solid var(--line);border-radius:6px;padding:1px 8px;font:inherit;font-size:13px;background:color-mix(in srgb,var(--line) 60%,transparent)}
@media(max-width:700px){.wl-top h1{font-size:18px}.wl-n{display:none}.wl-grid.feat .wl-t:nth-of-type(1){grid-column:auto;grid-row:auto;aspect-ratio:16/10}.wv .strip{display:none}.wv .mid{padding:0 4px}.wv .rb.pv,.wv .rb.nx{position:absolute;bottom:130px}.wv .rb.pv{left:10px}.wv .rb.nx{right:10px}}
.wl{--min:320px;--g:14px}
.wl-hero{position:relative;display:flex;flex-wrap:wrap;align-items:flex-end;justify-content:space-between;gap:20px;padding:30px clamp(14px,2.5vw,36px) 20px}
.wl-hero::before{content:"";position:absolute;inset:-60px 0 0;z-index:-1;background:radial-gradient(420px 220px at 12% 40%,#ffb34740,transparent 70%),radial-gradient(520px 260px at 55% 10%,#6f6bff38,transparent 70%),radial-gradient(420px 240px at 90% 60%,#2fd6c433,transparent 70%);pointer-events:none}
.wl-hero h1{margin:0;font-size:clamp(40px,7vw,84px);line-height:.95;letter-spacing:-.055em;background:linear-gradient(100deg,var(--ink) 30%,var(--acc),#ff7ab6);-webkit-background-clip:text;background-clip:text;color:transparent}
.wl-hero p{margin:10px 0 0;color:var(--dim);font-size:16px}
.wl-stats{display:flex;gap:10px;flex-wrap:wrap;align-items:stretch}
.wl-stat{padding:12px 18px;border-radius:18px;border:1px solid color-mix(in srgb,var(--ink) 14%,transparent);background:color-mix(in srgb,var(--card) 55%,transparent);backdrop-filter:blur(14px);-webkit-backdrop-filter:blur(14px);box-shadow:inset 0 1px 0 color-mix(in srgb,#fff 18%,transparent)}
.wl-stat b{display:block;font-size:26px;letter-spacing:-.03em;font-variant-numeric:tabular-nums}.wl-stat small{color:var(--dim);font-size:12px}
.wl-spark{display:flex;align-items:flex-end;gap:3px;height:32px}.wl-spark i{width:6px;border-radius:3px;background:var(--acc);min-height:3px}
.wl-bar{box-shadow:inset 0 1px 0 color-mix(in srgb,#fff 20%,transparent),0 18px 50px -24px #000;background:color-mix(in srgb,var(--bg) 55%,transparent);backdrop-filter:blur(24px) saturate(1.8);-webkit-backdrop-filter:blur(24px) saturate(1.8)}
.wl-seg{display:flex;gap:2px;padding:4px;border-radius:99px;background:color-mix(in srgb,var(--line) 45%,transparent);overflow-x:auto;max-width:100%;scrollbar-width:none}
.wl-seg .wl-p{padding:7px 14px}.wl-seg .wl-p.on{background:var(--acc);color:var(--acc-ink);font-weight:700}
.wl-panel{display:none;padding:4px 16px 14px;gap:12px 28px;flex-wrap:wrap;border-top:1px solid var(--line)}.wl-panel.on{display:flex}
.wl-grp{display:flex;flex-wrap:wrap;gap:6px;align-items:center;padding-top:10px}.wl-grp .lab{color:var(--dim);font-size:11px;text-transform:uppercase;letter-spacing:.1em;width:100%}
.wl-t{border-radius:16px;box-shadow:0 14px 34px -20px #000;transform:perspective(900px) rotateX(var(--rx,0deg)) rotateY(var(--ry,0deg));transition:transform .18s ease-out,box-shadow .25s;animation-name:wlfade}
@keyframes wlfade{from{opacity:0}}
.wl-t:hover{z-index:2;box-shadow:0 30px 60px -22px #000,0 0 0 2px color-mix(in srgb,var(--acc) 75%,transparent)}
.wl-t::after{content:"";position:absolute;inset:0;pointer-events:none;border-radius:inherit;background:radial-gradient(320px circle at var(--mx,50%) var(--my,50%),#ffffff30,transparent 60%);opacity:0;transition:opacity .25s}
.wl-t:hover::after{opacity:1}
.wl-t .in{left:8px;right:8px;bottom:8px;padding:9px 12px;border-radius:12px;background:rgba(14,16,24,.55);border:1px solid rgba(255,255,255,.18);backdrop-filter:blur(14px) saturate(1.7);-webkit-backdrop-filter:blur(14px) saturate(1.7);transform:translateY(130%)}
@media(hover:none){.wl-t .in{transform:none}}
@media(max-width:700px){.wl{--g:8px}.wl-hero{padding-top:16px}.wl-stat{padding:8px 12px}.wl-stat b{font-size:19px}.wl-spark{display:none}.wl-bar{position:static}}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}.wl-t{transform:none!important}}
/* the calmer wall: one centred column, names always visible, no tilting */
.wl{--min:340px;--g:18px;max-width:1680px;margin:0 auto}
.wl-hero{padding:36px var(--g) 22px;align-items:center}
.wl-hero::before{background:radial-gradient(600px 240px at 20% 30%,color-mix(in srgb,var(--acc) 16%,transparent),transparent 70%)}
.wl-hero h1{font-size:clamp(36px,5vw,60px);background:none;color:var(--ink);letter-spacing:-.045em}
.wl-stats{gap:0;border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden}
.wl-stat{border:0;border-radius:0;background:none;box-shadow:none;backdrop-filter:none;-webkit-backdrop-filter:none;padding:14px 22px}
.wl-stat+.wl-stat{border-left:1px solid var(--line)}
.wl-bar{margin:0 var(--g) 22px;border-radius:18px;top:8px;box-shadow:0 12px 32px -22px #000;background:color-mix(in srgb,var(--bg) 82%,transparent)}
.wl-day{padding:22px 2px 0;font-size:clamp(18px,2vw,23px)}
.wl-day::after{content:"";flex:1;height:1px;background:var(--line);align-self:center}
.wl-t{aspect-ratio:16/11;border-radius:14px;border:1px solid var(--line);box-shadow:0 2px 10px -6px #0006;transform:none;transition:transform .2s,box-shadow .2s,border-color .2s}
.wl-t:hover{transform:translateY(-3px);border-color:var(--acc);box-shadow:0 18px 36px -20px #000}
.wl-t:hover img.pic,.wl-t:focus-visible img.pic{transform:scale(1.025)}
.wl-t::after{display:none}
.wl-t .in{left:0;right:0;bottom:0;transform:none;opacity:1;border:0;border-radius:0;padding:10px 12px;background:var(--card);color:var(--ink);backdrop-filter:none;-webkit-backdrop-filter:none;border-top:1px solid var(--line)}
.wl-t .in small{color:var(--dim);opacity:1}
.wl-t img.pic{height:calc(100% - 41px)}
.wl-grid.feat .wl-t:nth-of-type(1) .in b{font-size:17px}
/* each picture in a Firefox window: tab strip and address bar with Firefox's own colours and icons (MPL 2.0) */
/* Nova's colour values, from Firefox's tokens-shared.css */
.wl{--nova-violet:#764edd}
.wl-t{--fx-frame:#fcfbff;--fx-bar:#fff;--fx-url:#efedf2;--fx-ink:#3e315f;color-scheme:light dark;aspect-ratio:4/3}
@media(prefers-color-scheme:dark){.wl{--nova-violet:#b89cff}.wl-t{--fx-frame:#121114;--fx-bar:#252428;--fx-url:#121114;--fx-ink:#e7e1f8}}
.wl-t .in{top:0;bottom:auto;display:block;padding:0;border:0;background:var(--fx-frame);color:var(--fx-ink)}
.wl-t .tab{display:flex;align-items:center;gap:7px;width:min(78%,230px);height:28px;margin:0 0 0 6px;padding:5px 9px 0;box-sizing:border-box;position:relative;top:4px;border-radius:6px 6px 0 0;background:var(--fx-bar)}
.wl-t .tab .wl-fav{width:16px;height:16px;border-radius:3px;top:-3px}
.wl-t .tab b{flex:1;font-size:12px;font-weight:400;position:relative;top:-3px}
.wl-t .bar{display:flex;align-items:center;gap:12px;height:36px;margin-top:4px;padding:0 10px;background:var(--fx-bar);border-bottom:1px solid color-mix(in srgb,var(--fx-ink) 14%,transparent)}
.wl-t .in i{flex:none;display:block;width:13px;height:13px;background:currentColor;-webkit-mask:var(--i) center/contain no-repeat;mask:var(--i) center/contain no-repeat}
.wl-t .url{flex:1;min-width:0;display:flex;align-items:center;gap:7px;height:26px;padding:0 9px;border-radius:4px;background:var(--fx-url);font-size:12px;box-shadow:0 0 0 1px color-mix(in srgb,var(--fx-ink) 12%,transparent)}
.wl-t .url span{overflow:hidden;white-space:nowrap;text-overflow:ellipsis}.wl-t .in .url small{margin-left:auto;font-size:11px;color:var(--fx-ink);opacity:.6}
.wl-t .in .url i{width:11px;height:11px;opacity:.75}
.wl-t .bk{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M6.055 2.219a.75.75 0 0 1 1.061 1.06L3.145 7.25H14.25a.75.75 0 0 1 0 1.5H3.147l3.97 3.969a.75.75 0 0 1-1.061 1.063L1.513 9.238A1.74 1.74 0 0 1 1 8c0-.467.182-.907.513-1.237z"/></svg>')}
.wl-t .fw{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M8.884 2.218a.75.75 0 0 1 1.061 0l4.543 4.543c.331.33.513.77.513 1.237s-.182.907-.513 1.238l-4.543 4.543a.75.75 0 0 1-.53.22V14a.751.751 0 0 1-.53-1.281L12.85 8.75H1.75a.75.75 0 0 1 0-1.5h11.105L8.884 3.28a.75.75 0 0 1 0-1.061"/></svg>');opacity:.4}
.wl-t .rl{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M7.49 2a6.48 6.48 0 0 1 4.495 1.807l1.161-1.16a.5.5 0 0 1 .854.354V6.5a.5.5 0 0 1-.5.5H10a.5.5 0 0 1-.353-.854l1.278-1.28a5 5 0 1 0 1.33 5.151.75.75 0 1 1 1.43.456A6.502 6.502 0 0 1 .99 8.5 6.5 6.5 0 0 1 7.49 2"/></svg>')}
.wl-t .lk{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M8 0a4 4 0 0 1 4 4v2.312a2.75 2.75 0 0 1 2 2.646v4.084a2.755 2.755 0 0 1-2.415 2.732 28.5 28.5 0 0 1-7.2-.004C3.01 15.594 2 14.409 2 13.042V8.958a2.75 2.75 0 0 1 2-2.645V4a4 4 0 0 1 4-4m0 7.5a27 27 0 0 0-3.396.214A1.255 1.255 0 0 0 3.5 8.958v4.084c0 .63.468 1.163 1.075 1.24a27 27 0 0 0 6.821.004 1.255 1.255 0 0 0 1.104-1.244V8.958c0-.63-.467-1.163-1.074-1.24A27 27 0 0 0 8 7.5m0-6A2.5 2.5 0 0 0 5.5 4v2.111a28.6 28.6 0 0 1 5 0V4A2.5 2.5 0 0 0 8 1.5"/></svg>')}
.wl-t .xx{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M12.72 3.22a.75.75 0 1 1 1.06 1.06L9.56 8.5l4.22 4.22a.75.75 0 1 1-1.06 1.06L8.5 9.56l-4.22 4.22a.75.75 0 1 1-1.06-1.06L7.44 8.5 3.22 4.28a.75.75 0 1 1 1.06-1.06L8.5 7.44z"/></svg>')}
/* Nova: rounder, the tab and the address bar as soft pills */
.wl-t{border-radius:18px}.wl-t .tab{border-radius:12px 12px 0 0}.wl-t .url{border-radius:99px;padding:0 12px}
.wl-t:hover{border-color:var(--nova-violet)}.wl-t .url .lk{background:var(--nova-violet);opacity:1}
.wl-t .in .tab .xx{width:10px;height:10px;position:relative;top:-3px}
/* the whole window: new tab, list of tabs, window buttons, bookmark star, add-ons and the settings menu */
.wl-t .tabs{display:flex;align-items:center;gap:11px;height:32px;padding-right:10px}
.wl-t .tabs .tab{flex:0 1 auto;width:min(56%,200px);min-width:0;align-self:flex-start}
.wl-t .tabs .sp{flex:1}
.wl-t .in .tabs>i{width:11px;height:11px}
.wl-t .in .tabs>.mi{-webkit-mask:none;mask:none;height:1.5px}
.wl-t .in .tabs>.mx{-webkit-mask:none;mask:none;background:none;border:1.5px solid currentColor;border-radius:2px;width:9px;height:9px;box-sizing:border-box}
.wl-t .bar{gap:9px}
.wl-t .nt{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M8 2a.75.75 0 0 1 .75.75v4.5h4.5a.75.75 0 0 1 0 1.5h-4.5v4.5a.75.75 0 0 1-1.5 0v-4.5h-4.5a.75.75 0 0 1 0-1.5h4.5v-4.5A.75.75 0 0 1 8 2"/></svg>')}
.wl-t .dn{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M12.72 4.883a.75.75 0 0 1 1.062 1.06l-4.544 4.545c-.33.33-.77.512-1.236.512H8c-.467 0-.907-.182-1.237-.512L2.22 5.944a.75.75 0 0 1 1.06-1.061l4.544 4.543a.25.25 0 0 0 .354 0z"/></svg>')}
.wl-t .mn{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M13.25 11a.75.75 0 0 1 0 1.5H2.75a.75.75 0 0 1 0-1.5zm0-4a.75.75 0 0 1 0 1.5H2.75a.75.75 0 0 1 0-1.5zm0-4a.75.75 0 0 1 0 1.5H2.75a.75.75 0 0 1 0-1.5z"/></svg>')}
.wl-t .bm{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M6.465 1.48c.643-1.314 2.58-1.268 3.137.13h.001l1.184 2.974 3.598.235.134.013c1.364.192 2.031 1.92.957 2.939q-.33.314-.706.63a16 16 0 0 1-2.24 1.575l.855 3.351c.383 1.5-1.219 2.649-2.522 1.92a18 18 0 0 1-2.858-1.988 18 18 0 0 1-1.024.809l-.44.311a18 18 0 0 1-1.394.867c-1.303.73-2.906-.419-2.523-1.918l.852-3.352A16 16 0 0 1 .533 7.772c-1.11-1.053-.362-2.86 1.09-2.953l3.598-.235 1.185-2.973zm1.745.685a.22.22 0 0 0-.41 0L6.44 5.58a.75.75 0 0 1-.648.471l-4.072.265a.22.22 0 0 0-.2.15.2.2 0 0 0-.012.12c.006.029.02.061.057.097l.31.284q.159.144.33.287c.9.758 1.77 1.302 2.495 1.689a.75.75 0 0 1 .373.846l-.996 3.909a.2.2 0 0 0 .003.13.2.2 0 0 0 .074.096.23.23 0 0 0 .259.014c.414-.233.843-.496 1.279-.795l.403-.286q.588-.432 1.073-.854a1.27 1.27 0 0 1 1.58-.074l.094.074.335.284q.345.284.737.57l.402.285q.655.449 1.28.796c.096.054.187.04.26-.014a.2.2 0 0 0 .073-.095.2.2 0 0 0 .003-.13l-.996-3.91a.75.75 0 0 1 .373-.846 14.4 14.4 0 0 0 3.135-2.26l.04-.052a.2.2 0 0 0 .017-.045.2.2 0 0 0-.012-.12.22.22 0 0 0-.2-.15l-4.072-.265a.75.75 0 0 1-.648-.47L8.445 2.757z"/></svg>')}
.wl-t .ex{--i:url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill-rule="evenodd" d="M8.625.001a2.5 2.5 0 0 1 2.5 2.5v.603q.708.054 1.463.143A2.75 2.75 0 0 1 15 5.98v6.045a2.76 2.76 0 0 1-2.445 2.734 34 34 0 0 1-7.581.06l-.56-.063A2.755 2.755 0 0 1 2 12.023V10.75a.75.75 0 0 1 .75-.75h1.157c.56 0 1.006-.382 1.078-.826l.013-.117A1 1 0 0 0 4 8H2.75A.75.75 0 0 1 2 7.25V5.977c0-1.369 1.009-2.56 2.393-2.728q.71-.087 1.482-.146V2.5a2.5 2.5 0 0 1 2.5-2.5zm-.25 1.5a1 1 0 0 0-1 1v1.303a.75.75 0 0 1-.708.749c-.737.04-1.436.105-2.093.185A1.24 1.24 0 0 0 3.5 5.977V6.5H4a2.5 2.5 0 0 1 2.467 2.914c-.208 1.275-1.376 2.086-2.56 2.086H3.5v.522c0 .631.475 1.168 1.094 1.243a32.6 32.6 0 0 0 7.783.003l.12-.021a1.255 1.255 0 0 0 1.003-1.224V5.98c0-.633-.474-1.169-1.09-1.243a33 33 0 0 0-2.077-.182.75.75 0 0 1-.708-.75V2.502a1 1 0 0 0-1-1z"/></svg>')}
.wl-t img.pic{top:68px;height:calc(100% - 68px)}
.wl-t .nw,.wl-pig,.wl-h{top:76px}.wl-t .wl-pig~.nw{top:106px}
.wl-hero{flex-direction:column;justify-content:center;text-align:center;padding-top:46px}
.wl-hero h1{font-size:clamp(40px,6vw,72px)}
.wl-hero::before{background:radial-gradient(700px 260px at 50% 30%,color-mix(in srgb,var(--acc) 20%,transparent),transparent 70%)}
.wl-stats{justify-content:center}
.wl-grid{padding-bottom:10px}
@media(max-width:700px){.wl{--g:10px}.wl-hero{padding-top:14px}.wl-hero h1{font-size:34px}.wl-stats{width:100%}.wl-stat{flex:1;padding:9px 10px}.wl-bar{margin-bottom:12px}}
</style>`

const shotUIJS = `<div class=wv id=wv aria-hidden=true role=dialog aria-label="Picture viewer"><div class=bgp id=wvbg></div><div class=bar id=wvbar></div>
<div class=tb><div class=who><span id=wvfav></span><b id=wvt></b><small id=wvago></small></div><span class=k id=wvk></span><button class=rb id=wvx type=button aria-label="Close">✕</button></div>
<div class=mid><button class="rb pv" id=wvp type=button aria-label="Previous">‹</button><div class=stage id=wvs><img id=wvi alt=""></div><button class="rb nx" id=wvn type=button aria-label="Next">›</button></div>
<div class=dock><a class=go id=wvgo href="#">🔎 Search this site</a><a id=wvop href="#" target=_blank rel="noopener noreferrer">↗ Open the page</a><button id=wvf type=button>♡ Save</button><button id=wvl type=button>▶ Slideshow</button><button id=wvrt type=button>⟳ New screenshot</button><a id=wvab href="#">ⓘ About</a><a id=wvcm href="#">⇆ Compare</a><button id=wvc type=button>⧉ Copy link</button></div>
<div class=strip id=wvstrip></div></div>
<div class=wvh id=wvh hidden><div><h3>Keys</h3><p><span>Search</span><kbd>/</kbd></p><p><span>Random picture</span><kbd>R</kbd></p><p><span>Next, previous</span><kbd>→</kbd> <kbd>←</kbd></p><p><span>Save</span><kbd>S</kbd></p><p><span>Slideshow</span><kbd>Space</kbd></p><p><span>Close</span><kbd>Esc</kbd></p></div></div>
` + shotJS + `<script>
(function(){
const root=document.querySelector('.wl'),grid=document.querySelector('.wl-grid'),v=document.getElementById('wv'),im=document.getElementById('wvi'),$=id=>document.getElementById(id);
let cur=0,timer=null;root.classList.add('wl-js');
const tiles=()=>[...grid.querySelectorAll('.wl-t')],vis=()=>tiles().filter(t=>t.offsetParent!==null);
function bucket(r,g,b){const mx=Math.max(r,g,b),mn=Math.min(r,g,b),d=mx-mn,l=(mx+mn)/510;if(l>.9)return 'light';if(l<.16)return 'dark';if(d<26)return l>.6?'light':'dark';let h;if(mx===r)h=((g-b)/d+6)%6;else if(mx===g)h=(b-r)/d+2;else h=(r-g)/d+4;h*=60;return h<15||h>=345?'red':h<45?'orange':h<70?'yellow':h<165?'green':h<200?'teal':h<255?'blue':h<290?'purple':'pink'}
function tint(p){try{const c=document.createElement('canvas');c.width=c.height=1;const x=c.getContext('2d');x.drawImage(p,0,0,1,1);const d=x.getImageData(0,0,1,1).data,t=p.closest('.wl-t');if(t){t.dataset.c=bucket(d[0],d[1],d[2]);t.style.setProperty('--rgb',d[0]+','+d[1]+','+d[2]);if(grid.dataset.color)applyColor()}}catch(e){}}
function fade(r){r.querySelectorAll('img.pic:not(.seen)').forEach(p=>{p.classList.add('seen');const ok=()=>{p.classList.add('ok');tint(p)};if(p.complete&&p.naturalWidth)ok();else p.addEventListener('load',ok)})}
fade(document);
// the filter panel, and cards that lean towards the pointer
const fil=$('wlfil'),pan=$('wlpanel');fil.onclick=()=>fil.setAttribute('aria-expanded',pan.classList.toggle('on'));
if(matchMedia('(hover:hover)').matches&&!matchMedia('(prefers-reduced-motion:reduce)').matches){
  const flat=t=>{t.style.removeProperty('--rx');t.style.removeProperty('--ry')};
  grid.addEventListener('pointermove',e=>{const t=e.target.closest('.wl-t');if(!t)return;const r=t.getBoundingClientRect(),x=(e.clientX-r.left)/r.width,y=(e.clientY-r.top)/r.height;
    t.style.setProperty('--mx',x*100+'%');t.style.setProperty('--my',y*100+'%');t.style.setProperty('--rx',(.5-y)*7+'deg');t.style.setProperty('--ry',(x-.5)*7+'deg')});
  grid.addEventListener('pointerout',e=>{const t=e.target.closest('.wl-t');if(t&&!t.contains(e.relatedTarget))flat(t)});
}
// colour: tiles whose colour is known and different are hidden
function applyColor(){const c=grid.dataset.color||'';tiles().forEach(t=>{t.style.display=(c&&t.dataset.c&&t.dataset.c!==c)?'none':''})}
document.querySelectorAll('.wl-sw').forEach(b=>b.onclick=()=>{const on=b.classList.contains('on');document.querySelectorAll('.wl-sw').forEach(x=>x.classList.remove('on'));if(on)delete grid.dataset.color;else{b.classList.add('on');grid.dataset.color=b.dataset.c}applyColor()});
// size
const zs=$('wlsize');function size(px){root.style.setProperty('--min',px+'px');try{localStorage.setItem('wlmin',px)}catch(e){}}
if(zs){try{const s=+localStorage.getItem('wlmin');if(s>=160&&s<=640){zs.value=s;size(s)}}catch(e){}zs.oninput=()=>size(zs.value)}
// favourites (kept in this browser)
let favs=[];try{favs=JSON.parse(localStorage.getItem('sgfav')||'[]')}catch(e){}
const fb=$('wlfavs'),inFav=!!grid.dataset.favs;
function paint(){if(fb){fb.classList.toggle('on',inFav);const s=fb.querySelector('small');if(s)s.textContent=favs.length}grid.querySelectorAll('.wl-h').forEach(b=>{const on=favs.includes(b.dataset.h);b.classList.toggle('on',on);b.textContent=on?'♥':'♡'});const t=vis()[cur];if(t&&$('wvf'))$('wvf').textContent=favs.includes(t.dataset.h)?'♥ Saved':'♡ Save'}
function toggle(h){const k=favs.indexOf(h);if(k>=0)favs.splice(k,1);else favs.unshift(h);try{localStorage.setItem('sgfav',JSON.stringify(favs.slice(0,300)))}catch(e){}paint()}
paint();
if(fb)fb.onclick=()=>{const u=new URL(location.href);u.searchParams.delete('p');u.hash='';if(inFav){u.searchParams.delete('favs');location.href=u.toString()}else if(favs.length){u.searchParams.set('favs',favs.slice(0,120).join(','));location.href=u.toString()}else{const s=fb.querySelector('small');s.textContent='♡?';setTimeout(paint,2000)}};
// viewer
function strip(cs){const s=$('wvstrip');s.textContent='';for(let d=-5;d<=5;d++){const t=cs[(cur+d+cs.length*9)%cs.length],g=new Image();g.src=t.dataset.img;g.alt='';if(d===0)g.className='cur';g.onclick=()=>show(cur+d);s.append(g)}}
function show(k){const cs=vis();if(!cs.length)return;cur=(k+cs.length)%cs.length;const t=cs[cur];v.classList.remove('zoom');
  if(v.classList.contains('on')){im.classList.add('sw');im.onload=()=>im.classList.remove('sw')}
  im.src=t.dataset.img;$('wvbg').style.backgroundImage='url("'+t.dataset.img+'")';
  $('wvt').textContent=t.dataset.title;$('wvago').textContent=t.dataset.ago;$('wvk').textContent=(cur+1)+' / '+cs.length;
  const f=t.querySelector('.wl-fav');$('wvfav').innerHTML=f?f.outerHTML:'';
  $('wvgo').href=t.dataset.href;$('wvop').href=t.dataset.open;
  const hst=(t.dataset.h||'').replace(/^https?:\/\//,'').replace(/\/.*$/,'').replace(/^www\./,'');
  $('wvab').href='/site/'+encodeURIComponent(hst);$('wvcm').href='/compare?a='+encodeURIComponent(hst);$('wvab').style.display=$('wvcm').style.display=hst?'':'none';
  $('wvrt').style.display=hst?'':'none';
  v.classList.add('on');v.setAttribute('aria-hidden','false');paint();strip(cs);
  try{history.replaceState(null,'','#v='+encodeURIComponent(t.dataset.title))}catch(e){}
  if(cur>=cs.length-4)more();
}
function hide(){stop();v.classList.remove('on','zoom');v.setAttribute('aria-hidden','true');im.removeAttribute('src');try{history.replaceState(null,'',location.pathname+location.search)}catch(e){}}
grid.addEventListener('click',e=>{const h=e.target.closest('.wl-h');if(h){e.preventDefault();e.stopPropagation();toggle(h.dataset.h);return}const t=e.target.closest('.wl-t');if(!t||e.ctrlKey||e.metaKey||e.shiftKey||e.button)return;e.preventDefault();show(vis().indexOf(t))});
$('wvx').onclick=hide;$('wvp').onclick=()=>show(cur-1);$('wvn').onclick=()=>show(cur+1);
$('wvf').onclick=()=>{const t=vis()[cur];if(t)toggle(t.dataset.h)};
function copy(b,text,label){(navigator.clipboard?navigator.clipboard.writeText(text):Promise.reject()).then(()=>{b.textContent='✓ Copied'},()=>{b.textContent='Not allowed'});setTimeout(()=>{b.textContent=label},1600)}
$('wvc').onclick=function(){const o=vis()[cur].dataset.open;copy(this,o.startsWith('http')?o:location.origin+o,'⧉ Copy link')};
const lv=$('wlview');if(lv)lv.onclick=function(){copy(this,location.origin+location.pathname+location.search,'⧉ Link')};
$('wvrt').onclick=function(){const t=vis()[cur];if(!t)return;const h=t.dataset.h,b=this,old='⟳ New screenshot';b.disabled=true;b.textContent='Asking …';
  if(h.includes('/')){
    const end=(m,ms)=>{b.style.background='';b.textContent=m;b.disabled=false;setTimeout(()=>{b.textContent=old},ms||9000)};
    const bar=(m,p)=>{b.textContent=m;b.style.background='linear-gradient(90deg,var(--acc) '+p+'%,rgba(255,255,255,.1) '+p+'%)'};
    const watch=()=>fetch('/screenshots/page?url='+encodeURIComponent(h)+'&t='+Date.now()).then(r=>r.json()).then(d=>{
      if(d.state==='done'){const u='/pshot/'+d.key+'.jxl?t='+Date.now();im.src=u;const p=t.querySelector('img.pic');if(p)p.src=u;end('✅ Done in '+d.seconds+' s')}
      else if(d.state==='failed')end('🚫 '+d.why,12000);
      else if(d.state&&d.seconds<300){bar((d.state==='checking'?'⏳ Checking the page… ':'📸 Taking the picture… ')+d.seconds+' s',Math.min(95,8+d.seconds*4));setTimeout(watch,1000)}
      else end('No news. Reload later.')}).catch(()=>end('Lost contact. Reload later.'));
    fetch('/screenshots/page',{method:'POST',body:new URLSearchParams({url:h,retake:'1'})}).then(r=>{const a=new URL(r.url).searchParams.get('asked');
      if(a==='yes'){bar('⏳ In line…',5);watch()}else end(a==='slow'?'5000 an hour reached, try later':a==='full'?'The line is full':'🚫 Not possible for this page')}).catch(()=>end('Could not ask'));return}
  const t0=Date.now(),secs=()=>Math.round((Date.now()-t0)/1000);
  const end=(m,ms)=>{b.style.background='';b.textContent=m;b.disabled=false;setTimeout(()=>{b.textContent=old},ms||9000)};
  const bar=(m,p)=>{b.textContent=m;b.style.background='linear-gradient(90deg,var(--acc) '+p+'%,rgba(255,255,255,.1) '+p+'%)'};
  const done=()=>{const u='/shot/'+encodeURIComponent(h)+'.jxl?t='+Date.now();im.src=u;const p=t.querySelector('img.pic');if(p)p.src=u;end('✅ Done in '+secs()+' s')};
  const fail=m=>end('🚫 '+(/robots/.test(m)?'The site’s robots.txt does not allow it':/opt|noimageindex|noarchive|nosnippet/.test(m)?'The site does not want screenshots':/shows an error/.test(m)?'The site showed an error page':/bot|title card/.test(m)?'The site has a bot check':/IP address/.test(m)?'The page shows an IP address':(m||'It did not work').slice(0,90)),12000);
  const poll=()=>fetch('/api/retake?site='+encodeURIComponent(h)+'&t='+Date.now()).then(r=>r.json()).then(d=>{if(d.state==='done')done();else if(d.state==='failed')fail(d.message);else if(secs()<300){bar('📸 Taking the picture… '+secs()+' s',Math.min(95,8+secs()*4));setTimeout(poll,1000)}else end('No news. Reload later.')}).catch(()=>end('Lost contact. Reload later.'));
  bar('⏳ In line…',5);
  fetch('/api/retake?site='+encodeURIComponent(h),{method:'POST'}).then(r=>r.json()).then(d=>{if(d.state==='done')done();else if(d.state==='running')poll();else fail(d.message)}).catch(()=>end('Could not ask'))};
const sb=$('wvl'),bar=$('wvbar');
function stop(){clearInterval(timer);timer=null;sb.textContent='▶ Slideshow';bar.classList.remove('go')}
function play(){sb.textContent='❚❚ Pause';const tick=()=>{bar.classList.remove('go');void bar.offsetWidth;bar.classList.add('go')};tick();timer=setInterval(()=>{show(cur+1);tick()},4000)}
sb.onclick=()=>timer?stop():play();
const help=$('wvh');help.onclick=()=>{help.hidden=true};
function random(){const n=vis().length;if(n)show(Math.floor(Math.random()*n))}
const rb=$('wlrand');if(rb)rb.onclick=random;
document.addEventListener('keydown',e=>{
  const free=!/INPUT|TEXTAREA/.test((document.activeElement||{}).tagName);
  if(e.key==='?'&&free){help.hidden=!help.hidden;return}
  if(e.key==='Escape'&&!help.hidden){help.hidden=true;return}
  if(!v.classList.contains('on')){
    if(e.key==='/'&&free){const f=document.querySelector('.wl-find input');if(f){e.preventDefault();f.focus();f.select()}}
    else if((e.key==='r'||e.key==='R')&&free&&!e.ctrlKey&&!e.metaKey)random();
    return}
  if(e.key==='Escape')hide();else if(e.key==='ArrowLeft')show(cur-1);else if(e.key==='ArrowRight')show(cur+1);else if(e.key==='s'||e.key==='S'){const t=vis()[cur];if(t)toggle(t.dataset.h)}else if(e.key===' '){e.preventDefault();timer?stop():play()}});
let sx=null;v.addEventListener('touchstart',e=>{sx=e.touches[0].clientX},{passive:true});v.addEventListener('touchend',e=>{if(sx===null||v.classList.contains('zoom'))return;const dx=e.changedTouches[0].clientX-sx;if(Math.abs(dx)>60)show(cur+(dx<0?1:-1));sx=null},{passive:true});
// endless scrolling
let page=+grid.dataset.page,pages=+grid.dataset.pages,busy=false;const mb=$('wlmb'),mw=$('wlmore');
function more(){if(busy||page>=pages)return;busy=true;if(mb)mb.textContent='Loading…';
  const days=grid.querySelectorAll('.wl-day'),ld=days.length?(days[days.length-1].firstChild.textContent||''):'';
  fetch('/screenshots?'+grid.dataset.qs+'&p='+(page+1)+'&frag=1&lastday='+encodeURIComponent(ld)).then(r=>r.text()).then(h=>{grid.insertAdjacentHTML('beforeend',h);page++;fade(grid);paint();applyColor();busy=false;if(mb)mb.textContent='Show more';if(page>=pages&&mw)mw.hidden=true;else watch()}).catch(()=>{busy=false;if(mb)mb.textContent='Try again'})}
if(mw&&page<pages){mw.hidden=false;if(mb)mb.onclick=more}
let io=null;function watch(){if(!('IntersectionObserver' in window)||!mw)return;if(io)io.disconnect();io=new IntersectionObserver(es=>{if(es[0].isIntersecting)more()},{rootMargin:'900px'});io.observe(mw)}
watch();
(function(){const m=/#v=(.+)$/.exec(location.hash);if(!m)return;const t=decodeURIComponent(m[1]),k=vis().findIndex(x=>x.dataset.title===t);if(k>=0)show(k)})();
const total=+grid.dataset.total,nb=$('wlnew');
if(nb)setInterval(()=>{if(document.hidden)return;fetch('/screenshots?count=1').then(r=>r.json()).then(d=>{if(d.total>total){$('wlnewn').textContent=(d.total-total).toLocaleString('en-GB');nb.classList.add('on')}}).catch(()=>{})},30000);
})();
</script>`

// shotImg / shotHref: the picture and the link of one entry (a site's front page, or a single page)
func shotImg(e shotEntry) string {
	// the time it was taken is part of the address: a new picture is never hidden by a cached old one
	v := fmt.Sprintf("?v=%d", e.At.Unix())
	if e.Key != "" {
		return "/pshot/" + e.Key + ".jxl" + v
	}
	return "/shot/" + url.PathEscape(e.Host) + ".jxl" + v
}

// shotScore: the privacy score (out of 10) of the site a picture shows, as seen from the US; 0 = not measured yet
func shotScore(e shotEntry) int {
	trLoad()
	if r := trGet(trackSite(hostOf(shotOpen(e)))); r != nil && r.Method == "ublock" && r.At > 1796723658 {
		return trOut10(r.Score)
	}
	return 0
}

func shotHref(e shotEntry) string {
	if e.Key != "" {
		return e.URL
	}
	return "/search?q=site:" + url.QueryEscape(e.Host)
}

// shotOpen: the page itself (for a site, its front page)
func shotOpen(e shotEntry) string {
	if e.Key != "" {
		return e.URL
	}
	return "https://" + e.Host
}

// shotAgo: "5 min ago", "3 h ago", "2 days ago"
func shotAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < 90*time.Second:
		return "just now"
	case d < 90*time.Minute:
		return fmt.Sprintf("%d min ago", int(d.Minutes()+.5))
	case d < 36*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()+.5))
	case d < 60*24*time.Hour:
		return fmt.Sprintf("%d days ago", int(d.Hours()/24+.5))
	}
	return t.Format("2 Jan 2006")
}

// shotDay: the heading of the day a picture belongs to
func shotDay(t time.Time) string {
	n := time.Now()
	day := func(x time.Time) string { return x.Format("2006-01-02") }
	switch day(t) {
	case day(n):
		return "Today"
	case day(n.AddDate(0, 0, -1)):
		return "Yesterday"
	}
	return t.Format("Mon 2 January 2006")
}

// shotExtra: the type, order and favourites of the view, carried into every link of the page
func shotExtra(kind, sortBy, favs string) string {
	s := ""
	if kind != "" {
		s += "&kind=" + kind
	}
	if sortBy != "" {
		s += "&sort=" + sortBy
	}
	if favs != "" {
		s += "&favs=" + url.QueryEscape(favs)
	}
	return s
}

func shotHue(h string) int {
	x := 0
	for _, c := range h {
		x = (x*31 + int(c)) % 360
	}
	return x
}

// shotView: everything the page needs to be drawn
type shotView struct {
	Q, Since, Kind, SortBy, Favs string
	Total, Sites, Pages          int
	Today, Week                  int
	Daily                        []int
	Counts                       []int // the pictures in each time window
	NList, Page, Last            int
	Cards                        []shotEntry // the pictures of this page
	FavMode                      bool
	Taken, Waiting, PerDay       int
}

// the colour swatches: name and the colour shown
var shotColors = [][2]string{{"red", "#e5484d"}, {"orange", "#f76b15"}, {"yellow", "#f5d90a"}, {"green", "#30a46c"}, {"teal", "#12a594"}, {"blue", "#3e63dd"},
	{"purple", "#8e4ec6"}, {"pink", "#d6409f"}, {"light", "#f1f3f5"}, {"dark", "#202225"}}

// shotAppHTML: the whole page (floating bar with search and menus, the mosaic, the viewer)
func shotAppHTML(v shotView) string {
	var b strings.Builder
	base := func(q, since, kind, sortBy, favs string) string {
		u := "/screenshots?q=" + url.QueryEscape(q)
		if since != "" {
			u += "&since=" + since
		}
		return u + shotExtra(kind, sortBy, favs)
	}
	pill := func(label, href, n string, on bool) string {
		cls := "wl-p"
		if on {
			cls += " on"
		}
		small := ""
		if n != "" {
			small = "<small>" + n + "</small>"
		}
		return fmt.Sprintf(`<a class="%s" href="%s">%s%s</a>`, cls, html.EscapeString(href), label, small)
	}

	b.WriteString(`<div class=wl><section class=wl-hero><div><h1>The Wall</h1><p>The web, photographed by our own robot.</p><p><a class=wl-b href="/screenshots/wrapped">🎁 Screenshot Wrapped</a> <a class=wl-b href="/screenshots/tv">📺 Wall TV</a></p></div><div class=wl-stats>`)
	fmt.Fprintf(&b, `<div class=wl-stat><b>%s</b><small>pictures</small></div><div class=wl-stat><b>%s</b><small>today</small></div><div class=wl-stat><b>%s</b><small>this week</small></div>`, commas(v.Total), commas(v.Today), commas(v.Week))
	top := 1
	for _, n := range v.Daily {
		top = max(top, n)
	}
	b.WriteString(`<div class=wl-stat><div class=wl-spark>`)
	for _, n := range v.Daily {
		fmt.Fprintf(&b, `<i style="height:%d%%" title="%d"></i>`, n*100/top, n)
	}
	b.WriteString(`</div><small>last 14 days</small></div></div></section><header class=wl-bar><div class=wl-top><div class=wl-seg>`)
	b.WriteString(pill("Everything", base(v.Q, v.Since, "", v.SortBy, ""), "", v.Kind == "" && !v.FavMode))
	b.WriteString(pill("Front pages", base(v.Q, v.Since, "sites", v.SortBy, ""), "", v.Kind == "sites" && !v.FavMode))
	b.WriteString(pill("Single pages", base(v.Q, v.Since, "pages", v.SortBy, ""), "", v.Kind == "pages" && !v.FavMode))
	b.WriteString(pill("🐽 No trackers", base(v.Q, v.Since, "clean", v.SortBy, ""), "", v.Kind == "clean" && !v.FavMode))
	b.WriteString(`</div>`)
	fmt.Fprintf(&b, `<form class=wl-find method=get action=/screenshots><input name=q value="%s" placeholder="Find a website   ( / )" aria-label="Find a website" autocomplete=off>`, html.EscapeString(v.Q))
	for _, h := range [][2]string{{"since", v.Since}, {"kind", v.Kind}, {"sort", v.SortBy}, {"favs", v.Favs}} {
		if h[1] != "" {
			fmt.Fprintf(&b, `<input type=hidden name=%s value="%s">`, h[0], html.EscapeString(h[1]))
		}
	}
	favCls := "wl-b"
	if v.FavMode {
		favCls += " on"
	}
	fmt.Fprintf(&b, `</form><div class=wl-btns><button class="%s" id=wlfavs type=button>♥ <small>0</small></button><button class=wl-b id=wlrand type=button>🎲 Random</button><button class=wl-b id=wlview type=button>⧉ Link</button><button class=wl-b id=wlfil type=button aria-expanded=false>⚙ Filters</button></div></div>`, favCls)

	open := "" // the panel stays open while one of its filters is in use
	if v.Since != "" || v.SortBy != "" {
		open = " on"
	}
	b.WriteString(`<div class="wl-panel` + open + `" id=wlpanel><div class=wl-grp><span class=lab>Taken</span>`)
	b.WriteString(pill("Any time", base(v.Q, "", v.Kind, v.SortBy, v.Favs), "", v.Since == ""))
	for i, sw := range shotWindows {
		b.WriteString(pill(sw.Label, base(v.Q, sw.Key, v.Kind, v.SortBy, v.Favs), commas(v.Counts[i]), v.Since == sw.Key))
	}
	b.WriteString(`</div><div class=wl-grp><span class=lab>Order</span>`)
	b.WriteString(pill("Newest", base(v.Q, v.Since, v.Kind, "", v.Favs), "", v.SortBy == ""))
	b.WriteString(pill("Oldest", base(v.Q, v.Since, v.Kind, "old", v.Favs), "", v.SortBy == "old"))
	b.WriteString(pill("A to Z", base(v.Q, v.Since, v.Kind, "az", v.Favs), "", v.SortBy == "az"))
	b.WriteString(`</div><div class=wl-grp><span class=lab>Colour</span>`)
	for _, c := range shotColors {
		fmt.Fprintf(&b, `<button type=button class=wl-sw data-c="%s" style="--sw:%s" aria-label="%s" title="%s"></button>`, c[0], c[1], c[0], c[0])
	}
	b.WriteString(`</div><div class=wl-grp><span class=lab>Size</span><input class=wl-size id=wlsize type=range min=160 max=640 step=10 value=320 aria-label="Size of the pictures"></div></div></header>`)

	b.WriteString(`<div class=wl-new id=wlnew><span><b id=wlnewn>0</b> new screenshots</span><a href="">Show them</a></div>`)
	favFlag := map[bool]string{true: "1", false: ""}[v.FavMode]
	feat := ""
	if v.Q == "" && v.Since == "" && v.SortBy == "" && v.Page == 1 && !v.FavMode && v.Kind == "" {
		feat = " feat" // the first picture of the default view is four times as big
	}
	fmt.Fprintf(&b, `<div class="wl-grid%s" data-page="%d" data-pages="%d" data-total="%d" data-favs="%s" data-qs="%s">`, feat, v.Page, v.Last, v.Total, favFlag, html.EscapeString("q="+url.QueryEscape(v.Q)+"&since="+v.Since+shotExtra(v.Kind, v.SortBy, v.Favs)))
	b.WriteString(shotUIGrid(v.Cards, v.SortBy, ""))
	b.WriteString(`</div>`)
	if len(v.Cards) == 0 {
		msg := "No website matches."
		if v.FavMode {
			msg = "No favourites here yet. The ♡ on a picture saves it."
		} else if v.Since != "" {
			msg = "No screenshots were taken in that time. A longer time shows more."
		}
		b.WriteString(`<p class=wl-empty>` + msg + `</p>`)
	}
	b.WriteString(`<div class=wl-more id=wlmore hidden><button type=button id=wlmb>Show more</button></div>`)
	if v.Last > 1 {
		link := func(n int, label string) string {
			return fmt.Sprintf(`<a class=pbtn href="/screenshots?q=%s&since=%s&p=%d%s">%s</a>`, url.QueryEscape(v.Q), v.Since, n, shotExtra(v.Kind, v.SortBy, v.Favs), label)
		}
		b.WriteString(`<div class=wl-pg>`)
		if v.Page > 1 {
			b.WriteString(link(v.Page-1, "&larr; Previous"))
		}
		fmt.Fprintf(&b, `<span>Page %d of %d</span>`, v.Page, v.Last)
		if v.Page < v.Last {
			b.WriteString(link(v.Page+1, "Next &rarr;"))
		}
		b.WriteString(`</div>`)
	}
	fmt.Fprintf(&b, `<p class=wl-note>A page gets a screenshot when its result first shows up in a search. Today %d of %d automatic screenshots are used, %d are waiting in line. The pictures are JPEG XL: a browser that supports that format is needed. 🐽 is the privacy score of the site: 10 means no trackers were seen.</p><p class=wl-note>The pictures are small previews of public pages, shown so that sites are easier to find. The pages and their content belong to the sites' owners. A site that asks not to be photographed (robots.txt, noimageindex, nosnippet) is skipped. The owner of a site can have its screenshots deleted in the <a href="/webmaster">webmaster tools</a> or by writing to the address in the <a href="/impressum.txt">Impressum</a>.</p></div>`, v.Taken, v.PerDay, v.Waiting)
	b.WriteString(shotUIJS)
	b.WriteString(shotFoxUI) // the buttons of the Firefox windows (foxui.go)
	return b.String()
}

// shotUICardN: one tile of the mosaic; n is its place on the page (for the staggered entrance)
func shotUICardN(e shotEntry, n int) string {
	host := strings.TrimPrefix(hostOf(e.Host), "www.")
	if host == "" {
		host = strings.TrimPrefix(e.Host, "www.")
	}
	initial := "?"
	if host != "" {
		initial = strings.ToUpper(host[:1])
	}
	title := html.EscapeString(clip(e.Host, 70))
	href := html.EscapeString(shotHref(e))
	img := shotImg(e)
	badge := ""
	if time.Since(e.At) < time.Hour {
		badge = `<span class=nw>New</span>`
	}
	if n := shotScore(e); n > 0 { // before the "New" badge, which then sits below it
		cls := "b"
		if n >= 9 {
			cls = "g"
		} else if n >= 6 {
			cls = "m"
		}
		badge = fmt.Sprintf(`<span class="wl-pig %s" title="Privacy score: 10 = no trackers seen">🐽 %d/10</span>`, cls, n) + badge
	}
	hue := shotHue(host)
	fav := fmt.Sprintf(`<span class=wl-fav style="background:hsl(%d 55%% 45%%)">%s<img src="/flowcdn/fav/%s.jxl" alt="" loading=lazy referrerpolicy=no-referrer onerror="this.remove()"></span>`, hue, html.EscapeString(initial), url.PathEscape(host))
	lock := "" // only for an address that really is https
	if strings.HasPrefix(shotOpen(e), "https://") {
		lock = `<i class=lk></i>`
	}
	heart := fmt.Sprintf(`<button class=wl-h type=button data-h="%s" aria-label="Save to favourites" title="Save">♡</button>`, html.EscapeString(e.Host))
	return fmt.Sprintf(`<a class=wl-t style="--h:%d;--n:%d" href="%s" rel="noopener noreferrer" data-img="%s" data-title="%s" data-href="%s" data-open="%s" data-ago="%s" data-h="%s"><img class=pic src="%s" alt="" loading=lazy width=300 height=188>%s%s<span class=in><span class=tabs><span class=tab>%s<b>%s</b><i class=xx></i></span><i class=nt></i><span class=sp></span><i class=dn></i><i class=mi></i><i class=mx></i><i class=xx></i></span><span class=bar><i class=bk></i><i class=fw></i><i class=rl></i><span class=url>%s<span>%s</span><small>%s</small><i class=bm></i></span><i class=ex></i><i class=mn></i></span></span></a>`,
		hue, n, href, img, title, href, html.EscapeString(shotOpen(e)), shotAgo(e.At), html.EscapeString(e.Host), img, badge, heart, fav, title, lock, title, shotAgo(e.At))
}

func shotUICard(e shotEntry) string { return shotUICardN(e, 0) }

// shotUIGrid: the tiles of one page, with a big heading for every new day (lastDay: the day the previous pictures ended with)
func shotUIGrid(list []shotEntry, sortBy, lastDay string) string {
	var b strings.Builder
	for i, e := range list {
		if sortBy != "az" {
			if d := shotDay(e.At); d != lastDay {
				b.WriteString(`<div class=wl-day>` + html.EscapeString(d) + `</div>`)
				lastDay = d
			}
		}
		b.WriteString(shotUICardN(e, i%24))
	}
	return b.String()
}
