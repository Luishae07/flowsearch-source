// The forum galaxy of the Queue tab: every forum is a star, the crawler is a comet that visits them in the order the job
// really did, and every new topic flies into the Flowsearch core. Fed by /api/queue through window.quGalaxy(data).
(() => {
  const box = document.getElementById('quGal'), cv = document.getElementById('quGalCv'), full = document.getElementById('quGalFull');
  if (!box || !cv) return;
  const g = cv.getContext('2d'), calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const hue = ['#3b4a6b', '#7a6a2a', '#c79a1c', '#ffc21f', '#ff6b35'];
  const level = t => t >= 20 ? 4 : t >= 5 ? 3 : t >= 1 ? 2 : 1;
  const num = n => Math.round(n).toLocaleString('en');
  let W = 0, H = 0, job = '', wall = [], all = 548, running = false, shown = 0, speed = 0, first = true, restAt = 0, replay = false;
  let caught = 0, pulse = 0, sparks = [], rings = [], hover = -1, mouse = null, last = performance.now(), comet = null, trail = [];
  const sky = Array.from({length: 170}, () => [Math.random(), Math.random(), Math.random() * 1.3 + .2, Math.random() * 6.3]);

  function size() {
    const r = box.getBoundingClientRect(), d = Math.min(2, devicePixelRatio || 1);
    if (!r.width) return;
    W = r.width; H = r.height; cv.width = W * d; cv.height = H * d; g.setTransform(d, 0, 0, d, 0, 0);
  }
  new ResizeObserver(size).observe(box);

  // looking around: the wheel zooms, dragging moves, a double click goes back
  let zoom = 1, ox = 0, oy = 0, grab = null, moved = false;

  // forums sit on a sunflower spiral around the core, slowly turning
  function place(i, now) {
    const r = .2 + .8 * Math.sqrt((i + .6) / all), a = i * 2.399963 + (calm ? 0 : now / 90000);
    return [W / 2 + ox + Math.cos(a) * r * (W / 2 - 18) * zoom, H / 2 + oy + Math.sin(a) * r * (H / 2 - 56) * zoom];
  }

  // the bar below: pause, go to any moment of the job, find a forum
  const bar = document.createElement('div'); bar.className = 'qu-gal-bar';
  const make = (tag, props) => Object.assign(document.createElement(tag), props);
  const play = make('button', {type: 'button', textContent: '⏸', title: 'Pause'});
  const seek = make('input', {type: 'range', min: 0, max: 1, step: 1, value: 0});
  const find = make('input', {type: 'search', placeholder: 'Find a forum', autocomplete: 'off', spellcheck: false});
  const names = make('datalist', {id: 'quGalNames'});
  find.setAttribute('list', names.id); find.setAttribute('aria-label', 'Find a forum'); seek.setAttribute('aria-label', 'Moment of the job'); play.setAttribute('aria-label', 'Pause or play');
  bar.append(play, seek, find, names); box.append(bar);
  let paused = false, seeking = false, found = -1, best = [], bestAt = -1;

  function setPaused(p) { paused = p; play.textContent = p ? '▶' : '⏸'; play.title = p ? 'Play' : 'Pause'; }
  function jump(to) {
    shown = Math.max(0, Math.min(wall.length, to));
    caught = wall.slice(0, Math.floor(shown)).reduce((a, d) => a + d[1], 0);
    sparks = []; rings = []; trail = []; comet = null; bestAt = -1;
  }
  play.onclick = () => {
    if (paused && shown >= wall.length && !running) { jump(0); replay = true; }
    if (paused) speed = Math.max(4, (wall.length - shown) / 30);
    setPaused(!paused);
  };
  seek.oninput = () => { seeking = true; setPaused(true); jump(+seek.value); };
  seek.onchange = () => { seeking = false; };
  function search() { const q = find.value.trim().toLowerCase(); found = q.length < 2 ? -1 : wall.findIndex(d => d[0] === q); if (found < 0 && q.length >= 2) found = wall.findIndex(d => d[0].includes(q)); }
  find.oninput = search;

  function arrive(i, now) {
    const d = wall[i];
    if (!d) return;
    caught += d[1];
    rings.push({i, t: now, c: hue[level(d[1])], big: Math.min(34, 9 + d[1])});
    for (let n = 0; n < Math.min(calm ? 0 : d[1], 26); n++) sparks.push({i, t: now + n * 45, bend: (Math.random() - .5) * 220, c: hue[level(d[1])]});
  }

  function party(now) {
    for (let n = 0; n < (calm ? 0 : 260); n++) sparks.push({burst: Math.random() * 6.283, far: 60 + Math.random() * Math.max(W, H) / 2, t: now + Math.random() * 250, c: 'hsl(' + Math.random() * 360 + ' 90% 65%)'});
  }

  window.quGalaxy = d => {
    const f = d.forum;
    box.hidden = !f;
    if (!f) return;
    const now = performance.now(), ended = running && !f.running && f.id === job;
    if (f.id !== job) { job = f.id; shown = 0; caught = 0; first = true; replay = false; sparks = []; rings = []; trail = []; bestAt = -1; setPaused(false); }
    wall = f.wall || []; all = Math.max(f.all || 1, wall.length); running = f.running;
    seek.max = wall.length;
    if (names.children.length !== wall.length) names.replaceChildren(...wall.map(d => make('option', {value: d[0]})));
    search();
    if (!replay) {
      // the first look sweeps through what is already done; later ones spread the new forums over the minute until the next
      const behind = wall.length - shown;
      speed = first ? Math.max(6, behind / 9) : Math.max(.7, behind / 50);
      first = false;
    }
    if (ended) party(now);
  };

  function draw(now) {
    requestAnimationFrame(draw);
    const dt = Math.min(.1, (now - last) / 1000); last = now;
    if (document.hidden || !cv.offsetParent) return;
    if (!W) { size(); return; }
    // the playhead
    if (paused) restAt = now;
    else if (shown < wall.length) {
      const before = Math.floor(shown);
      shown = Math.min(wall.length, shown + speed * dt);
      for (let i = before; i < Math.floor(shown); i++) arrive(i, now);
      restAt = now;
    } else if (!running && wall.length && now - restAt > 9000) { shown = 0; caught = 0; speed = wall.length / 45; replay = true; }

    const bg = g.createRadialGradient(W / 2, H / 2, 0, W / 2, H / 2, Math.max(W, H) * .7);
    bg.addColorStop(0, '#182044'); bg.addColorStop(.5, '#0b0f24'); bg.addColorStop(1, '#04050d');
    g.globalCompositeOperation = 'source-over'; g.globalAlpha = 1; g.fillStyle = bg; g.fillRect(0, 0, W, H);
    g.fillStyle = '#fff';
    for (const s of sky) { g.globalAlpha = calm ? .35 : .2 + .35 * Math.abs(Math.sin(now / 1400 + s[3])); g.fillRect(s[0] * W, s[1] * H, s[2], s[2]); }

    g.globalCompositeOperation = 'lighter';
    const seen = Math.floor(shown), cx = W / 2 + ox, cy = H / 2 + oy;
    if (!seeking) seek.value = seen;
    // the busiest forums so far get their names written next to them
    if (seen !== bestAt) { bestAt = seen; best = wall.slice(0, seen).map((d, i) => [d[1], i]).filter(a => a[0] >= 5).sort((a, b) => b[0] - a[0]).slice(0, 12); }
    hover = -1;
    let near = 14 * 14;
    for (let i = 0; i < all; i++) {
      const [x, y] = place(i, now), d = i < seen ? wall[i] : null, l = d ? level(d[1]) : 0;
      const r = d ? 1.8 + Math.min(5.5, Math.sqrt(d[1]) * .7) : 1.3;
      g.fillStyle = d ? hue[l] : '#2a3352';
      if (l >= 3) { g.globalAlpha = .16; g.beginPath(); g.arc(x, y, r * 3.2, 0, 6.283); g.fill(); }
      g.globalAlpha = 1; g.beginPath(); g.arc(x, y, r, 0, 6.283); g.fill();
      if (mouse) { const q = (x - mouse[0]) ** 2 + (y - mouse[1]) ** 2; if (q < near) { near = q; hover = i; } }
    }

    rings = rings.filter(o => now - o.t < 900);
    for (const o of rings) { const k = (now - o.t) / 900, [x, y] = place(o.i, now); g.globalAlpha = 1 - k; g.strokeStyle = o.c; g.lineWidth = 1.5; g.beginPath(); g.arc(x, y, 3 + k * o.big, 0, 6.283); g.stroke(); }

    sparks = sparks.filter(s => now - s.t < 1500);
    for (const s of sparks) {
      const k = (now - s.t) / (s.burst === undefined ? 1100 : 1500);
      if (k < 0) continue;
      if (k >= 1) { if (s.burst === undefined && !s.in) { s.in = 1; pulse = Math.min(1, pulse + .09); } continue; }
      let x, y;
      if (s.burst !== undefined) { const e = 1 - (1 - k) ** 3; x = cx + Math.cos(s.burst) * s.far * e; y = cy + Math.sin(s.burst) * s.far * e + 90 * k * k; g.globalAlpha = 1 - k; }
      else {
        const [sx, sy] = place(s.i, now), e = k * k, len = Math.hypot(cx - sx, cy - sy) || 1;
        const mx = (sx + cx) / 2 - (cy - sy) / len * s.bend, my = (sy + cy) / 2 + (cx - sx) / len * s.bend;
        x = (1 - e) ** 2 * sx + 2 * (1 - e) * e * mx + e * e * cx; y = (1 - e) ** 2 * sy + 2 * (1 - e) * e * my + e * e * cy; g.globalAlpha = .95;
      }
      g.fillStyle = s.c; g.beginPath(); g.arc(x, y, 2, 0, 6.283); g.fill();
    }

    // the comet flies to the forum being read
    const target = wall.length && shown < all && (running || shown < wall.length) ? place(Math.min(all - 1, seen), now) : null;
    if (target) {
      if (!comet) comet = target.slice();
      const k = 1 - Math.exp(-dt * 14); comet[0] += (target[0] - comet[0]) * k; comet[1] += (target[1] - comet[1]) * k;
      trail.push(comet.slice()); if (trail.length > 28) trail.shift();
      g.strokeStyle = '#7fd4ff'; g.lineCap = 'round';
      for (let i = 1; i < trail.length; i++) { g.globalAlpha = i / trail.length * .8; g.lineWidth = i / trail.length * 5; g.beginPath(); g.moveTo(...trail[i - 1]); g.lineTo(...trail[i]); g.stroke(); }
      g.globalAlpha = .25; g.beginPath(); g.moveTo(cx, cy); g.lineTo(...comet); g.lineWidth = 1; g.stroke();
      g.globalAlpha = 1; g.fillStyle = '#fff'; g.shadowColor = '#7fd4ff'; g.shadowBlur = 22; g.beginPath(); g.arc(comet[0], comet[1], 4.5 + Math.sin(now / 120), 0, 6.283); g.fill(); g.shadowBlur = 0;
    } else trail = [];

    // the core: it swells when topics arrive
    pulse *= Math.exp(-dt * 2.2);
    const R = Math.max(30, Math.min(W, H) * .085) * (1 + pulse * .35 + (calm ? 0 : Math.sin(now / 900) * .025));
    const core = g.createRadialGradient(cx, cy, 0, cx, cy, R * 2.2);
    core.addColorStop(0, 'rgba(140,210,255,.95)'); core.addColorStop(.35, 'rgba(60,120,255,.55)'); core.addColorStop(1, 'rgba(60,120,255,0)');
    g.globalAlpha = 1; g.fillStyle = core; g.beginPath(); g.arc(cx, cy, R * 2.2, 0, 6.283); g.fill();
    g.globalCompositeOperation = 'source-over';
    g.textAlign = 'center'; g.textBaseline = 'middle'; g.fillStyle = '#fff'; g.shadowColor = '#000'; g.shadowBlur = 8;
    g.font = '800 ' + Math.round(R * .62) + 'px system-ui,sans-serif'; g.fillText(num(caught), cx, cy - 4);
    g.font = '600 11px system-ui,sans-serif'; g.fillText('topics caught', cx, cy + R * .42);

    // words around the edge
    g.textAlign = 'left'; g.font = '800 11px system-ui,sans-serif'; g.fillStyle = running && !replay ? '#ff5d6c' : '#8fa3d9';
    g.fillText(running ? '● LIVE' : replay ? '↻ REPLAY OF THE LAST JOB' : 'THE LAST JOB', 18, 22);
    const here = wall[Math.max(0, Math.min(wall.length - 1, seen - 1))];
    g.fillStyle = '#fff'; g.font = '700 ' + (W < 500 ? 14 : 18) + 'px system-ui,sans-serif'; if (here && seen) g.fillText(here[0], 18, 44);
    g.fillStyle = '#8fa3d9'; g.font = '12px system-ui,sans-serif'; g.fillText(num(seen) + ' of ' + num(all) + ' forums' + (paused ? ' · paused' : ''), 18, 66);

    // names, left out where they would cover each other
    const taken = [[0, 0, 280, 82], [cx - R, cy - R, 2 * R, 2 * R]];
    let written = 0;
    g.font = '600 11.5px system-ui,sans-serif';
    for (const [, i] of best) {
      if (written >= (W < 600 ? 3 : zoom > 1.8 ? 12 : 6)) break;
      const [x, y] = place(i, now), w = g.measureText(wall[i][0]).width, bx = x + w + 14 > W ? x - w - 10 : x + 10, rect = [bx, y - 8, w, 16];
      if (y < 12 || y > H - 60 || x < 0 || x > W || taken.some(t => rect[0] < t[0] + t[2] && t[0] < rect[0] + rect[2] && rect[1] < t[1] + t[3] && t[1] < rect[1] + rect[3])) continue;
      taken.push(rect); written++; g.fillStyle = 'rgba(255,255,255,.88)'; g.fillText(wall[i][0], bx, y);
    }

    // the forum searched for
    if (found >= 0 && wall[found]) {
      const [x, y] = place(found, now), beat = calm ? 0 : (now / 900) % 1;
      g.strokeStyle = '#5dffb0'; g.lineWidth = 1.5; g.globalAlpha = .7; g.beginPath(); g.moveTo(cx, cy); g.lineTo(x, y); g.stroke();
      g.globalAlpha = 1; g.beginPath(); g.arc(x, y, 9, 0, 6.283); g.stroke();
      g.globalAlpha = 1 - beat; g.beginPath(); g.arc(x, y, 9 + beat * 30, 0, 6.283); g.stroke(); g.globalAlpha = 1;
      const text = wall[found][0] + ' · ' + (wall[found][1] ? num(wall[found][1]) + ' new' : 'nothing new');
      g.font = '700 13px system-ui,sans-serif';
      const w = g.measureText(text).width + 20, bx = Math.max(6, Math.min(W - w - 6, x - w / 2)), by = y > 60 ? y - 40 : y + 16;
      g.shadowBlur = 0; g.fillStyle = '#5dffb0'; g.beginPath(); g.roundRect(bx, by, w, 26, 8); g.fill(); g.fillStyle = '#04120b'; g.fillText(text, bx + 10, by + 13);
    }

    if (hover >= 0) {
      const d = hover < seen ? wall[hover] : null, [x, y] = place(hover, now);
      const text = d ? d[0] + ' · ' + (d[1] ? num(d[1]) + ' new' : 'nothing new') : 'not read yet';
      g.font = '600 12.5px system-ui,sans-serif';
      const w = g.measureText(text).width + 20, bx = Math.max(6, Math.min(W - w - 6, x - w / 2)), by = y > 50 ? y - 36 : y + 14;
      g.shadowBlur = 0; g.fillStyle = 'rgba(255,255,255,.95)'; g.beginPath(); g.roundRect(bx, by, w, 24, 8); g.fill();
      g.fillStyle = '#0b0f24'; g.fillText(text, bx + 10, by + 12);
      g.strokeStyle = '#fff'; g.lineWidth = 1.5; g.beginPath(); g.arc(x, y, 8, 0, 6.283); g.stroke();
    }
    g.shadowBlur = 0;
    cv.style.cursor = grab && moved ? 'grabbing' : hover >= 0 && hover < seen ? 'pointer' : zoom > 1 ? 'grab' : 'default';
  }

  const at = e => { const r = cv.getBoundingClientRect(); return [e.clientX - r.left, e.clientY - r.top]; };
  cv.onpointerdown = e => { mouse = at(e); grab = mouse; moved = false; cv.setPointerCapture(e.pointerId); };
  cv.onpointermove = e => {
    mouse = at(e);
    if (!grab) return;
    if (Math.hypot(mouse[0] - grab[0], mouse[1] - grab[1]) > 5) moved = true;
    if (moved && zoom > 1) { ox += mouse[0] - grab[0]; oy += mouse[1] - grab[1]; grab = mouse; trail = []; comet = null; }
  };
  cv.onpointerup = cv.onpointercancel = () => { grab = null; };
  cv.onpointerleave = () => { mouse = null; };
  cv.addEventListener('wheel', e => {
    e.preventDefault();
    const [x, y] = at(e), z = Math.max(1, Math.min(7, zoom * Math.exp(-e.deltaY * (e.deltaMode ? .05 : .0016))));
    ox = z === 1 ? 0 : x - W / 2 - (x - W / 2 - ox) * z / zoom;
    oy = z === 1 ? 0 : y - H / 2 - (y - H / 2 - oy) * z / zoom;
    zoom = z; trail = []; comet = null;
  }, {passive: false});
  cv.ondblclick = () => { zoom = 1; ox = oy = 0; trail = []; comet = null; };
  cv.onclick = e => { if (!moved && e.pointerType !== 'touch' && hover >= 0 && hover < shown && wall[hover]) window.open('https://' + wall[hover][0], '_blank', 'noopener'); };

  document.head.append(make('style', {textContent: `
.qu-gal .qu-gal-bar{position:absolute;left:14px;right:14px;bottom:14px;display:flex;gap:10px;align-items:center;padding:8px;border-radius:16px;background:rgba(10,14,36,.72);border:1px solid rgba(255,255,255,.14)}
.qu-gal .qu-gal-bar button{position:static;flex:none;width:36px;height:36px;padding:0}
.qu-gal-bar input[type=range]{flex:1;min-width:0;margin:0;accent-color:#ffc21f}
.qu-gal-bar input[type=search]{flex:none;width:min(220px,38%);border:1px solid rgba(255,255,255,.22);background:rgba(255,255,255,.08);color:#fff;border-radius:99px;padding:8px 14px;font:13px system-ui,sans-serif;color-scheme:dark}`}));
  // A picture made from all forums of the job: they are turned into one massive hash, and every digit of it into a
  // coloured square. Each new picture has a new order and salt. Done here in the browser; nothing is fetched.
  const art = make('section', {className: 'lx-card qu-art', id: 'quArt'});
  const artCv = make('canvas', {width: 1600, height: 1000}), artNew = make('button', {type: 'button', textContent: '🎲 Make a picture'});
  const artSave = make('button', {type: 'button', textContent: '⬇ Save', hidden: true}), artRow = make('div', {className: 'qu-art-row'});
  const artNote = make('p', {className: 'qu-tip', textContent: 'All the forums become one massive hash, and every digit becomes a colour.'});
  artCv.hidden = true; artRow.append(artNew, artSave);
  art.append(make('h3', {textContent: '🎨 Forum art'}), artNote, artCv, artRow);
  // at the end of the tab; the page may still be loading below this script
  const place_art = () => box.parentElement.append(art);
  document.readyState === 'loading' ? addEventListener('DOMContentLoaded', place_art) : place_art();
  // one colour for each hash digit: 0 black up to 9 white, then a to f
  const digitColours = ['#000000', '#8b4513', '#e53935', '#fb8c00', '#fdd835', '#43a047', '#1e88e5', '#8e24aa', '#9e9e9e', '#ffffff',
    '#ff80ab', '#00e5ff', '#c6ff00', '#1a237e', '#00897b', '#c9a227'];
  const digitNames = ['black', 'brown', 'red', 'orange', 'yellow', 'green', 'blue', 'purple', 'grey', 'white', 'pink', 'cyan', 'lime', 'navy', 'teal', 'gold'];
  const key = make('div', {className: 'qu-art-key', hidden: true});
  digitColours.forEach((col, i) => { const s = make('span', {textContent: i.toString(16) + ' ' + digitNames[i]}); s.style.setProperty('--c', col); key.append(s); });
  const full10 = make('details', {hidden: true}), head = make('summary'), text = make('textarea', {readOnly: true, rows: 8, spellcheck: false});
  text.setAttribute('aria-label', 'The hash'); full10.append(head, text); art.append(key, full10);
  let artName = '';
  // the picture is shown big (each square 14 points wide, scroll to look around); a tap shows all of it, another one big again
  const frame = make('div', {className: 'qu-art-frame', hidden: true});
  artCv.before(frame); frame.append(artCv);
  let squares = 0, large = true;
  function show(big) { large = big; artCv.style.width = big ? Math.max(squares * 14, frame.clientWidth) + 'px' : '100%'; artCv.style.cursor = big ? 'zoom-out' : 'zoom-in'; }
  artCv.onclick = e => {
    const r = artCv.getBoundingClientRect(), x = (e.clientX - r.left) / r.width, y = (e.clientY - r.top) / r.height;
    show(!large);
    if (large) { frame.scrollLeft = x * artCv.clientWidth - frame.clientWidth / 2; frame.scrollTop = y * artCv.clientHeight - frame.clientHeight / 2; }
  };
  async function paint() {
    if (!wall.length) { artNote.textContent = 'No forums read yet: try again in a minute.'; return; }
    // the massive hash: the SHA-512 of every forum ("name:new topics" and a random salt), all joined in a random order
    const list = wall.map(d => [d, Math.random()]).sort((x, y) => x[1] - y[1]).map(x => x[0]);
    const salt = Array.from(crypto.getRandomValues(new Uint8Array(8)), b => b.toString(16).padStart(2, '0')).join('');
    const parts = await Promise.all(list.map(d => crypto.subtle.digest('SHA-512', new TextEncoder().encode(salt + ':' + d[0] + ':' + d[1]))));
    const digits = parts.map(p => Array.from(new Uint8Array(p), b => b.toString(16).padStart(2, '0')).join('')).join('');
    // each digit is one square, left to right, top to bottom
    const cols = Math.ceil(Math.sqrt(digits.length * 1.6)), rows = Math.ceil(digits.length / cols), cell = Math.max(12, Math.floor(3200 / cols));
    artCv.width = cols * cell; artCv.height = rows * cell;
    const c = artCv.getContext('2d');
    c.fillStyle = '#0b0f24'; c.fillRect(0, 0, artCv.width, artCv.height);
    for (let i = 0; i < digits.length; i++) { c.fillStyle = digitColours[parseInt(digits[i], 16)]; c.fillRect(i % cols * cell, Math.floor(i / cols) * cell, cell, cell); }
    artName = digits.slice(0, 8);
    squares = cols; frame.hidden = false; show(true);
    text.value = digits; head.textContent = 'The hash: ' + digits.slice(0, 18) + '… (' + num(digits.length) + ' digits)';
    artNote.textContent = num(list.length) + ' forums became one massive hash with ' + num(digits.length) + ' digits. Every digit is one square.';
    artCv.hidden = false; artSave.hidden = false; key.hidden = false; full10.hidden = false; artNew.textContent = '🎲 Another one';
    artCv.setAttribute('aria-label', 'Picture of a hash with ' + digits.length + ' digits, one coloured square each');
  }
  artNew.onclick = paint;
  artSave.onclick = () => artCv.toBlob(b => { const l = make('a', {href: URL.createObjectURL(b), download: 'flowsearch-forums-' + artName + '.png'}); l.click(); setTimeout(() => URL.revokeObjectURL(l.href), 5000); });
  document.head.append(make('style', {textContent: `
.qu-art{margin-bottom:16px}.qu-art-frame{max-height:90vh;overflow:auto;border-radius:14px;margin-top:12px;background:#0b0f24}.qu-art canvas{display:block;height:auto;image-rendering:pixelated}
.qu-art-key{display:flex;flex-wrap:wrap;gap:12px;margin-top:12px;font-size:12.5px;color:var(--dim)}.qu-art-key[hidden]{display:none}.qu-art-key span::before{content:"";display:inline-block;width:13px;height:13px;border-radius:3px;margin-right:6px;vertical-align:-2px;background:var(--c);border:1px solid rgba(128,128,128,.6)}
.qu-art details{margin-top:12px}.qu-art summary{cursor:pointer;font-size:13.5px;overflow-wrap:anywhere}.qu-art textarea{width:100%;box-sizing:border-box;margin-top:8px;border-radius:12px;border:1px solid rgba(128,128,128,.35);background:rgba(128,128,128,.1);color:inherit;padding:10px;font:12px ui-monospace,monospace;word-break:break-all}.qu-art-row{display:flex;gap:10px;margin-top:12px;flex-wrap:wrap}
.qu-art-row button{border:0;border-radius:99px;padding:10px 20px;font:700 14px system-ui,sans-serif;cursor:pointer;background:var(--acc);color:var(--acc-ink)}.qu-art-row button+button{background:rgba(128,128,128,.22);color:inherit}`}));

  full.hidden = !box.requestFullscreen;
  full.onclick = () => document.fullscreenElement ? document.exitFullscreen() : box.requestFullscreen();
  if (window.quLast) window.quGalaxy(window.quLast);
  requestAnimationFrame(draw);
})();
