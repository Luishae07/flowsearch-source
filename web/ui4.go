package main

// "Clean": a new look written from scratch for the existing markup, not copied from any backup. Light by default, dark when the system is dark
// (or the theme button says so). One blue accent, the colourful logo, big white space, simple cards with a soft shadow and no hard lines.
// Every rule starts with "html body " so it wins over the older styles.

const ui4CSS = `
:root{color-scheme:light dark;--bg:#ffffff;--bg2:#f4f6fa;--card:#ffffff;--line:#e4e8f0;--ink:#1c2230;--dim:#667088;--acc:#1a73e8;--acc-ink:#ffffff;--link:#1a0dab;--glow:rgba(26,115,232,.18);--shadow:0 2px 14px rgba(20,30,60,.08);--rad:16px}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){--bg:#14161c;--bg2:#1b1e27;--card:#1b1e27;--line:#2b303d;--ink:#e8ebf3;--dim:#9aa3b8;--acc:#8ab4f8;--acc-ink:#0e1320;--link:#9fc2ff;--glow:rgba(138,180,248,.22);--shadow:0 2px 16px rgba(0,0,0,.45)}}
:root[data-theme=dark]{--bg:#14161c;--bg2:#1b1e27;--card:#1b1e27;--line:#2b303d;--ink:#e8ebf3;--dim:#9aa3b8;--acc:#8ab4f8;--acc-ink:#0e1320;--link:#9fc2ff;--glow:rgba(138,180,248,.22);--shadow:0 2px 16px rgba(0,0,0,.45)}
:root[data-theme=light]{--bg:#ffffff;--bg2:#f4f6fa;--card:#ffffff;--line:#e4e8f0;--ink:#1c2230;--dim:#667088;--acc:#1a73e8;--acc-ink:#ffffff;--link:#1a0dab;--glow:rgba(26,115,232,.18);--shadow:0 2px 14px rgba(20,30,60,.08)}
html body{background:var(--bg);color:var(--ink);font-family:system-ui,-apple-system,"Segoe UI",Roboto,Arial,sans-serif;line-height:1.55;-webkit-font-smoothing:antialiased}
html body a{color:var(--link)}
html body a:focus-visible,html body button:focus-visible{outline:2px solid var(--acc);outline-offset:3px;border-radius:6px}
/* header */
html body .top{background:var(--bg);border:0;box-shadow:0 1px 0 var(--line);backdrop-filter:none;-webkit-backdrop-filter:none}
html body .top .logo,html body .top .links,html body .top .sbox{background:none;border:0;box-shadow:none;backdrop-filter:none;-webkit-backdrop-filter:none}
html body .links a{color:var(--dim);text-decoration:none;padding:7px 11px;border-radius:10px}
html body .links a:hover{background:var(--bg2);color:var(--ink)}
/* the search box */
html body .sbox input{height:48px;padding:0 110px 0 22px;border:1px solid var(--line);border-radius:26px;background:var(--bg);color:var(--ink);font-size:17px;box-shadow:var(--shadow)}
html body .sbox input:hover{box-shadow:0 2px 18px rgba(20,30,60,.14)}
html body .sbox input:focus{outline:none;border-color:var(--acc);box-shadow:0 0 0 3px var(--glow),var(--shadow)}
html body .sbox button{border:0;border-radius:20px;background:var(--acc);color:var(--acc-ink);font-weight:600;padding:0 20px;box-shadow:none;text-shadow:none}
html body .sbox button:hover{filter:brightness(1.08)}
html body .sugg{background:var(--card);border:1px solid var(--line);border-radius:18px;box-shadow:var(--shadow);overflow:hidden}
html body .sugg li{padding:11px 18px;color:var(--ink)}
html body .sugg li:hover,html body .sugg li.on{background:var(--bg2)}
/* results */
html body .layout{gap:48px}
html body article.r{padding:20px 4px;margin:0;border:0;border-radius:0;background:none;box-shadow:none;border-top:1px solid var(--line);transform:none}
html body article.r:first-of-type{border-top:0}
html body article.r:hover{transform:none;box-shadow:none;border-color:var(--line)}
html body .site{font-size:14px;color:var(--dim);margin-bottom:4px}
html body .site b{font-weight:500;color:var(--ink)}
html body .t{font-size:21px;line-height:1.3;font-weight:500;color:var(--link);text-decoration:none}
html body .t:hover{text-decoration:underline}
html body .t:visited{color:#681da8}
html body .s{font-size:15.5px;line-height:1.6;color:var(--ink);opacity:.82;margin:5px 0 0}
html body .r .shot{border-radius:10px;border:1px solid var(--line)}
html body mark{background:rgba(255,213,79,.35);color:inherit;border-radius:3px}
html body .meta{color:var(--dim);font-size:14px}
html body .seg2{display:flex;gap:2px;border:0;border-bottom:1px solid var(--line);border-radius:0;background:none;padding:0;box-shadow:none}
html body .seg2 a{padding:10px 16px;color:var(--dim);text-decoration:none;border-bottom:3px solid transparent;border-radius:0;background:none;font-size:15px}
html body .seg2 a:hover{color:var(--ink)}
html body .seg2 a.on{color:var(--acc);border-bottom-color:var(--acc);background:none;font-weight:600}
html body .kp,html body .dym,html body .vblock,html body .fcard{background:var(--card);border:1px solid var(--line);border-radius:var(--rad);box-shadow:var(--shadow)}
html body .pbtn{border:1px solid var(--line);border-radius:999px;background:var(--card);color:var(--ink);box-shadow:none}
html body .pbtn:hover{background:var(--bg2)}
html body .pbtn.cur{background:var(--acc);border-color:var(--acc);color:var(--acc-ink)}
html body .chip{border:1px solid var(--line);border-radius:999px;background:var(--card);color:var(--ink);box-shadow:none}
html body .chip:hover{background:var(--bg2)}
/* home page: logo, one box, a few buttons */
html body .hero{padding-top:12vh}
html body .hero .logo.colorful{font-size:64px}
/* panels and forms on the other pages */
html body .card,html body .panel,html body .prose,html body .gc,html body .kpi{background:var(--card);border:1px solid var(--line);border-radius:var(--rad);box-shadow:var(--shadow)}
html body .btn{border-radius:999px}
html body select,html body textarea,html body input[type=text],html body input[type=url],html body input[type=email],html body input[type=password],html body input[type=number]{border:1px solid var(--line);border-radius:12px;background:var(--bg);color:var(--ink)}
html body table{border-collapse:collapse}
html body th,html body td{border-bottom:1px solid var(--line)}
/* footer */
html body .foot{margin-top:60px;padding:32px 20px;background:var(--bg2);border-top:1px solid var(--line);color:var(--dim)}
html body .foot a{color:var(--dim)}
html body .foot a:hover{color:var(--ink)}
@media (max-width:900px){html body .layout{gap:16px}html body .sbox input{height:46px}}
`
