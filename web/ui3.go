package main

// "Cosmos" base style, replacing ui2 for every page (ui2.go stays on disk, unused). One dark palette, one soft blue accent, no borders:
// things are told apart by their fill. The home page (home3.go) and the inner header and results (sxui.go) add their own rules on top.

const ui3CSS = `
:root,:root[data-theme=light],:root[data-theme=dark]{color-scheme:dark;--bg:#05060f;--bg2:#0a0c1c;--ink:#eceff8;--dim:#8d94ad;--card:rgba(20,24,52,.68);--line:transparent;--acc:#dfe5ff;--acc-ink:#06081a;--link:#a9c1ff;--glow:rgba(160,180,255,.22);--rad:20px;--shadow:0 14px 40px -22px #000}
html body{margin:0;background-color:#04050d;background-image:radial-gradient(900px 520px at 10% -8%,rgba(70,90,210,.20),transparent 65%),radial-gradient(800px 520px at 95% 4%,rgba(120,70,200,.12),transparent 65%),radial-gradient(900px 560px at 50% 115%,rgba(50,110,200,.12),transparent 65%);background-attachment:fixed;color:var(--ink);font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;line-height:1.5;-webkit-font-smoothing:antialiased}
html body::before{content:"";position:fixed;inset:0;z-index:-1;pointer-events:none;background-image:radial-gradient(1px 1px at 20px 30px,#fff,transparent),radial-gradient(.8px .8px at 90px 140px,#dfe6ff,transparent),radial-gradient(1.4px 1.4px at 160px 70px,#fff,transparent),radial-gradient(.8px .8px at 230px 190px,#fff0e0,transparent),radial-gradient(1px 1px at 300px 110px,#fff,transparent),radial-gradient(.7px .7px at 60px 260px,#dfe6ff,transparent),radial-gradient(.7px .7px at 270px 240px,#fff,transparent);background-size:320px 300px;opacity:.55}
html body ::selection{background:rgba(150,170,255,.35)}
html body a{color:var(--link);text-decoration:none}
html body a:hover{text-decoration:underline}
html body h1,html body h2,html body h3{letter-spacing:-.02em;line-height:1.2;color:var(--ink)}
html body a:focus-visible,html body button:focus-visible{outline:2px solid #9fb4ff;outline-offset:3px;border-radius:8px}
html body .card,html body .panel,html body .prose,html body .fcard,html body .kp,html body .dym,html body .vblock,html body .gc,html body .kpi,html body section.card{border:0;border-radius:20px;background:linear-gradient(145deg,rgba(26,31,68,.72),rgba(12,15,36,.78));box-shadow:0 12px 34px -20px #000;color:var(--ink)}
html body .prose{padding:24px 28px}
html body button,html body .btn,html body .chip,html body .pbtn{font:inherit;border:0;border-radius:999px;background:rgba(40,46,100,.6);color:#d6dbf5;padding:9px 16px;cursor:pointer;text-decoration:none;transition:background .15s}
html body button:hover,html body .btn:hover,html body .chip:hover,html body .pbtn:hover{background:rgba(70,82,170,.65);color:#fff;text-decoration:none}
html body input[type=text],html body input[type=search],html body input[type=url],html body input[type=number],html body input[type=password],html body input[type=email],html body select,html body textarea{font:inherit;color:var(--ink);background:rgba(34,40,86,.6);border:0;border-radius:14px;padding:11px 14px}
html body input:focus,html body select:focus,html body textarea:focus{outline:none;box-shadow:0 0 0 2px rgba(150,170,255,.5)}
html body input::placeholder,html body textarea::placeholder{color:#7f88b0}
html body table{border-collapse:collapse}
html body th{text-align:left;color:var(--dim);font-weight:600}
html body th,html body td{padding:9px 12px;border:0}
html body tr:nth-child(even) td{background:rgba(30,36,80,.35)}
html body code,html body pre{background:rgba(8,10,26,.8);border:0;border-radius:10px;color:#cfd8ff}
html body hr{border:0;height:0;margin:20px 0}
html body mark{background:rgba(255,205,130,.25);color:#fff;border-radius:3px}
html body .foot{margin-top:50px;padding:34px 20px 30px;background:rgba(2,3,10,.55);border:0;color:var(--dim)}
html body .fcols{max-width:1200px;margin:0 auto;display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:26px}
html body .fcols div{display:flex;flex-direction:column;gap:7px}
html body .fcols b{color:var(--ink);font-size:14px;letter-spacing:.02em}
html body .fcols a{color:var(--dim);font-size:14.5px}
html body .fcols a:hover{color:#fff}
html body .fbase{max-width:1200px;margin:26px auto 0;color:#6f789f;font-size:13px}
html body .themebtn{display:none}
html body .dvd{border:0}
@media (max-width:700px){html body .prose{padding:18px 16px}html body .foot{padding:26px 16px}}
`
