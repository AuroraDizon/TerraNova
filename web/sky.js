/* The night sky: a milky way, coloured stars as points of light, and falling stars. In the small
   windows it stands still, so that a timer left open costs nothing. */
{
  const c = document.querySelector("#sky"), g = c.getContext("2d"), R = Math.random;
  const tints = ["255,255,255", "255,244,220", "220,232,255", "255,226,180", "200,215,255"];
  const calm = still || page !== "main";
  let W = 0, H = 0, d = 1, band, stars = [], falls = [], last = 0;
  function cloud(k, x, y, r, col, a){
    const q = k.createRadialGradient(x, y, 0, x, y, r);
    q.addColorStop(0, `rgba(${col},${a})`); q.addColorStop(1, `rgba(${col},0)`);
    k.fillStyle = q; k.beginPath(); k.arc(x, y, r, 0, 6.283); k.fill();
  }
  function paintBand(){
    const b = document.createElement("canvas"), k = b.getContext("2d"), len = Math.hypot(W, H);
    b.width = W; b.height = H; k.translate(W * .5, H * .45); k.rotate(-.5);
    for (let i = 0; i < 90; i++) cloud(k, (R() - .5) * len, (R() - .5) * R() * .28 * H, 40 + R() * 160, R() < .55 ? "150,160,220" : R() < .6 ? "200,150,90" : "170,120,200", .05 + R() * .05);
    for (let i = W * H / 260; i > 0; i--) {
      const s = R() < .9 ? .7 : 1.2;
      k.fillStyle = `rgba(255,255,255,${.15 + R() * .45})`; k.fillRect((R() - .5) * len, ((R() + R() + R()) / 3 - .5) * H * .55, s, s);
    }
    for (let i = 0; i < 26; i++) cloud(k, (R() - .5) * len * .8, (R() - .5) * H * .05, 30 + R() * 90, "4,5,12", .22);
    return b;
  }
  function reset(){
    d = Math.min(devicePixelRatio || 1, 2);
    W = innerWidth; H = innerHeight; c.width = W * d; c.height = H * d;
    band = paintBand(); falls = [];
    stars = Array.from({length: Math.round(W * H / 1900)}, () => ({x: R() * W, y: R() * H, r: R() ** 5 * .95 + .3, p: R() * 6.3, s: .3 + R() * 1.6, c: tints[R() * 5 | 0]}));
  }
  function fall(){
    const dir = R() < .7 ? 1 : -1, sp = 5 + R() * 7;
    return {x: dir > 0 ? R() * W * .7 : W * (.3 + R() * .7), y: R() * H * .35 - 20, vx: dir * sp * (.55 + R() * .3), vy: sp * (.6 + R() * .3), life: 1, len: 10 + R() * 16, w: .8 + R() * 1.4};
  }
  function dot(x, y, r, col, a){ g.fillStyle = `rgba(${col},${a})`; g.beginPath(); g.arc(x, y, r, 0, 6.283); g.fill(); }
  function glow(x, y, r, col, a){
    const q = g.createRadialGradient(x, y, 0, x, y, r);
    q.addColorStop(0, `rgba(${col},${a})`); q.addColorStop(.3, `rgba(${col},${a * .28})`); q.addColorStop(1, `rgba(${col},0)`);
    g.fillStyle = q; g.fillRect(x - r, y - r, r * 2, r * 2);
  }
  function draw(t){
    const dt = last ? Math.min(100, t - last) / 16.67 : 1; last = t;
    g.setTransform(d, 0, 0, d, 0, 0); g.clearRect(0, 0, W, H); g.drawImage(band, 0, 0);
    for (const s of stars) {
      const a = calm ? .75 : .65 + .35 * Math.sin(s.p + t / 1000 * s.s);
      dot(s.x, s.y, s.r, s.c, a);
      if (s.r > .85) glow(s.x, s.y, s.r * 6, s.c, a * .22);
    }
    if (calm) return;
    if (falls.length < 4 && R() < .018 * dt) falls.push(fall());
    for (const f of falls) {
      const x = f.x - f.vx * f.len, y = f.y - f.vy * f.len, q = g.createLinearGradient(f.x, f.y, x, y);
      q.addColorStop(0, `rgba(255,248,230,${f.life})`); q.addColorStop(.25, `rgba(230,200,140,${f.life * .5})`); q.addColorStop(1, "rgba(200,170,120,0)");
      g.strokeStyle = q; g.lineWidth = f.w; g.lineCap = "round"; g.beginPath(); g.moveTo(f.x, f.y); g.lineTo(x, y); g.stroke();
      dot(f.x, f.y, f.w * .7, "255,250,240", f.life * .9); glow(f.x, f.y, f.w * 7, "255,235,200", f.life * .3);
      f.x += f.vx * dt; f.y += f.vy * dt; f.life -= .011 * dt;
    }
    falls = falls.filter(f => f.life > 0);
    requestAnimationFrame(draw);
  }
  let timer;
  addEventListener("resize", () => {
    clearTimeout(timer); timer = setTimeout(() => { reset(); if (calm) draw(0); }, 150);
  });
  // when the graphics card starts anew, the browser forgets the pictures and the scale
  c.addEventListener("contextrestored", () => { reset(); if (calm) draw(0); });
  reset(); requestAnimationFrame(draw);
}
