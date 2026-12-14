package main

// When the terms of use change, a visitor sees a page over the site once and chooses: accept (the browser remembers the date of
// the terms in its local storage, key fs_terms) or decline (the page is closed). Change termsVersion to the "Last updated" date of
// terms.txt whenever the terms change in a way that matters. The terms, privacy and Impressum pages themselves stay readable, and
// search engines and other programs are left alone (they are not asked to agree to anything).

const termsVersion = "2026-12-12"

const termsGateJS = `<script>(function(){var V='` + termsVersion + `',p=location.pathname;
if(/^\/(de\/)?(terms|privacy|impressum)/.test(p)||p.indexOf('/api/')===0)return;
if(/bot|crawl|spider|slurp|google|bing|yandex|duckduck|baidu|preview|facebookexternalhit/i.test(navigator.userAgent))return;
try{if(localStorage.getItem('fs_terms')===V)return}catch(e){return}
var de=(document.documentElement.lang||'').slice(0,2)==='de',
T=de?{h:'Die Nutzungsbedingungen haben sich geändert',t:'Bitte lies sie, bevor du Flowsearch weiter benutzt.',r:'Nutzungsbedingungen lesen',a:'Annehmen',d:'Ablehnen'}
:{h:'The terms of use have changed',t:'Please read them before you keep using Flowsearch.',r:'Read the terms',a:'Accept',d:'Decline'};
var o=document.createElement('div');o.setAttribute('role','dialog');o.setAttribute('aria-modal','true');
o.style.cssText='position:fixed;inset:0;z-index:2147483647;background:rgba(8,10,16,.88);display:grid;place-items:center;padding:16px;font:16px/1.5 system-ui,sans-serif';
o.innerHTML='<div style="max-width:420px;width:100%;background:#fff;color:#111;border-radius:16px;padding:24px;text-align:center"><h2 style="margin:0 0 8px;font-size:20px"></h2><p style="margin:0 0 16px"></p><p style="margin:0 0 18px"><a target=_blank rel=noopener style="color:#2563eb"></a></p><div style="display:flex;gap:10px"><button data-a style="flex:1;padding:12px;border-radius:10px;border:0;background:#2563eb;color:#fff;font:inherit;font-weight:700;cursor:pointer"></button><button data-d style="flex:1;padding:12px;border-radius:10px;border:1px solid #ccd;background:#fff;color:#111;font:inherit;cursor:pointer"></button></div></div>';
var q=function(s){return o.querySelector(s)};
q('h2').textContent=T.h;q('p').textContent=T.t;q('a').textContent=T.r;q('a').href=de?'/de/terms':'/terms';q('[data-a]').textContent=T.a;q('[data-d]').textContent=T.d;
q('[data-a]').onclick=function(){try{localStorage.setItem('fs_terms',V)}catch(e){}o.remove();document.documentElement.style.overflow=''};
q('[data-d]').onclick=function(){window.close();location.replace('about:blank')};
document.documentElement.style.overflow='hidden';document.body.appendChild(o);q('[data-a]').focus();
})();</script>`
