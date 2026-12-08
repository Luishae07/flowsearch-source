package main

// The new look of Flowsearch ("Aurora"): one stylesheet that is added after the old ones in every page (shell). Every rule starts with § (replaced by
// "html body " when the program starts), which makes it stronger than the old rules, so the old glass and aero style no longer shows through.
//   * colours: a calm near-black (or warm paper in light) with one accent, the amber of the logo; a faint aurora of amber and violet behind everything
//   * the header: a slim bar with a blurred background; the search box: a big pill with a soft shadow and a visible focus ring
//   * the home page (home2.go): a headline, a big search box and a "bento" grid of cards of different sizes
//   * results: every result is a card with a hairline border and an amber line on the left when the pointer is on it
// Plain CSS, with the variables of the old style (--bg, --card, --line, --ink, --dim, --acc, --link), so the light/dark theme button keeps working.

import "strings"

// only the original Aurora part (amber): everything that was added after it (polish, big, universe ...) is cut off here
var ui2CSS = strings.ReplaceAll(strings.SplitN(ui2Raw, "\n/* polish: keyboard focus", 2)[0], "§", "html body ")

const ui2Raw = `
:root{--bg:#0a0b10;--bg2:#10121a;--card:#12141c;--line:#222634;--ink:#edf0f7;--dim:#8e97ab;--acc:#ffb347;--acc-ink:#1a1204;--link:#8fc4ff;--glow:rgba(255,179,71,.13);--rad:20px;--shadow:0 1px 2px rgba(0,0,0,.35),0 22px 44px -28px rgba(0,0,0,.75)}
@media (prefers-color-scheme:light){:root{--bg:#fafaf7;--bg2:#fff;--card:#fff;--line:#e7e4db;--ink:#17161a;--dim:#6a6772;--acc:#d9730d;--acc-ink:#fff;--link:#1d4fd7;--glow:rgba(217,115,13,.12);--shadow:0 1px 2px rgba(30,25,10,.06),0 22px 44px -30px rgba(30,25,10,.3)}}
:root[data-theme=dark]{--bg:#0a0b10;--bg2:#10121a;--card:#12141c;--line:#222634;--ink:#edf0f7;--dim:#8e97ab;--acc:#ffb347;--acc-ink:#1a1204;--link:#8fc4ff;--glow:rgba(255,179,71,.13);--shadow:0 1px 2px rgba(0,0,0,.35),0 22px 44px -28px rgba(0,0,0,.75)}
:root[data-theme=light]{--bg:#fafaf7;--bg2:#fff;--card:#fff;--line:#e7e4db;--ink:#17161a;--dim:#6a6772;--acc:#d9730d;--acc-ink:#fff;--link:#1d4fd7;--glow:rgba(217,115,13,.12);--shadow:0 1px 2px rgba(30,25,10,.06),0 22px 44px -30px rgba(30,25,10,.3)}
html body{background:radial-gradient(900px 520px at 10% -12%,rgba(255,179,71,.12),transparent 62%),radial-gradient(820px 480px at 94% -8%,rgba(139,92,246,.11),transparent 62%),var(--bg);background-attachment:fixed;font-family:Inter,"Segoe UI",system-ui,-apple-system,Roboto,sans-serif}
::selection{background:var(--acc);color:var(--acc-ink)}

/* header (every page but the home page) */
§.top{position:sticky;top:0;z-index:30;background:color-mix(in srgb,var(--bg) 78%,transparent);backdrop-filter:blur(16px) saturate(1.4);-webkit-backdrop-filter:blur(16px) saturate(1.4);border:0;border-bottom:1px solid var(--line);box-shadow:none;pointer-events:auto}
§.top .logo,§.top .links,§.top .sbox{background:none;backdrop-filter:none;-webkit-backdrop-filter:none;border:0;box-shadow:none}
§.top .logo{padding:0}
§.links a{font-size:14px;color:var(--dim);text-decoration:none;padding:6px 2px;border-bottom:2px solid transparent;transition:color .15s,border-color .15s}
§.links a:hover{color:var(--ink);border-bottom-color:var(--acc)}

/* search box */
§.sbox input{border-radius:999px;border:1px solid var(--line);background:var(--card);color:var(--ink);box-shadow:var(--shadow);transition:border-color .18s,box-shadow .18s}
§.sbox input:hover{border-color:color-mix(in srgb,var(--acc) 45%,var(--line))}
§.sbox input:focus{outline:none;border-color:var(--acc);box-shadow:0 0 0 4px var(--glow),var(--shadow)}
§.sbox button{border-radius:999px}

/* results */
§.wrap{max-width:1120px}
§.layout{gap:44px}
§.r{position:relative;padding:18px 22px 18px 24px;margin:0 0 12px;border:1px solid var(--line);border-radius:var(--rad);background:var(--card);box-shadow:none;transition:border-color .16s,box-shadow .16s,transform .16s;overflow:hidden}
§.r+.r{border-top:1px solid var(--line)}
§.r::before{content:"";position:absolute;left:0;top:14px;bottom:14px;width:3px;border-radius:0 3px 3px 0;background:var(--acc);opacity:0;transition:opacity .16s}
§.r:hover{border-color:color-mix(in srgb,var(--acc) 38%,var(--line));box-shadow:var(--shadow)}
§.r:hover::before{opacity:1}
§.r .shot{border-radius:12px;border:1px solid var(--line);width:172px;height:108px}
§.site{font-size:14px;margin-bottom:6px}
§.av{border-radius:9px}
§.t{font-size:21px;line-height:1.3;font-weight:600;letter-spacing:-.01em}
§.t:hover{text-decoration:underline}
§.s{font-size:16px;line-height:1.62;opacity:.86}
§.pill{border-radius:999px}
§.dym{padding:12px 18px;border:1px solid var(--line);border-radius:var(--rad);background:var(--card)}
§.vblock{border-radius:var(--rad);background:var(--card);box-shadow:none}
§.fcard{border-radius:14px}
§.pbtn{border-radius:999px;background:var(--card);border:1px solid var(--line);color:var(--ink)}
§.pbtn:hover{border-color:var(--acc)}
§.pbtn.cur{background:var(--acc);border-color:var(--acc);color:var(--acc-ink)}
§mark{background:var(--glow);box-shadow:inset 0 -2px 0 var(--acc);border-radius:3px}
§.chip{border-radius:999px;border:1px solid var(--line);background:var(--card);color:var(--ink);transition:border-color .15s,transform .15s}
§.chip:hover{border-color:var(--acc);transform:translateY(-1px)}
§.prose{border:1px solid var(--line);background:var(--card);backdrop-filter:none;-webkit-backdrop-filter:none;box-shadow:var(--shadow);border-radius:var(--rad)}
§.gc,§.panel{border-radius:var(--rad)}
§.foot{color:var(--dim)}

/* THE HOME PAGE */
§.nx{max-width:1180px;margin:0 auto;padding:0 20px 20px}
§.nx-nav{display:flex;align-items:center;gap:22px;padding:18px 0}
§.nx-nav .logo{font-size:23px}
§.nx-nav nav{margin-left:auto;display:flex;gap:6px;flex-wrap:wrap}
§.nx-nav nav a{color:var(--dim);text-decoration:none;font-size:14.5px;padding:7px 13px;border-radius:999px;transition:color .15s,background .15s}
§.nx-nav nav a:hover{color:var(--ink);background:color-mix(in srgb,var(--card) 80%,transparent)}
§.nx-hero{text-align:center;padding:clamp(28px,8vh,86px) 0 28px}
§.nx-badge{display:inline-flex;align-items:center;gap:9px;margin:0 0 22px;padding:6px 15px;border:1px solid var(--line);border-radius:999px;background:var(--card);color:var(--dim);font-size:13.5px}
§.nx-badge i{width:8px;height:8px;border-radius:50%;background:#3ecf8e;box-shadow:0 0 0 4px rgba(62,207,142,.18)}
§.nx-hero h1{margin:0 auto;max-width:13em;font-size:clamp(40px,7vw,80px);line-height:1.02;letter-spacing:-.05em;font-weight:800}
§.nx-hero h1 em{font-style:normal;background:linear-gradient(120deg,#ffb347,#ff7a45 55%,#ff5e62);-webkit-background-clip:text;background-clip:text;color:transparent}
§.nx-sub{margin:20px auto 30px;max-width:36em;color:var(--dim);font-size:clamp(16px,2vw,20px);line-height:1.55}
§.nx-hero .sbox{max-width:720px;margin:0 auto}
§.nx-hero .sbox input{height:62px;font-size:19px;padding-left:28px;padding-right:140px;box-shadow:0 0 0 1px color-mix(in srgb,var(--acc) 8%,transparent),var(--shadow)}
§.nx-hero .sbox button{top:8px;bottom:8px;right:8px;padding:0 28px;font-size:16px}
§.nx-try{display:flex;gap:8px;flex-wrap:wrap;justify-content:center;align-items:center;margin:20px 0 0;color:var(--dim);font-size:14px}
§.nx-bento{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:14px;margin:34px 0 0}
§.nx-b{--h:35;position:relative;display:flex;flex-direction:column;justify-content:flex-end;gap:5px;min-height:150px;padding:22px 24px;border:1px solid var(--line);border-radius:var(--rad);background:linear-gradient(160deg,color-mix(in srgb,hsl(var(--h) 90% 60%) 9%,var(--card)),var(--card) 62%);color:var(--ink);text-decoration:none;overflow:hidden;transition:transform .2s ease,border-color .2s,box-shadow .2s}
§.nx-b::after{content:"→";position:absolute;right:20px;top:18px;width:34px;height:34px;display:grid;place-items:center;border-radius:50%;border:1px solid var(--line);color:var(--dim);font-size:16px;transition:background .2s,color .2s,border-color .2s,transform .2s}
§.nx-b:hover{transform:translateY(-4px);border-color:color-mix(in srgb,hsl(var(--h) 90% 58%) 55%,var(--line));box-shadow:var(--shadow)}
§.nx-b:hover::after{background:var(--acc);color:var(--acc-ink);border-color:var(--acc);transform:translateX(2px)}
§.nx-b h3{margin:0;font-size:20px;letter-spacing:-.02em}
§.nx-b p{margin:0;color:var(--dim);font-size:14.5px;line-height:1.45;max-width:26em}
§.nx-shots{grid-column:span 3;grid-row:span 2;min-height:320px;--h:210}
§.nx-ask{grid-column:span 3;--h:150}
§.nx-looks{grid-column:span 3;--h:280}
§.nx-live,§.nx-surprise,§.nx-tools,§.nx-compare,§.nx-api,§.nx-quiz{grid-column:span 2}
§.nx-live{--h:20}§.nx-surprise{--h:330}§.nx-tools{--h:60}§.nx-compare{--h:180}§.nx-api{--h:35}§.nx-quiz{--h:250}
§.nx-thumbs{position:absolute;left:18px;right:18px;top:18px;display:grid;grid-template-columns:repeat(2,1fr);gap:10px;max-height:190px;overflow:hidden;mask-image:linear-gradient(#000 55%,transparent);-webkit-mask-image:linear-gradient(#000 55%,transparent)}
§.nx-thumbs img{width:100%;aspect-ratio:16/10;object-fit:cover;object-position:top;border-radius:12px;border:1px solid var(--line);background:var(--bg2)}
§.nx-stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin:34px 0 0;padding:26px 8px;border-top:1px solid var(--line);border-bottom:1px solid var(--line);text-align:center}
§.nx-stats b{display:block;font-size:clamp(28px,4vw,44px);letter-spacing:-.04em;background:linear-gradient(120deg,var(--ink),var(--dim));-webkit-background-clip:text;background-clip:text;color:transparent}
§.nx-stats span{color:var(--dim);font-size:14px}
§.nx-livetag{display:flex;align-items:center;justify-content:center;gap:9px;margin:34px 0 -22px;color:var(--dim);font-size:12.5px;letter-spacing:.09em;text-transform:uppercase}
§.nx-sites{margin:30px 0 0;text-align:center}
§.nx-sites h4{margin:0 0 12px;font-size:12px;letter-spacing:.1em;text-transform:uppercase;color:var(--dim);font-weight:600}
§.nx-sites .chips{display:flex;gap:8px;flex-wrap:wrap;justify-content:center}
/* the results page: tabs as a segmented control, the count line, the side panel, forms of the inner pages */
§.seg2{display:inline-flex;flex-wrap:wrap;gap:4px;padding:4px;border:1px solid var(--line);border-radius:999px;background:var(--card)}
§.seg2 a{padding:8px 18px;border-radius:999px;color:var(--dim);text-decoration:none;font-size:15px;font-weight:500;transition:color .15s,background .15s}
§.seg2 a:hover{color:var(--ink)}
§.seg2 a.on{background:var(--acc);color:var(--acc-ink);font-weight:700}
§.meta{font-size:14px;color:var(--dim);margin:6px 0 16px}
§.kp{border-radius:var(--rad);box-shadow:var(--shadow);border-color:var(--line)}
§.top .sbox input{min-height:46px;font-size:16.5px}
§.phead h1{font-size:clamp(30px,4.5vw,46px);letter-spacing:-.04em;margin:8px 0 6px}
§.phead .psub{color:var(--dim);font-size:18px;max-width:40em}
§.wrap select,§.wrap textarea,§.wrap input[type=text],§.wrap input[type=search],§.wrap input[type=url],§.wrap input[type=number],§.wrap input[type=password],§.wrap input[type=email]{border:1px solid var(--line);background:var(--card);color:var(--ink);border-radius:12px;font:inherit;transition:border-color .15s,box-shadow .15s}
§.wrap select:focus,§.wrap textarea:focus,§.wrap input[type=text]:focus,§.wrap input[type=search]:focus,§.wrap input[type=url]:focus,§.wrap input[type=number]:focus,§.wrap input[type=password]:focus{outline:none;border-color:var(--acc);box-shadow:0 0 0 3px var(--glow)}
§.btn,§.wrap .btn{border-radius:999px}
§.wrap table{border-collapse:collapse}
§.wrap hr{border:0;border-top:1px solid var(--line)}

/* the hero glows, the cards carry a little picture of what is behind them */
§.nx-hero{position:relative;isolation:isolate}
§.nx-hero::before,§.nx-hero::after{content:"";position:absolute;z-index:-1;border-radius:50%;filter:blur(46px);pointer-events:none;animation:nxfloat 14s ease-in-out infinite alternate}
§.nx-hero::before{width:520px;height:300px;left:8%;top:6%;background:radial-gradient(closest-side,rgba(255,179,71,.30),transparent)}
§.nx-hero::after{width:460px;height:280px;right:6%;top:18%;background:radial-gradient(closest-side,rgba(139,92,246,.26),transparent);animation-delay:-6s}
@keyframes nxfloat{from{transform:translate3d(0,0,0) scale(1)}to{transform:translate3d(40px,24px,0) scale(1.12)}}
§.nx-hero .sbox input:focus{box-shadow:0 0 0 4px var(--glow),0 0 48px -8px rgba(255,122,69,.5),var(--shadow)}
§.nx-art{display:flex;flex-wrap:wrap;gap:7px;margin:0 0 auto;padding-right:44px;align-content:flex-start}
§.nx-q{display:inline-block;padding:5px 12px;border:1px solid var(--line);border-radius:999px;background:color-mix(in srgb,var(--bg) 55%,transparent);color:var(--dim);font-size:13px;line-height:1.3}
§.nx-code{display:block;padding:8px 12px;border:1px solid var(--line);border-radius:10px;background:color-mix(in srgb,var(--bg) 60%,transparent);color:var(--ink);font:12.5px/1.4 ui-monospace,Menlo,monospace;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:100%}
§.nx-live-n{display:inline-flex;align-items:center;gap:10px;font-size:15px;color:var(--dim)}
§.nx-live-n b{font-size:34px;letter-spacing:-.04em;color:var(--ink)}
§.nx-pulse{width:10px;height:10px;border-radius:50%;background:#3ecf8e;box-shadow:0 0 0 0 rgba(62,207,142,.6);animation:nxpulse 1.8s infinite}
@keyframes nxpulse{70%{box-shadow:0 0 0 10px rgba(62,207,142,0)}100%{box-shadow:0 0 0 0 rgba(62,207,142,0)}}
§.nx-big{font-size:46px;line-height:1;opacity:.9}
§.nx-b h3{font-size:22px}
@media (prefers-reduced-motion:reduce){§.nx-hero::before,§.nx-hero::after,§.nx-pulse{animation:none}}
@media (max-width:900px){
 §.nx-hero::before,§.nx-hero::after{width:300px;height:200px}
 §.r{padding:14px 16px}§.r .shot{width:96px;height:60px}§.t{font-size:19px}
 §.nx-bento{grid-template-columns:repeat(2,minmax(0,1fr))}
 §.nx-shots{grid-column:span 2;grid-row:auto;min-height:260px}
 §.nx-ask,§.nx-looks,§.nx-live,§.nx-surprise,§.nx-tools,§.nx-compare,§.nx-api,§.nx-quiz{grid-column:span 1}
 §.nx-b{min-height:130px;padding:18px}
 §.nx-hero .sbox input{height:56px;font-size:17px;padding-right:120px}
}
@media (max-width:520px){§.nx-nav nav a{padding:6px 9px;font-size:13.5px}§.nx-ask,§.nx-looks{grid-column:span 2}}
@media (prefers-reduced-motion:reduce){§.nx-b,§.chip,§.r{transition:none}§.nx-b:hover,§.chip:hover{transform:none}}

/* polish: keyboard focus, selection, results fade in, calmer text */
§html{scroll-behavior:smooth;-webkit-text-size-adjust:100%}
§a:focus-visible,§button:focus-visible,§.chip:focus-visible,§.pbtn:focus-visible{outline:2px solid var(--acc);outline-offset:3px;border-radius:8px}
§::selection{background:var(--glow)}
§.r{animation:rin .35s ease both}
§.r:nth-child(2){animation-delay:.03s}§.r:nth-child(3){animation-delay:.06s}§.r:nth-child(4){animation-delay:.09s}§.r:nth-child(5){animation-delay:.12s}
@keyframes rin{from{opacity:0;transform:translateY(6px)}to{opacity:1;transform:none}}
§.t{text-wrap:balance}
§.s{text-wrap:pretty}
§.site{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
§.nx-b:active,§.chip:active{transform:scale(.98)}
§.nx-hero .sbox button:hover{filter:brightness(1.08)}
@media (max-width:520px){§.nx-hero h1{font-size:38px}§.seg2 a{padding:7px 12px;font-size:14px}}
@media (prefers-reduced-motion:reduce){§.r{animation:none}§html{scroll-behavior:auto}}

/* BIG: a glowing page background, a huge hero, taller cards, results with real presence */
§body{background-image:radial-gradient(1100px 620px at 12% -8%,rgba(255,150,70,.16),transparent 60%),radial-gradient(900px 560px at 92% 4%,rgba(139,92,246,.15),transparent 60%),radial-gradient(800px 500px at 50% 112%,rgba(62,207,142,.10),transparent 60%);background-attachment:fixed}
§.nx{max-width:1280px}
§.nx-hero{padding:clamp(48px,13vh,140px) 0 44px}
§.nx-hero h1{font-size:clamp(46px,9vw,118px);max-width:11em;line-height:.98;letter-spacing:-.06em}
§.nx-sub{font-size:clamp(18px,2.4vw,24px);max-width:34em}
§.nx-hero .sbox{max-width:860px}
§.nx-hero .sbox input{height:76px;font-size:22px;padding-left:34px;padding-right:170px;border-width:2px}
§.nx-hero .sbox button{top:10px;bottom:10px;right:10px;padding:0 36px;font-size:18px}
§.nx-badge{font-size:14.5px;padding:8px 18px}
§.nx-bento{gap:18px;margin-top:56px}
§.nx-b{min-height:210px;padding:30px;border-radius:26px}
§.nx-b h3{font-size:28px;letter-spacing:-.03em}
§.nx-b p{font-size:16px}
§.nx-shots{min-height:440px}
§.nx-ask,§.nx-looks{min-height:260px}
§.nx-b:hover{transform:translateY(-8px) scale(1.012);box-shadow:0 30px 70px -28px hsl(var(--h) 90% 55%/.55),var(--shadow)}
§.nx-b::after{width:42px;height:42px;font-size:19px;right:24px;top:22px}
§.nx-thumbs{left:24px;right:24px;top:24px;gap:14px;max-height:270px}
§.nx-live-n b{font-size:56px}
§.nx-big{font-size:72px}
§.nx-q{font-size:15px;padding:7px 15px}
§.nx-code{font-size:14px;padding:11px 15px}
§.nx-stats{margin-top:56px;padding:46px 8px;gap:22px}
§.nx-stats b{font-size:clamp(40px,6vw,76px);letter-spacing:-.05em}
§.nx-stats span{font-size:16px}
§.nx-sites h4{font-size:13px}
§.chip{font-size:15px;padding:8px 16px}
/* results */
§.wrap{max-width:1240px}
§.r{padding:26px 30px 26px 32px;margin-bottom:18px;border-radius:22px}
§.r:hover{transform:translateY(-3px);box-shadow:0 24px 60px -30px rgba(0,0,0,.55),var(--shadow)}
§.t{font-size:26px;line-height:1.25}
§.s{font-size:17px;line-height:1.65}
§.r .shot{width:240px;height:150px;border-radius:16px}
§.seg2{padding:6px;position:sticky;top:76px;z-index:20;backdrop-filter:blur(14px);-webkit-backdrop-filter:blur(14px)}
§.seg2 a{padding:10px 24px;font-size:16px}
§.top .sbox input{min-height:54px;font-size:18px}
§.kp{padding:8px}
§.phead h1{font-size:clamp(38px,6vw,72px)}
@media (max-width:900px){
 §.nx-hero h1{font-size:clamp(40px,12vw,64px)}
 §.nx-hero .sbox input{height:62px;font-size:18px;padding-right:130px}
 §.nx-b{min-height:150px;padding:22px;border-radius:22px}
 §.nx-b h3{font-size:22px}
 §.nx-shots{min-height:320px}
 §.r{padding:16px 18px}§.t{font-size:20px}§.r .shot{width:104px;height:68px}
 §.seg2{top:64px}
}
@media (prefers-reduced-motion:reduce){§.nx-b:hover,§.r:hover{transform:none}}

/* DISABLED Slab look (broke the page)
§{--slab:#111;--hard:4px 4px 0 var(--slab)}
§body{background-image:none;background-attachment:scroll;font-feature-settings:"ss01","cv11"}
§.nx-hero::before,§.nx-hero::after{display:none}
§.nx-hero{text-align:left;padding:clamp(40px,10vh,110px) 0 36px;border-bottom:3px solid var(--ink);margin-bottom:0}
§.nx-badge{border:2px solid var(--ink);border-radius:0;background:var(--acc);color:var(--acc-ink);font:700 12.5px/1 ui-monospace,Menlo,monospace;letter-spacing:.08em;text-transform:uppercase;padding:8px 12px}
§.nx-badge i{border-radius:0;box-shadow:none;background:var(--acc-ink)}
§.nx-hero h1{margin:0;max-width:9em;font-size:clamp(52px,10.5vw,150px);line-height:.88;letter-spacing:-.07em;font-weight:900;text-transform:uppercase}
§.nx-hero h1 em{background:var(--acc);color:var(--acc-ink);-webkit-text-fill-color:var(--acc-ink);padding:0 .08em;box-decoration-break:clone;-webkit-box-decoration-break:clone}
§.nx-sub{margin:26px 0 30px;max-width:30em;font:500 17px/1.55 ui-monospace,Menlo,monospace;color:var(--ink)}
§.nx-hero .sbox{margin:0;max-width:none;border:3px solid var(--ink);background:var(--card);box-shadow:8px 8px 0 var(--ink)}
§.nx-hero .sbox input{height:72px;border:0;border-radius:0;background:transparent;box-shadow:none;font:600 22px ui-monospace,Menlo,monospace;padding-left:24px;padding-right:190px}
§.nx-hero .sbox input:focus{box-shadow:none;border:0}
§.nx-hero .sbox button{top:0;bottom:0;right:0;border-radius:0;border:0;border-left:3px solid var(--ink);background:var(--acc);color:var(--acc-ink);font:800 17px ui-monospace,Menlo,monospace;text-transform:uppercase;letter-spacing:.06em;padding:0 34px}
§.nx-hero .sbox button:hover{filter:none;background:var(--ink);color:var(--bg)}
§.nx-try{justify-content:flex-start;font:600 12.5px ui-monospace,Menlo,monospace;text-transform:uppercase;letter-spacing:.08em}
§.chip,§.nx-q,§.nx-code{border-radius:0;border:2px solid var(--ink);background:var(--card);color:var(--ink);font-family:ui-monospace,Menlo,monospace}
§.chip:hover{background:var(--acc);color:var(--acc-ink);transform:translate(-2px,-2px);box-shadow:3px 3px 0 var(--ink)}
§.nx-nav{border-bottom:3px solid var(--ink);padding:14px 0}
§.nx-nav .logo{font-weight:900;letter-spacing:-.05em;text-transform:uppercase}
§.nx-nav nav{gap:0}
§.nx-nav nav a{border-radius:0;color:var(--ink);font:700 12.5px ui-monospace,Menlo,monospace;text-transform:uppercase;letter-spacing:.06em;border:2px solid transparent;padding:8px 12px}
§.nx-nav nav a:hover{background:var(--acc);color:var(--acc-ink);border-color:var(--ink)}
/* the cards: a hard-edged grid with numbers */
§.nx-bento{counter-reset:nx;gap:0;margin:0;border-left:3px solid var(--ink)}
§.nx-b{counter-increment:nx;border-radius:0;border:0;border-right:3px solid var(--ink);border-bottom:3px solid var(--ink);background:var(--card);min-height:230px;padding:24px 26px;transition:background .12s,color .12s}
§.nx-b::before{content:"0" counter(nx);position:absolute;left:26px;top:20px;font:800 13px ui-monospace,Menlo,monospace;letter-spacing:.1em;color:var(--dim)}
§.nx-b::after{border-radius:0;border:2px solid var(--ink);color:var(--ink);width:40px;height:40px}
§.nx-b h3{font-size:30px;font-weight:900;letter-spacing:-.04em;text-transform:uppercase}
§.nx-b p{color:var(--ink);opacity:.75;font-size:15.5px}
§.nx-b:hover{transform:none;box-shadow:none;background:var(--acc);color:var(--acc-ink);border-color:var(--ink)}
§.nx-b:hover p,§.nx-b:hover::before{color:var(--acc-ink);opacity:1}
§.nx-b:hover::after{background:var(--ink);color:var(--bg);border-color:var(--ink);transform:none}
§.nx-b:hover .nx-q,§.nx-b:hover .nx-code{background:var(--bg);color:var(--ink)}
§.nx-thumbs img{border-radius:0;border:2px solid var(--ink)}
§.nx-live-n b{font:900 64px ui-monospace,Menlo,monospace;letter-spacing:-.06em}
§.nx-livetag{justify-content:flex-start;margin:26px 0 -10px;font:700 12px ui-monospace,Menlo,monospace}
§.nx-pulse{border-radius:0}
§.nx-stats{margin:0;border:0;border-bottom:3px solid var(--ink);padding:0;gap:0;text-align:left;grid-template-columns:repeat(auto-fit,minmax(200px,1fr))}
§.nx-stats div{padding:26px;border-right:3px solid var(--ink)}
§.nx-stats div:first-child{border-left:3px solid var(--ink)}
§.nx-stats b{font:900 clamp(44px,7vw,92px)/1 ui-monospace,Menlo,monospace;letter-spacing:-.07em;background:none;color:var(--ink);-webkit-text-fill-color:var(--ink)}
§.nx-stats span{font:700 12px ui-monospace,Menlo,monospace;text-transform:uppercase;letter-spacing:.1em;color:var(--dim)}
§.nx-sites{text-align:left}
§.nx-sites .chips{justify-content:flex-start}
/* results: numbered rows with a hard shadow */
§.layout{counter-reset:res}
§.r{counter-increment:res;border:3px solid var(--ink);border-radius:0;background:var(--card);box-shadow:var(--hard);padding:22px 26px 22px 70px;margin-bottom:22px;animation:none;transition:transform .1s,box-shadow .1s}
§.r::before{content:counter(res,decimal-leading-zero);position:absolute;left:0;top:0;bottom:0;width:48px;opacity:1;border-radius:0;background:var(--ink);color:var(--bg);font:800 14px ui-monospace,Menlo,monospace;display:grid;place-items:start center;padding-top:24px}
§.r:hover{transform:translate(-3px,-3px);box-shadow:7px 7px 0 var(--acc);border-color:var(--ink)}
§.r .shot,§.av{border-radius:0;border:2px solid var(--ink)}
§.t{font-weight:900;font-size:25px;letter-spacing:-.03em}
§.t:hover{text-decoration:none;background:var(--acc);color:var(--acc-ink)}
§.site{font:600 12.5px ui-monospace,Menlo,monospace;text-transform:uppercase;letter-spacing:.04em}
§.s{opacity:1;font-size:16px}
§.seg2{border:3px solid var(--ink);border-radius:0;background:var(--card);padding:0;gap:0;box-shadow:var(--hard)}
§.seg2 a{border-radius:0;font:700 13px ui-monospace,Menlo,monospace;text-transform:uppercase;letter-spacing:.06em;border-right:2px solid var(--ink);padding:12px 20px}
§.seg2 a:last-child{border-right:0}
§.seg2 a.on{background:var(--acc);color:var(--acc-ink)}
§.top{background:var(--bg);backdrop-filter:none;-webkit-backdrop-filter:none;border-bottom:3px solid var(--ink)}
§.sbox input{border-radius:0;border:3px solid var(--ink);box-shadow:var(--hard)}
§.sbox input:focus{box-shadow:var(--hard);border-color:var(--ink);background:color-mix(in srgb,var(--acc) 14%,var(--card))}
§.sbox button,§.btn,§.wrap .btn,§.pbtn,§.pill,§mark{border-radius:0}
§.pbtn{border:2px solid var(--ink);font:700 13px ui-monospace,Menlo,monospace}
§mark{background:var(--acc);color:var(--acc-ink);box-shadow:none}
§.kp,§.dym,§.vblock,§.prose,§.fcard,§.gc,§.panel{border:3px solid var(--ink);border-radius:0;box-shadow:var(--hard)}
§.phead h1{font-weight:900;text-transform:uppercase;letter-spacing:-.06em}
§.wrap select,§.wrap textarea,§.wrap input[type=text],§.wrap input[type=search],§.wrap input[type=url],§.wrap input[type=number],§.wrap input[type=password],§.wrap input[type=email]{border:2px solid var(--ink);border-radius:0}
@media (max-width:900px){
 §.nx-hero h1{font-size:clamp(44px,14vw,84px)}
 §.nx-hero .sbox input{height:60px;font-size:17px;padding-right:120px}
 §.nx-hero .sbox button{padding:0 18px;font-size:14px}
 §.nx-bento{border-left:0}
 §.nx-b{border-left:3px solid var(--ink);min-height:170px}
 §.r{padding:16px 16px 16px 52px}§.r::before{width:36px}
 §.nx-stats div{border-left:3px solid var(--ink)}
}
*/

/* RESULTS PAGE, clean version (comes last and wins): one calm column of rows, the preview on the right, a quiet side column */
§.wrap{max-width:1100px;margin:0 auto;padding:8px 20px 40px}
§.layout{display:grid;grid-template-columns:minmax(0,1fr) 320px;gap:44px;align-items:start;justify-content:stretch}
§.seg2{position:static;backdrop-filter:none;-webkit-backdrop-filter:none;padding:4px;margin:6px 0 4px;border-radius:999px}
§.seg2 a{padding:8px 18px;font-size:15px}
§.meta{margin:10px 2px 18px;font-size:14px}
§.r{display:flow-root;position:relative;margin:0 0 6px;padding:18px 18px 18px 20px;border:1px solid transparent;border-radius:16px;background:transparent;box-shadow:none;animation:none;transition:background .12s,border-color .12s}
§.r+.r{border-top:1px solid transparent}
§.r::before{display:none}
§.r:hover{transform:none;background:var(--card);border-color:var(--line);box-shadow:none}
§.r .shot{float:right;width:150px;height:94px;margin:2px 0 8px 18px;border-radius:10px;border:1px solid var(--line);object-fit:cover}
§.site{display:flex;align-items:center;gap:8px;margin:0 0 4px;font-size:13.5px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
§.site b{font-weight:600;color:var(--ink)}
§.site i{font-style:normal;opacity:.7;overflow:hidden;text-overflow:ellipsis}
§.t{font-size:20px;line-height:1.3;font-weight:600;letter-spacing:-.01em;color:var(--link)}
§.t:hover{text-decoration:underline}
§.s{margin:6px 0 0;font-size:15.5px;line-height:1.6;opacity:.85}
@media (max-width:900px){
 §.layout{display:flex;flex-direction:column;gap:16px}
 §.r{padding:14px 4px}
 §.r .shot{width:96px;height:60px;margin-left:12px}
 §.t{font-size:18px}
}

/* UNIVERSE: always dark, deep-space colours, nebula clouds, two layers of stars that twinkle and drift, glass cards, glowing accents */
§{--bg:#05060f;--bg2:#0a0c1c;--ink:#e9ecff;--dim:#8f98c4;--card:rgba(18,20,46,.62);--line:rgba(140,150,255,.16);--acc:#8b7bff;--acc-ink:#07081a;--glow:rgba(139,123,255,.30);--link:#9fb4ff;--shadow:0 12px 40px -18px rgba(90,80,255,.45);color-scheme:dark}
§body{background-color:#05060f;background-image:radial-gradient(1000px 640px at 14% -6%,rgba(120,70,255,.28),transparent 62%),radial-gradient(900px 600px at 92% 8%,rgba(0,170,255,.20),transparent 62%),radial-gradient(1000px 640px at 55% 112%,rgba(255,70,170,.18),transparent 62%);background-attachment:fixed}
§body::before,§body::after{content:"";position:fixed;inset:-50% 0 0 -50%;width:200%;height:200%;z-index:-1;pointer-events:none}
§body::before{background-image:radial-gradient(1.4px 1.4px at 20px 30px,#fff,transparent),radial-gradient(1px 1px at 90px 140px,#cfd8ff,transparent),radial-gradient(1.6px 1.6px at 160px 70px,#fff,transparent),radial-gradient(1px 1px at 230px 190px,#ffd9f5,transparent),radial-gradient(1.2px 1.2px at 300px 110px,#fff,transparent),radial-gradient(1px 1px at 60px 260px,#cfe8ff,transparent);background-size:340px 300px;opacity:.75;animation:uvtw 6s ease-in-out infinite alternate}
§body::after{background-image:radial-gradient(1px 1px at 40px 60px,#fff,transparent),radial-gradient(1.8px 1.8px at 200px 20px,#fff,transparent),radial-gradient(1px 1px at 120px 210px,#b9c6ff,transparent),radial-gradient(1.3px 1.3px at 270px 250px,#fff,transparent);background-size:520px 420px;opacity:.55;animation:uvtw 9s ease-in-out -3s infinite alternate,uvdrift 240s linear infinite}
@keyframes uvtw{from{opacity:.35}to{opacity:.9}}
@keyframes uvdrift{from{transform:translate3d(0,0,0)}to{transform:translate3d(-520px,-420px,0)}}
§.top{background:rgba(5,6,15,.72)}
§.r:hover,§.fx-card,§.fx-panel,§.kp,§.dym,§.vblock,§.prose,§.gc,§.panel,§.fcard,§.nx-b{backdrop-filter:blur(10px);-webkit-backdrop-filter:blur(10px)}
§.fx-hero h1 span{background:linear-gradient(110deg,#8b7bff,#4cc9ff 55%,#ff7ad9);-webkit-background-clip:text;background-clip:text;color:transparent}
§.fx-card:hover,§.r:hover{border-color:rgba(139,123,255,.55);box-shadow:0 0 34px -10px rgba(139,123,255,.55)}
§.fx-nums div{background:rgba(5,6,15,.55)}
§.fx-nums b{text-shadow:0 0 22px rgba(139,123,255,.55)}
§.sbox input{background:rgba(14,16,40,.78);border-color:rgba(140,150,255,.28)}
§.sbox input:focus{box-shadow:0 0 0 4px var(--glow),0 0 54px -6px rgba(139,123,255,.65)}
§.seg2{background:rgba(14,16,40,.65)}
§.logo{text-shadow:0 0 24px rgba(139,123,255,.6)}
@media (prefers-reduced-motion:reduce){§body::before,§body::after{animation:none}}

/* UNIVERSE, calmer and more real: near-black, a faint Milky Way band, a distant planet's glow, many tiny white stars, no neon */
§{--bg:#02030a;--bg2:#070914;--ink:#eceff8;--dim:#8d94ad;--card:rgba(10,13,26,.66);--line:rgba(190,205,255,.12);--acc:#e8ecff;--acc-ink:#05060f;--glow:rgba(190,205,255,.22);--link:#a9c1ff;--shadow:0 14px 40px -22px rgba(0,0,0,.9)}
§body{background-color:#02030a;background-image:linear-gradient(115deg,transparent 30%,rgba(150,165,230,.07) 44%,rgba(210,200,255,.11) 50%,rgba(150,165,230,.07) 56%,transparent 70%),radial-gradient(520px 520px at 88% 108%,rgba(255,170,90,.20),rgba(255,120,60,.07) 45%,transparent 70%),radial-gradient(900px 500px at 8% -10%,rgba(60,90,200,.14),transparent 65%);background-attachment:fixed}
§body::before{background-image:radial-gradient(1px 1px at 20px 30px,#fff,transparent),radial-gradient(.8px .8px at 90px 140px,#dfe6ff,transparent),radial-gradient(1.2px 1.2px at 160px 70px,#fff,transparent),radial-gradient(.8px .8px at 230px 190px,#fff0e0,transparent),radial-gradient(1px 1px at 300px 110px,#fff,transparent),radial-gradient(.8px .8px at 60px 260px,#dfe6ff,transparent),radial-gradient(.7px .7px at 130px 20px,#fff,transparent),radial-gradient(.7px .7px at 270px 240px,#fff,transparent);background-size:310px 290px;opacity:.7;animation:uvtw 8s ease-in-out infinite alternate}
§body::after{background-image:radial-gradient(.8px .8px at 40px 60px,#fff,transparent),radial-gradient(1.5px 1.5px at 200px 20px,#fff,transparent),radial-gradient(.8px .8px at 120px 210px,#cfd9ff,transparent),radial-gradient(1px 1px at 270px 250px,#fff,transparent),radial-gradient(.7px .7px at 350px 150px,#fff,transparent);background-size:470px 380px;opacity:.5}
§.top{background:rgba(2,3,10,.78)}
§.fx-hero h1 span{background:none;color:var(--ink);-webkit-text-fill-color:var(--ink);font-style:italic;font-weight:300;letter-spacing:-.03em}
§.fx-nums b,§.logo{text-shadow:none}
§.fx-card:hover,§.r:hover{border-color:rgba(200,215,255,.35);box-shadow:none}
§.fx-nums div{background:rgba(2,3,10,.5)}
§.sbox input{background:rgba(8,10,22,.8);border-color:rgba(190,205,255,.2)}
§.sbox input:focus{box-shadow:0 0 0 3px rgba(190,205,255,.18)}
§.seg2{background:rgba(8,10,22,.7)}
§.seg2 a.on,§.pbtn.cur{background:#e8ecff;color:#05060f}
§mark{background:rgba(255,200,120,.22);box-shadow:inset 0 -2px 0 #ffc878}

/* UNIVERSE 3: a lit planet with a thin atmosphere and a small moon, shooting stars, a few bright stars */
html::before{content:"";position:fixed;z-index:-1;pointer-events:none;right:-14vmin;bottom:-22vmin;width:62vmin;height:62vmin;border-radius:50%;background:radial-gradient(circle at 28% 30%,#f4c58d 0%,#d98b4f 22%,#a8552f 48%,#4a1f17 74%,#12070a 100%);box-shadow:inset -7vmin -5vmin 9vmin rgba(0,0,0,.88),inset 1vmin 1vmin 2vmin rgba(255,226,180,.35),0 0 3vmin rgba(255,150,80,.25),0 0 12vmin rgba(255,120,60,.14);opacity:.9}
html::after{content:"";position:fixed;z-index:-1;pointer-events:none;left:7vw;top:62vh;width:9vmin;height:9vmin;border-radius:50%;background:radial-gradient(circle at 30% 30%,#f3f3f0,#a9a9a6 45%,#44464c 78%,#15161a 100%);box-shadow:inset -2.2vmin -1.6vmin 3vmin rgba(0,0,0,.85);opacity:.85}
§.shoot{position:fixed;z-index:-1;pointer-events:none;top:12vh;left:-10vw;width:150px;height:2px;background:linear-gradient(90deg,transparent,#fff);border-radius:2px;opacity:0;transform:rotate(18deg);animation:uvshoot 11s linear infinite}
§.shoot.b{top:34vh;animation-delay:5.5s;animation-duration:17s;width:110px}
@keyframes uvshoot{0%{opacity:0;transform:translate3d(0,0,0) rotate(18deg)}2%{opacity:1}9%{opacity:0;transform:translate3d(60vw,20vw,0) rotate(18deg)}100%{opacity:0;transform:translate3d(60vw,20vw,0) rotate(18deg)}}
§body::before{background-image:radial-gradient(1px 1px at 20px 30px,#fff,transparent),radial-gradient(.8px .8px at 90px 140px,#dfe6ff,transparent),radial-gradient(2px 2px at 160px 70px,#fff,transparent),radial-gradient(.8px .8px at 230px 190px,#fff0e0,transparent),radial-gradient(1px 1px at 300px 110px,#fff,transparent),radial-gradient(2.4px 2.4px at 60px 260px,#cfe0ff,transparent),radial-gradient(.7px .7px at 130px 20px,#fff,transparent),radial-gradient(.7px .7px at 270px 240px,#fff,transparent),radial-gradient(2.2px 2.2px at 340px 230px,#ffe9c8,transparent)}
/* the suggestion list under the search box: dark glass, rounded, one highlighted row */
html body .sbox .sugg{position:absolute;left:0;right:0;top:calc(100% + 8px);z-index:60;margin:0;padding:8px;list-style:none;border:0;border-radius:22px;background:rgba(10,13,32,.96);backdrop-filter:blur(16px);-webkit-backdrop-filter:blur(16px);box-shadow:0 24px 60px -16px #000;text-align:left}
html body .sbox .sugg li{padding:11px 16px;border-radius:14px;color:#d6dbf5;font-size:16px;cursor:pointer;list-style:none}
html body .sbox .sugg li:hover,html body .sbox .sugg li.on{background:rgba(80,95,190,.4);color:#fff}
html body .sbox .sugg[hidden]{display:none}
/* SEARCH PAGE: readable glass cards, planet and moon dimmed behind the text */
html:has(.layout)::before{opacity:.35}html:has(.layout)::after{opacity:.3}
§.layout{gap:28px;grid-template-columns:minmax(0,1fr) 340px}
§.wrap{max-width:1180px;padding-top:14px}
§.r{margin:0 0 14px;padding:20px 22px;background:rgba(12,15,32,.82);border:1px solid rgba(190,205,255,.14);border-radius:18px;box-shadow:0 10px 30px -18px #000}
§.r+.r{border-top:1px solid rgba(190,205,255,.14)}
§.r:hover{background:rgba(18,22,46,.92);border-color:rgba(190,205,255,.38)}
§.r .shot{width:168px;height:105px;border-radius:12px;border:1px solid rgba(190,205,255,.18)}
§.site{font-size:13.5px;margin-bottom:6px}
§.t{font-size:22px;font-weight:650;color:#b9ccff;line-height:1.28}
§.t:hover{color:#fff;text-decoration:underline}
§.s{font-size:15.5px;line-height:1.62;opacity:.92;color:#d6dbee}
§.meta{margin:12px 2px 16px}
§.seg2{margin:4px 0 0}
§.kp,§.dym,§.vblock{background:rgba(12,15,32,.82);border:1px solid rgba(190,205,255,.14);border-radius:18px}
/* NO LINES: every light border and divider is gone, cards are told apart by their fill only */
§{--line:transparent}
§.r,§.r+.r,§.r:hover,§.kp,§.dym,§.vblock,§.fcard,§.prose,§.gc,§.panel,§.card,§.fx-card,§.fx-panel,§.fx-nums div,§.nx-b,§.chip,§.pbtn,§.seg2,§.sbox input,§.sbox input:hover,§.sbox input:focus,§.top,§.r .shot,§.nx-thumbs img,§.nx-q,§.nx-code,§.fx-ico,§.nx-stats,§.nx-badge,§.foot,§.fcols,§.fbase,§.wrap select,§.wrap textarea,§.wrap input[type=text],§.wrap input[type=search],§.wrap input[type=url],§.wrap input[type=number],§.wrap input[type=password],§.wrap input[type=email],§.wrap table,§.wrap th,§.wrap td{border-color:transparent !important;border-top-color:transparent !important;border-bottom-color:transparent !important}
§hr,§.wrap hr{border:0 !important;height:0}
§.top{box-shadow:none}
@media (max-width:700px){§.r{padding:14px 14px}§.r .shot{width:96px;height:60px}§.t{font-size:19px}}
@media (max-width:700px){html::before{width:80vmin;height:80vmin;right:-30vmin;bottom:-34vmin}html::after{display:none}}
@media (prefers-reduced-motion:reduce){§.shoot{display:none}}
`
