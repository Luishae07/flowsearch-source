package main

import "strings"

// The styles of NOVA (nova.go). § becomes "html body " so the rules win over the older styles.
var novaCSS = strings.ReplaceAll(novaRaw, "§", "html body ") + leoCSS

const novaRaw = `
/* ---------- tokens: light by default, dark by system or by the theme button ---------- */
:root{--nv-bg:#f6f7fb;--nv-surface:#ffffff;--nv-surface2:#eef0f7;--nv-line:rgba(30,40,80,.10);--nv-ink:#151a2c;--nv-dim:#5d6683;--nv-acc:#4f46e5;--nv-acc2:#7c3aed;--nv-acc-ink:#ffffff;--nv-link:#3b3fd8;--nv-visited:#7a3fb0;--nv-shadow:0 1px 2px rgba(20,30,70,.06),0 10px 30px -14px rgba(20,30,70,.18);--nv-ring:rgba(79,70,229,.28);--nv-hi:rgba(255,206,86,.45);--nv-green:#16a34a;--nv-r:18px}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){--nv-bg:#0d0f18;--nv-surface:#151826;--nv-surface2:#1d2133;--nv-line:rgba(160,175,255,.13);--nv-ink:#eceffa;--nv-dim:#9ba3c2;--nv-acc:#8b8dfb;--nv-acc2:#b18cff;--nv-acc-ink:#0d0f18;--nv-link:#a9b4ff;--nv-visited:#cfa9ff;--nv-shadow:0 1px 2px rgba(0,0,0,.4),0 12px 34px -14px rgba(0,0,0,.65);--nv-ring:rgba(139,141,251,.35);--nv-hi:rgba(255,206,86,.28);--nv-green:#4ade80}}
:root[data-theme=dark]{--nv-bg:#0d0f18;--nv-surface:#151826;--nv-surface2:#1d2133;--nv-line:rgba(160,175,255,.13);--nv-ink:#eceffa;--nv-dim:#9ba3c2;--nv-acc:#8b8dfb;--nv-acc2:#b18cff;--nv-acc-ink:#0d0f18;--nv-link:#a9b4ff;--nv-visited:#cfa9ff;--nv-shadow:0 1px 2px rgba(0,0,0,.4),0 12px 34px -14px rgba(0,0,0,.65);--nv-ring:rgba(139,141,251,.35);--nv-hi:rgba(255,206,86,.28);--nv-green:#4ade80}
:root[data-theme=light]{--nv-bg:#f6f7fb;--nv-surface:#ffffff;--nv-surface2:#eef0f7;--nv-line:rgba(30,40,80,.10);--nv-ink:#151a2c;--nv-dim:#5d6683;--nv-acc:#4f46e5;--nv-acc2:#7c3aed;--nv-acc-ink:#ffffff;--nv-link:#3b3fd8;--nv-visited:#7a3fb0;--nv-shadow:0 1px 2px rgba(20,30,70,.06),0 10px 30px -14px rgba(20,30,70,.18);--nv-ring:rgba(79,70,229,.28);--nv-hi:rgba(255,206,86,.45);--nv-green:#16a34a}

/* ---------- base ---------- */
§{background:var(--nv-bg);color:var(--nv-ink);font-family:Inter,system-ui,-apple-system,"Segoe UI",Roboto,Arial,sans-serif;line-height:1.55;-webkit-font-smoothing:antialiased;margin:0}
§>footer.foot{display:none}
§.nv-app *{box-sizing:border-box}
§.nv-app a{text-decoration:none}
§.nv-app a:focus-visible,§.nv-app button:focus-visible,§.nv-app summary:focus-visible,§.nv-app select:focus-visible{outline:2px solid var(--nv-acc);outline-offset:3px;border-radius:8px}
§.nv-app ::selection{background:var(--nv-ring)}
§.nv-main{max-width:1200px;margin:0 auto;padding:22px 24px 70px}

/* ---------- header ---------- */
§.nv-head{position:sticky;top:0;z-index:40;background:color-mix(in srgb,var(--nv-bg) 82%,transparent);backdrop-filter:blur(16px) saturate(1.5);-webkit-backdrop-filter:blur(16px) saturate(1.5);border-bottom:1px solid var(--nv-line)}
§.nv-homehead{position:static;background:none;border-bottom:0;backdrop-filter:none;-webkit-backdrop-filter:none}
§.nv-bar{max-width:1280px;margin:0 auto;padding:12px 24px;display:flex;align-items:center;gap:22px}
§.nv-sp{flex:1}
§.nv-logo{display:flex;align-items:center;gap:10px;color:var(--nv-ink);font-size:20px;letter-spacing:-.03em;white-space:nowrap}
§.nv-logo span b{font-weight:800}
§.nv-logo span{font-weight:400}
§.nv-logo svg{flex:none}
§.nv-bar .nv-sbox{flex:1;max-width:620px;margin:0}
§.nv-nav{display:flex;align-items:center;gap:2px;margin-left:auto}
§.nv-nav>a,§.nv-more>summary{padding:8px 12px;border-radius:10px;color:var(--nv-dim);font-size:14.5px;cursor:pointer;list-style:none;transition:background .15s,color .15s}
§.nv-nav>a:hover,§.nv-more>summary:hover,§.nv-more[open]>summary{background:var(--nv-surface2);color:var(--nv-ink)}
§.nv-more>summary::-webkit-details-marker{display:none}
§.nv-more>summary::after{content:" ▾";font-size:11px}
§.nv-more{position:relative}
§.nv-more>div{position:absolute;right:0;top:calc(100% + 8px);min-width:220px;padding:8px;border:1px solid var(--nv-line);border-radius:16px;background:var(--nv-surface);box-shadow:var(--nv-shadow);display:flex;flex-direction:column;z-index:50}
§.nv-more>div a{padding:9px 12px;border-radius:10px;color:var(--nv-ink);font-size:14.5px}
§.nv-more>div a:hover{background:var(--nv-surface2)}
§.nv-tools{display:flex;gap:6px}
§.nv-ibtn{height:36px;min-width:36px;padding:0 10px;border:1px solid var(--nv-line);border-radius:10px;background:var(--nv-surface);color:var(--nv-dim);font:600 13px ui-monospace,Menlo,monospace;cursor:pointer}
§.nv-ibtn:hover{color:var(--nv-ink);background:var(--nv-surface2)}

/* ---------- the search box ---------- */
§.nv-sbox{position:relative;display:block}
§.nv-sbox .nv-sico{position:absolute;left:18px;top:50%;transform:translateY(-52%);font-size:20px;color:var(--nv-dim);pointer-events:none;z-index:2}
§.nv-sbox input[name=q]{width:100%;height:46px;padding:0 100px 0 46px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface);color:var(--nv-ink);font:inherit;font-size:16.5px;box-shadow:var(--nv-shadow);transition:border-color .15s,box-shadow .15s}
§.nv-sbox input[name=q]::placeholder{color:var(--nv-dim)}
§.nv-sbox input[name=q]:hover{border-color:color-mix(in srgb,var(--nv-acc) 40%,var(--nv-line))}
§.nv-sbox input[name=q]:focus{outline:none;border-color:var(--nv-acc);box-shadow:0 0 0 4px var(--nv-ring),var(--nv-shadow)}
§.nv-sbox button[type=submit]{position:absolute;right:5px;top:5px;bottom:5px;height:auto;padding:0 20px;border:0;border-radius:999px;background:linear-gradient(135deg,var(--nv-acc),var(--nv-acc2));color:#fff;font:inherit;font-weight:650;font-size:15px;cursor:pointer;box-shadow:none;text-shadow:none;transition:filter .15s,transform .15s}
§.nv-sbox button[type=submit]:hover{filter:brightness(1.1)}
§.nv-sbox button[type=submit]:active{transform:scale(.97)}
§.nv-big input[name=q]{height:64px;font-size:19px;padding:0 130px 0 54px;box-shadow:var(--nv-shadow),0 0 0 1px var(--nv-line)}
§.nv-big .nv-sico{left:22px;font-size:23px}
§.nv-big button[type=submit]{top:7px;bottom:7px;right:7px;padding:0 28px;font-size:16.5px}
§.nv-sbox .sugg{position:absolute;left:0;right:0;top:calc(100% + 8px);z-index:60;margin:0;padding:8px;list-style:none;border:1px solid var(--nv-line);border-radius:20px;background:var(--nv-surface);box-shadow:var(--nv-shadow);text-align:left}
§.nv-sbox .sugg li{padding:11px 16px;border-radius:12px;color:var(--nv-ink);font-size:16px;cursor:pointer;list-style:none}
§.nv-sbox .sugg li:hover,§.nv-sbox .sugg li.on{background:var(--nv-surface2)}
§.nv-sbox .sugg[hidden]{display:none}

/* ---------- home ---------- */
§.nv-home{max-width:1120px;margin:0 auto;padding:0 24px 40px}
§.nv-hero{text-align:center;padding:clamp(34px,9vh,96px) 0 26px;position:relative}
§.nv-hero::before{content:"";position:absolute;z-index:-1;left:50%;top:-20px;width:min(900px,92vw);height:420px;transform:translateX(-50%);background:radial-gradient(closest-side,color-mix(in srgb,var(--nv-acc) 18%,transparent),transparent 72%);pointer-events:none}
§.nv-eyebrow{display:inline-flex;align-items:center;gap:9px;margin:0 0 22px;padding:6px 15px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface);color:var(--nv-dim);font-size:13.5px}
§.nv-eyebrow i{width:8px;height:8px;border-radius:50%;background:var(--nv-green);box-shadow:0 0 0 4px color-mix(in srgb,var(--nv-green) 22%,transparent)}
§.nv-hero h1{margin:0 auto;max-width:14em;font-size:clamp(40px,6.6vw,78px);line-height:1.02;letter-spacing:-.05em;font-weight:800;color:var(--nv-ink)}
§.nv-hero h1 em{font-style:normal;background:linear-gradient(120deg,var(--nv-acc),var(--nv-acc2) 55%,#ec4899);-webkit-background-clip:text;background-clip:text;color:transparent}
§.nv-lead{margin:20px auto 28px;max-width:36em;color:var(--nv-dim);font-size:clamp(16px,2vw,19px)}
§.nv-modes{display:inline-flex;flex-wrap:wrap;justify-content:center;gap:4px;margin:0 0 18px;padding:4px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface)}
§.nv-modes button{padding:8px 18px;border:0;border-radius:999px;background:none;color:var(--nv-dim);font:inherit;font-size:14.5px;font-weight:550;cursor:pointer;transition:background .15s,color .15s}
§.nv-modes button:hover{color:var(--nv-ink)}
§.nv-modes button.on{background:var(--nv-ink);color:var(--nv-bg)}
§.nv-hero .nv-sbox{max-width:740px;margin:0 auto}
§.nv-recent{display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin-top:18px}
§.nv-recent:empty{display:none}
§.nv-recent a,§.nv-recent button{padding:6px 14px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface);color:var(--nv-dim);font:inherit;font-size:13.5px;cursor:pointer}
§.nv-recent a:hover,§.nv-recent button:hover{color:var(--nv-ink);border-color:var(--nv-acc)}
§.nv-hint{margin:16px 0 0;color:var(--nv-dim);font-size:13px}
§.nv-hint kbd,§.nv-palin kbd{padding:1px 7px;border:1px solid var(--nv-line);border-bottom-width:2px;border-radius:7px;background:var(--nv-surface);color:var(--nv-ink);font:600 12px ui-monospace,Menlo,monospace}

§.nv-nums{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:16px;margin:30px 0 0}
§.nv-nums div{padding:22px 24px;border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface);box-shadow:var(--nv-shadow)}
§.nv-nums b{display:block;font-size:clamp(30px,4vw,44px);letter-spacing:-.04em;line-height:1.1;color:var(--nv-ink)}
§.nv-nums span{color:var(--nv-dim);font-size:14px}

§.nv-tiles{display:grid;grid-template-columns:repeat(auto-fill,minmax(310px,1fr));gap:16px;margin:30px 0 0}
§.nv-tile{display:block;padding:24px;border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface);color:var(--nv-ink);transition:transform .18s,border-color .18s,box-shadow .18s}
§.nv-tile:hover{transform:translateY(-3px);border-color:var(--nv-acc);box-shadow:var(--nv-shadow)}
§.nv-tico{display:grid;place-items:center;width:44px;height:44px;margin-bottom:14px;border-radius:12px;background:var(--nv-surface2);font-size:22px}
§.nv-tile h3{margin:0 0 4px;font-size:18px;letter-spacing:-.02em;color:var(--nv-ink)}
§.nv-tile p{margin:0;color:var(--nv-dim);font-size:14.5px}

§.nv-forums{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1fr);gap:30px;margin:30px 0 0;padding:40px;border-radius:26px;background:linear-gradient(135deg,color-mix(in srgb,var(--nv-acc) 14%,var(--nv-surface)),var(--nv-surface) 60%);border:1px solid var(--nv-line);box-shadow:var(--nv-shadow)}
§.nv-tag{display:inline-block;padding:4px 12px;border-radius:999px;background:var(--nv-ink);color:var(--nv-bg);font-size:11.5px;font-weight:800;letter-spacing:.1em}
§.nv-fl h2{margin:14px 0 10px;font-size:clamp(28px,3.6vw,42px);line-height:1.08;letter-spacing:-.04em;color:var(--nv-ink)}
§.nv-fl h2 em{font-style:normal;color:var(--nv-acc)}
§.nv-fl>p{margin:0 0 22px;color:var(--nv-dim);max-width:34em}
§.nv-fform{display:flex;gap:8px;max-width:520px}
§.nv-fform input{flex:1;min-width:0;height:50px;padding:0 20px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-bg);color:var(--nv-ink);font:inherit;font-size:16px}
§.nv-fform input:focus{outline:none;border-color:var(--nv-acc);box-shadow:0 0 0 4px var(--nv-ring)}
§.nv-fform button{height:50px;padding:0 24px;border:0;border-radius:999px;background:var(--nv-ink);color:var(--nv-bg);font:inherit;font-weight:700;cursor:pointer}
§.nv-fstats{margin:16px 0 0;color:var(--nv-dim);font-size:14px}
§.nv-fstats b{color:var(--nv-ink)}
§.nv-fr{display:flex;flex-direction:column;gap:10px}
§.nv-fr h4{margin:0 0 4px;font-size:12px;letter-spacing:.09em;text-transform:uppercase;color:var(--nv-dim)}
§.nv-fpost{display:block;padding:14px 16px;border:1px solid var(--nv-line);border-radius:14px;background:var(--nv-surface);color:var(--nv-ink);transition:border-color .15s}
§.nv-fpost:hover{border-color:var(--nv-acc)}
§.nv-fpost small{display:block;color:var(--nv-acc);font-weight:600;font-size:12.5px;margin-bottom:3px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
§.nv-fpost span{display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;font-size:15px;line-height:1.4}

§.nv-sur{display:flex;align-items:center;justify-content:space-between;gap:24px;flex-wrap:wrap;margin:30px 0 0;padding:28px 32px;border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface)}
§.nv-sur h2{margin:0 0 2px;font-size:22px;letter-spacing:-.03em;color:var(--nv-ink)}
§.nv-sur p{margin:0;color:var(--nv-dim)}
§.nv-sur form{display:flex;gap:10px;flex-wrap:wrap;flex:1;justify-content:flex-end}
§.nv-sur select,§.nv-sur input{height:48px;min-width:0;padding:0 18px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-bg);color:var(--nv-ink);font:inherit;font-size:15.5px}
§.nv-sur select{flex:0 1 280px;cursor:pointer}
§.nv-sur input{flex:0 1 240px}
§.nv-sur input[hidden]{display:none}
§.nv-sur button{height:48px;padding:0 26px;border:0;border-radius:999px;background:linear-gradient(135deg,var(--nv-acc),var(--nv-acc2));color:#fff;font:inherit;font-weight:700;cursor:pointer}

§.nv-pop{margin:34px 0 0;text-align:center}
§.nv-pop h4{margin:0 0 14px;font-size:12px;letter-spacing:.09em;text-transform:uppercase;color:var(--nv-dim)}
§.nv-pop div{display:flex;flex-wrap:wrap;gap:8px;justify-content:center}
§.nv-pop a{padding:7px 14px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface);color:var(--nv-ink);font-size:14px}
§.nv-pop a:hover{border-color:var(--nv-acc)}
§.nv-pop small{margin-left:7px;color:var(--nv-dim)}

/* ---------- results page ---------- */
§.nv-main .layout{display:grid;grid-template-columns:minmax(0,1fr) 340px;gap:44px;align-items:start;justify-content:stretch}
§.nv-main .seg2{display:flex;flex-wrap:wrap;gap:6px;margin:4px 0 0;padding:0;border:0;border-radius:0;background:none;box-shadow:none}
§.nv-main .seg2 a{padding:8px 16px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface);color:var(--nv-dim);font-size:14.5px;text-decoration:none;transition:border-color .15s,color .15s}
§.nv-main .seg2 a:hover{color:var(--nv-ink);border-color:var(--nv-acc)}
§.nv-main .seg2 a.on{background:var(--nv-ink);border-color:var(--nv-ink);color:var(--nv-bg);font-weight:650}
§.nv-main .meta{margin:16px 2px 14px;color:var(--nv-dim);font-size:13.5px}
§.nv-main .dym{margin:14px 0;padding:14px 18px;border:1px solid var(--nv-line);border-radius:14px;background:var(--nv-surface);color:var(--nv-ink)}
§.nv-main article.r{display:flex;align-items:flex-start;gap:20px;position:relative;margin:0 0 12px;padding:20px 22px;border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface);box-shadow:none;transition:border-color .15s,box-shadow .15s,transform .15s;animation:none}
§.nv-main article.r::before{display:none}
§.nv-main article.r:hover{border-color:color-mix(in srgb,var(--nv-acc) 55%,var(--nv-line));box-shadow:var(--nv-shadow);transform:none}
§.nv-main article.r .shot{order:2;flex:none;float:none;width:156px;height:98px;margin:0;border:1px solid var(--nv-line);border-radius:12px;object-fit:cover;background:var(--nv-surface2)}
§.nv-main article.r .nv-body{flex:1;min-width:0}
§.nv-main .site{display:flex;align-items:center;gap:8px;margin:0 0 5px;font-size:13px;color:var(--nv-dim);overflow:hidden;white-space:nowrap}
§.nv-main .site b{color:var(--nv-ink);font-weight:600}
§.nv-main .site i{font-style:normal;opacity:.75;overflow:hidden;text-overflow:ellipsis}
§.nv-main .t{display:block;font-size:20px;line-height:1.3;font-weight:600;letter-spacing:-.015em;color:var(--nv-link);overflow-wrap:anywhere;text-decoration:none}
§.nv-main .t:hover{text-decoration:underline}
§.nv-main .t:visited{color:var(--nv-visited)}
§.nv-main .s{margin:7px 0 0;font-size:15px;line-height:1.62;color:var(--nv-ink);opacity:.8}
§.nv-main mark{background:var(--nv-hi);color:inherit;border-radius:3px;box-shadow:none}
§.nv-acts{display:flex;gap:6px;margin-top:12px;opacity:0;transition:opacity .15s}
§.nv-main article.r:hover .nv-acts,§.nv-main article.r:focus-within .nv-acts{opacity:1}
§.nv-acts a,§.nv-acts button{padding:4px 11px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-bg);color:var(--nv-dim);font:inherit;font-size:12.5px;cursor:pointer}
§.nv-acts a:hover,§.nv-acts button:hover{color:var(--nv-ink);border-color:var(--nv-acc)}
§.nv-main .kp,§.nv-main .vblock,§.nv-main .fcard{border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface);box-shadow:var(--nv-shadow)}
§.nv-main .pager{display:flex;flex-wrap:wrap;justify-content:center;gap:6px;margin:30px 0}
§.nv-main .pbtn{min-width:40px;padding:9px 14px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface);color:var(--nv-ink);text-align:center;text-decoration:none}
§.nv-main .pbtn:hover{border-color:var(--nv-acc)}
§.nv-main .pbtn.cur{background:var(--nv-ink);border-color:var(--nv-ink);color:var(--nv-bg)}
§.nv-main .related{margin:10px 0 0;padding:20px 22px;border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface)}
§.nv-main .related h4{margin:0 0 12px;font-size:12px;letter-spacing:.09em;text-transform:uppercase;color:var(--nv-dim)}
§.nv-main .chip{padding:7px 14px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-bg);color:var(--nv-ink);text-decoration:none}
§.nv-main .chip:hover{border-color:var(--nv-acc)}
§.nv-main .empty{padding:30px;border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface)}
§.nv-main .results.nv-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}
§.nv-main .results.nv-grid>*{grid-column:1 / -1}
§.nv-main .results.nv-grid>article.r{grid-column:auto;margin:0;flex-direction:column}
§.nv-main .results.nv-grid>article.r .shot{order:-1;width:100%;height:150px}
§.nv-views{display:inline-flex;gap:2px;margin-left:auto;padding:3px;border:1px solid var(--nv-line);border-radius:999px;background:var(--nv-surface)}
§.nv-views button{padding:5px 13px;border:0;border-radius:999px;background:none;color:var(--nv-dim);font:inherit;font-size:13px;cursor:pointer}
§.nv-views button.on{background:var(--nv-ink);color:var(--nv-bg)}
§.nv-toprow{display:flex;align-items:center;gap:12px;flex-wrap:wrap}

/* ---------- other pages inside the frame ---------- */
§.nv-main .card,§.nv-main .panel,§.nv-main .prose,§.nv-main .gc,§.nv-main .kpi{border:1px solid var(--nv-line);border-radius:var(--nv-r);background:var(--nv-surface);box-shadow:none;color:var(--nv-ink)}
§.nv-main .btn{border-radius:999px}

/* ---------- footer, palette, back to top ---------- */
§.nv-foot{margin-top:50px;padding:42px 24px 30px;border-top:1px solid var(--nv-line);background:var(--nv-surface)}
§.nv-fcols{max-width:1200px;margin:0 auto;display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:28px}
§.nv-fcols div{display:flex;flex-direction:column;gap:8px}
§.nv-fcols b{color:var(--nv-ink);font-size:14px}
§.nv-fcols span{color:var(--nv-dim);font-size:13.5px}
§.nv-fcols a{color:var(--nv-dim);font-size:14.5px}
§.nv-fcols a:hover{color:var(--nv-acc)}
§.nv-fbase{max-width:1200px;margin:28px auto 0;color:var(--nv-dim);font-size:13px}
§.nv-pal{position:fixed;inset:0;z-index:100;display:flex;align-items:flex-start;justify-content:center;padding-top:14vh;background:rgba(10,12,25,.5);backdrop-filter:blur(5px);-webkit-backdrop-filter:blur(5px)}
§.nv-pal[hidden]{display:none}
§.nv-palin{width:min(560px,92vw);padding:14px;border:1px solid var(--nv-line);border-radius:20px;background:var(--nv-surface);box-shadow:0 30px 80px -20px rgba(0,0,0,.6)}
§.nv-palin input{width:100%;height:50px;padding:0 18px;border:0;border-radius:12px;background:var(--nv-surface2);color:var(--nv-ink);font:inherit;font-size:17px}
§.nv-palin input:focus{outline:none;box-shadow:0 0 0 3px var(--nv-ring)}
§.nv-palin ul{margin:10px 0 0;padding:0;list-style:none;max-height:46vh;overflow:auto}
§.nv-palin li a{display:block;padding:11px 14px;border-radius:10px;color:var(--nv-ink);font-size:15.5px}
§.nv-palin li.on a,§.nv-palin li a:hover{background:var(--nv-surface2)}
§.nv-palin li[hidden]{display:none}
§.nv-palin p{margin:12px 4px 0;color:var(--nv-dim);font-size:12.5px}
§.nv-top{position:fixed;right:22px;bottom:22px;z-index:50;width:44px;height:44px;border:1px solid var(--nv-line);border-radius:50%;background:var(--nv-surface);color:var(--nv-ink);font-size:19px;box-shadow:var(--nv-shadow);cursor:pointer;opacity:0;pointer-events:none;transform:translateY(8px);transition:opacity .2s,transform .2s}
§.nv-top.show{opacity:1;pointer-events:auto;transform:none}

/* ---------- greeting, screenshot strip, progress bar, messages, key list ---------- */
§.nv-greet{margin:0 0 10px;color:var(--nv-dim);font-size:15px;min-height:1.5em}
§.nv-strip{margin:34px 0 0}
§.nv-sh{display:flex;justify-content:space-between;align-items:baseline;margin:0 0 14px}
§.nv-sh h2{margin:0;font-size:20px;letter-spacing:-.02em;color:var(--nv-ink)}
§.nv-sh a{color:var(--nv-acc);font-size:14.5px;font-weight:600}
§.nv-sc{display:flex;gap:14px;overflow-x:auto;padding:4px 2px 12px;scroll-snap-type:x proximity;scrollbar-width:thin}
§.nv-sc a{position:relative;flex:0 0 230px;aspect-ratio:16/10;border:1px solid var(--nv-line);border-radius:16px;overflow:hidden;background:var(--nv-surface2);scroll-snap-align:start;transition:transform .18s,box-shadow .18s}
§.nv-sc a:hover{transform:translateY(-3px);box-shadow:var(--nv-shadow)}
§.nv-sc img{width:100%;height:100%;object-fit:cover;object-position:top;display:block}
§.nv-sc span{position:absolute;left:0;right:0;bottom:0;padding:22px 12px 9px;background:linear-gradient(transparent,rgba(0,0,0,.72));color:#fff;font-size:13px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
§.nv-prog{position:fixed;left:0;top:0;height:3px;width:0;z-index:120;background:linear-gradient(90deg,var(--nv-acc),var(--nv-acc2));transition:width .1s}
§.nv-toast{position:fixed;left:50%;bottom:26px;z-index:130;transform:translate(-50%,20px);padding:11px 20px;border-radius:999px;background:var(--nv-ink);color:var(--nv-bg);font-size:14.5px;font-weight:600;opacity:0;pointer-events:none;transition:opacity .2s,transform .2s}
§.nv-toast.show{opacity:1;transform:translate(-50%,0)}
§.nv-palin h3{margin:4px 6px 12px;font-size:18px;color:var(--nv-ink)}
§.nv-palin dl{display:grid;grid-template-columns:auto 1fr;gap:10px 18px;margin:0 6px 6px}
§.nv-palin dt{white-space:nowrap}
§.nv-palin dd{margin:0;color:var(--nv-dim)}

/* ---------- SIMPLE: neutral colours, no gradients, fewer things, flat results in one readable column ---------- */
:root{--nv-bg:#ffffff;--nv-surface:#ffffff;--nv-surface2:#f1f3f4;--nv-line:#dadce0;--nv-ink:#202124;--nv-dim:#5f6368;--nv-acc:#1a73e8;--nv-acc2:#1a73e8;--nv-link:#1558d6;--nv-visited:#681da8;--nv-shadow:0 1px 6px rgba(32,33,36,.18);--nv-ring:rgba(26,115,232,.25);--nv-hi:rgba(251,188,4,.35)}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){--nv-bg:#202124;--nv-surface:#2d2e31;--nv-surface2:#3c4043;--nv-line:#5f6368;--nv-ink:#e8eaed;--nv-dim:#9aa0a6;--nv-acc:#8ab4f8;--nv-acc2:#8ab4f8;--nv-link:#8ab4f8;--nv-visited:#c58af9;--nv-shadow:0 1px 6px rgba(0,0,0,.5);--nv-ring:rgba(138,180,248,.3);--nv-hi:rgba(251,188,4,.3)}}
:root[data-theme=dark]{--nv-bg:#202124;--nv-surface:#2d2e31;--nv-surface2:#3c4043;--nv-line:#5f6368;--nv-ink:#e8eaed;--nv-dim:#9aa0a6;--nv-acc:#8ab4f8;--nv-acc2:#8ab4f8;--nv-link:#8ab4f8;--nv-visited:#c58af9;--nv-shadow:0 1px 6px rgba(0,0,0,.5);--nv-ring:rgba(138,180,248,.3);--nv-hi:rgba(251,188,4,.3)}
:root[data-theme=light]{--nv-bg:#ffffff;--nv-surface:#ffffff;--nv-surface2:#f1f3f4;--nv-line:#dadce0;--nv-ink:#202124;--nv-dim:#5f6368;--nv-acc:#1a73e8;--nv-acc2:#1a73e8;--nv-link:#1558d6;--nv-visited:#681da8;--nv-shadow:0 1px 6px rgba(32,33,36,.18);--nv-ring:rgba(26,115,232,.25);--nv-hi:rgba(251,188,4,.35)}
§.nv-nums,§.nv-strip,§.nv-pop,§.nv-forums{display:none}
§.nv-hero::before{display:none}
§.nv-hero{padding:clamp(40px,14vh,150px) 0 20px}
§.nv-eyebrow,§.nv-greet,§.nv-lead{display:none}
§.nv-hero h1{font-size:clamp(34px,5vw,54px);font-weight:700;letter-spacing:-.04em;max-width:none}
§.nv-hero h1 em{background:none;-webkit-text-fill-color:currentColor;color:var(--nv-acc)}
§.nv-hero h1 br{display:none}
§.nv-modes{border:0;background:none;padding:0;margin-bottom:16px}
§.nv-modes button.on{background:var(--nv-surface2);color:var(--nv-acc);font-weight:700}
§.nv-sbox button[type=submit]{background:var(--nv-acc);color:var(--nv-bg)}
§.nv-sbox input[name=q]{border-color:var(--nv-line);box-shadow:none}
§.nv-sbox input[name=q]:hover,§.nv-sbox input[name=q]:focus{box-shadow:var(--nv-shadow);border-color:transparent}
§.nv-tiles{grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-top:36px}
§.nv-tile{padding:16px;border-radius:14px;text-align:center}
§.nv-tile p{display:none}
§.nv-tico{margin:0 auto 8px;background:none;width:auto;height:auto}
§.nv-tile h3{font-size:15px;font-weight:600}
§.nv-tile:hover{transform:none;box-shadow:var(--nv-shadow);border-color:var(--nv-line)}
§.nv-sur{margin-top:24px;padding:16px 20px;border-radius:14px;justify-content:center;text-align:center}
§.nv-sur p{display:none}
§.nv-sur h2{font-size:17px}
§.nv-sur form{flex:0 1 auto;justify-content:center}
§.nv-sur button{background:var(--nv-acc);color:var(--nv-bg)}
§.nv-nav>a:nth-child(n+4){display:none}
/* results: flat rows, one column, no boxes */
§.nv-main{max-width:1100px}
§.nv-main .layout{grid-template-columns:minmax(0,680px) minmax(0,1fr);gap:56px}
§.nv-main .layout:has(.side:empty){grid-template-columns:minmax(0,720px)}
§.nv-main .side:empty{display:none}
§.nv-main .seg2 a{border:0;border-bottom:3px solid transparent;border-radius:0;background:none;padding:10px 14px}
§.nv-main .seg2 a.on{background:none;color:var(--nv-acc);border-bottom-color:var(--nv-acc)}
§.nv-main .seg2{border-bottom:1px solid var(--nv-line);gap:0}
§.nv-main article.r{border:0;border-radius:0;background:none;padding:18px 0;margin:0;gap:18px}
§.nv-main article.r:hover{box-shadow:none;border-color:transparent}
§.nv-main article.r .shot{width:120px;height:76px;border-radius:8px}
§.nv-main .t{font-size:20px;font-weight:400;letter-spacing:0}
§.nv-main .s{opacity:1;color:var(--nv-ink);font-size:14.5px}
§.nv-main .related{border:0;background:none;padding:10px 0}
§.nv-views{display:none}
§.nv-acts{display:none}
§.nv-foot{background:var(--nv-surface2);border-top:1px solid var(--nv-line)}
@media (max-width:1000px){§.nv-main .layout,§.nv-main .layout:has(.side:empty){display:flex;flex-direction:column;gap:12px}}

/* ---------- smaller screens ---------- */
@media (max-width:1000px){
 §.nv-main .layout{display:flex;flex-direction:column;gap:16px}
 §.nv-forums{grid-template-columns:1fr;padding:28px 24px}
 §.nv-nav>a{display:none}
}
@media (max-width:700px){
 §.nv-bar{flex-wrap:wrap;gap:10px;padding:10px 14px}
 §.nv-bar .nv-sbox{order:5;flex-basis:100%;max-width:none}
 §.nv-home{padding:0 14px 30px}
 §.nv-hero{padding-top:20px}
 §.nv-big input[name=q]{height:56px;font-size:17px;padding-right:112px}
 §.nv-nums{grid-template-columns:1fr 1fr}
 §.nv-tiles{grid-template-columns:1fr 1fr;gap:10px}
 §.nv-tile{padding:16px}§.nv-tile p{display:none}
 §.nv-forums{padding:22px 18px}
 §.nv-fform{flex-direction:column}§.nv-fform button{width:100%}
 §.nv-sur{padding:20px 18px}§.nv-sur form{justify-content:stretch}§.nv-sur select,§.nv-sur input,§.nv-sur button{flex:1 1 100%}
 §.nv-main{padding:12px 12px 40px}
 §.nv-main article.r{padding:14px;gap:12px}
 §.nv-main article.r .shot{width:92px;height:58px}
 §.nv-main .t{font-size:18px}
 §.nv-acts,§.nv-views{display:none}
}
@media (prefers-reduced-motion:reduce){§.nv-tile,§.nv-main article.r,§.nv-top{transition:none}§.nv-tile:hover{transform:none}}
`
