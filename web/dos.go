package main

// A tiny MS-DOS 4 on the home page. It runs in the visitor's browser (the v86 emulator); the server only hands out files.
// No sound, no network, nothing stored. Files in <data>/dos: msdos4.img (built from github.com/microsoft/MS-DOS with
// DOSBox and cmd/dosdisk/mkdisk.py), v86 and its BIOSes.

import (
	"fmt"
	"net/http"
)

// homeTopBlur: on the home page too the top bar stays at the top, frosted, with the page blurred as it passes underneath.
const homeTopBlur = `<style>html body .nv-homehead{position:sticky;top:0;z-index:40;background:color-mix(in srgb,var(--nv-bg) 60%,transparent);border-bottom:1px solid var(--nv-line);-webkit-backdrop-filter:blur(16px) saturate(1.5);backdrop-filter:blur(16px) saturate(1.5)}</style>`

// dosBox: the small window on the home page.
const dosBox = `<div style="width:340px;max-width:100%;margin:18px auto 4px;text-align:center"><div style="font-weight:600;margin-bottom:6px">This is MS-DOS 4</div>` +
	// switched off until clicked: running, the computer keeps a processor core busy
	`<button type=button id=dosgo style="width:100%;aspect-ratio:16/10;border:1px solid #8886;border-radius:10px;background:#000;color:#aaa;font:15px monospace;cursor:pointer;display:block">C:\&gt; click to switch on_</button>` +
	`<small style="color:var(--dim)">click it and type · <a href="/dos/about">credits</a></small></div>` +
	`<script>document.getElementById('dosgo').onclick=function(){var f=document.createElement('iframe');f.src='/dos/?v=7';f.title='This is MS-DOS 4';f.style.cssText=this.style.cssText;this.replaceWith(f);f.focus()}</script>`

const dosPage = `<!doctype html><html lang=en><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><meta name=robots content=noindex><title>This is MS-DOS 4</title>
<style>html,body{margin:0;height:100%;overflow:hidden;background:#000;color:#aaa;font:14px monospace}#s{position:absolute;left:0;top:0;transform-origin:0 0;width:max-content}#s>div{white-space:pre;font:14px/16px monospace}#s>canvas{display:none;image-rendering:pixelated}</style>
<div id=s><div>starting MS-DOS...</div><canvas></canvas></div>
<script src="/dos/libv86.js"></script>
<script>
const box=document.getElementById('s');
const fit=()=>{const k=Math.min(innerWidth/(box.offsetWidth||640),innerHeight/(box.offsetHeight||400));box.style.transform='scale('+k+')'};
new ResizeObserver(fit).observe(box);addEventListener('resize',fit);
const pc=new V86({wasm_path:'/dos/v86.wasm',memory_size:16<<20,hda:{url:'/dos/games.img?v=2',async:true,fixed_chunk_size:1<<20,size:41803776},boot_order:0x321,vga_memory_size:2<<20,screen_container:box,bios:{url:'/dos/seabios.bin'},vga_bios:{url:'/dos/vgabios.bin'},fda:{url:'/dos/msdos4.img?v=4'},autostart:true,disable_mouse:true,disable_speaker:true});
addEventListener('pointerdown',()=>focus());
// DOS waits for a key by asking over and over, which keeps a processor core busy for nothing: so the computer is paused when nobody
// has touched it for a while (long enough at first to finish starting), and runs on from the same spot at a touch or a key
let nap=setTimeout(()=>pc.stop(),30000);
for(const e of ['pointerdown','pointermove','keydown','keyup','wheel','touchstart'])addEventListener(e,()=>{pc.run();clearTimeout(nap);nap=setTimeout(()=>pc.stop(),15000)},{passive:true});
</script>`

const dosAbout = `<!doctype html><html lang=en><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>MS-DOS 4 on Flowsearch: credits</title><body style="max-width:640px;margin:40px auto;padding:0 16px;font:16px/1.5 sans-serif">
<h1>This is MS-DOS 4</h1><ul>
<li>MS-DOS 4.0 © Microsoft Corporation (developed with IBM), <a href="https://github.com/microsoft/MS-DOS/blob/main/LICENSE">MIT License</a>, built from <a href="https://github.com/microsoft/MS-DOS">github.com/microsoft/MS-DOS</a>. The licence is also on the disk: <code>type license.txt</code>. Flowsearch is not connected with or endorsed by Microsoft.</li>
<li>The <code>doom</code> command: <a href="https://github.com/viti95/FastDoom/tree/1.3.0">FastDoom 1.3.0</a> (source code there), <a href="https://www.gnu.org/licenses/old-licenses/gpl-2.0.html">GNU GPL version 2</a>, with the levels and art of <a href="https://freedoom.github.io/">Freedoom 0.13.0</a> © the Freedoom contributors (BSD licence, on the disk: <code>type c:\doom\copying.txt</code>).</li>
<li><a href="https://github.com/copy/v86">v86</a> emulator © the v86 contributors, <a href="/dos/LICENSE-v86.txt">BSD 2-Clause licence</a>.</li>
<li><a href="https://www.seabios.org/">SeaBIOS</a> (LGPL version 3) and <a href="https://www.nongnu.org/vgabios/">VGABios</a> (LGPL), as shipped with v86.</li>
</ul><p><a href="/">Back to Flowsearch</a>`

func init() {
	types := map[string]string{"libv86.js": "text/javascript", "v86.wasm": "application/wasm", "seabios.bin": "application/octet-stream",
		"vgabios.bin": "application/octet-stream", "msdos4.img": "application/octet-stream", "games.img": "application/octet-stream","LICENSE-v86.txt": "text/plain; charset=utf-8"}
	http.HandleFunc("/dos/", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Path[len("/dos/"):]
		if name == "" || name == "about" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if name == "" {
				fmt.Fprint(w, dosPage)
			} else {
				fmt.Fprint(w, dosAbout)
			}
			return
		}
		kind, ok := types[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFile(w, r, fsData+"/dos/"+name)
	})
}
