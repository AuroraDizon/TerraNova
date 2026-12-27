const $ = (s, el = document) => el.querySelector(s);
const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
const page = document.body.dataset.page;

function icon(d, fill){ return `<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="${fill ? "currentColor" : "none"}" stroke="${fill ? "none" : "currentColor"}" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`; }
const icons = {
  pin: icon('<path d="M9 3.5h6l-.8 6 3.3 3.5H6.5L9.8 9.500zM12 13v7.5"/>'),
  pop: icon('<path d="M13.500 4.500h6v6M19 5l-7.500 7.500M10 5.500H6A1.500 1.500 0 0 0 4.500 7v11A1.500 1.500 0 0 0 6 19.500h11a1.500 1.500 0 0 0 1.500-1.500v-4"/>'),
  charts: icon('<path d="M4 20h16M7 16.500v-5M12 16.500v-10M17 16.500v-7"/>'),
  ideas: icon('<path d="M9.500 18.500h5M10.500 21h3M8.700 15.300c0-1.600-2.700-2.800-2.700-6.100a6 6 0 0 1 12 0c0 3.300-2.700 4.500-2.700 6.100z"/>'),
  hansei: icon('<path d="M12 6.500C10.500 5 8 4.500 4.500 4.500v13c3.500 0 6 .5 7.500 2 1.500-1.500 4-2 7.500-2v-13c-3.500 0-6 .5-7.500 2zM12 6.500v13"/>'),
  plus: icon('<path d="M12 5.500v13M5.500 12h13"/>'),
  back: icon('<path d="M14.500 5.500 8 12l6.500 6.500"/>'), next: icon('<path d="M9.500 5.500 16 12l-6.500 6.500"/>'),
  play: icon('<path d="M8 5.200v13.600a.6.6 0 0 0 .92.500l10.600-6.800a.6.6 0 0 0 0-1L8.920 4.700A.6.6 0 0 0 8 5.200z"/>', true),
  pause: icon('<rect x="6.500" y="5" width="3.800" height="14" rx="1"/><rect x="13.700" y="5" width="3.800" height="14" rx="1"/>', true),
  again: icon('<path d="M5 12a7 7 0 1 0 2.300-5.200M5 4.500v3.800h3.800"/>'),
  cup: icon('<path d="M5 9h11v5a5 5 0 0 1-5 5h-1a5 5 0 0 1-5-5zM16 10.500h1.500a2.250 2.250 0 0 1 0 4.500H16M8.500 3.500v2.500M12.500 3.500v2.500"/>'),
  tag: icon('<path d="M4.500 5.500v6.300l8.200 8.200 6.800-6.800-8.200-8.200H5a.5.5 0 0 0-.5.5z"/><circle cx="8.500" cy="9" r="1.100"/>'),
  note: icon('<circle cx="7.500" cy="17" r="2.700"/><circle cx="16.700" cy="15" r="2.700"/><path d="M10.200 17V6l9.200-2v11"/>'),
  bell: icon('<path d="M6.500 16.500V11a5.500 5.500 0 0 1 11 0v5.500l1.500 1.500H5zM10.500 20.500h3"/>'),
  mute: icon('<path d="M8 7.200A5.500 5.500 0 0 1 17.500 11v5.500M6.500 11v5.500L5 18h13M10.500 20.500h3M4.500 4.500l15 15"/>'),
};
for (const el of document.querySelectorAll("[data-icon]")) el.insertAdjacentHTML("afterbegin", icons[el.dataset.icon]);

let sayTimer;
function say(text, ms = 4000){
  const box = $("dialog[open]") || document.body;
  if ($("#say").parentNode !== box) box.append($("#say")); // an open dialog would cover it
  $("#say").textContent = text;
  clearTimeout(sayTimer);
  if (ms) sayTimer = setTimeout(() => $("#say").textContent = "", ms);
}

async function ask(what, body, more){
  let r, j = {};
  try { r = await fetch("/api/" + what, {method: "POST", body, ...more}); j = await r.json(); }
  catch { throw Error("Terra Nova has stopped. Close this window and open Terra Nova again."); }
  if (!r.ok) throw Error(j.error);
  return j;
}
const tell = (what, body) => ask(what, body).catch(e => say(e.message, 9000));

/* What Terra Nova knows; it sends this again whenever something changes. */
let state = null;
const watchers = [];
function watch(fn){ watchers.push(fn); if (state) fn(state); }
{
  const line = new SharedWorker("/live.js").port;
  line.onmessage = e => { state = JSON.parse(e.data); if (state.leaving || page === "timer" && !state.timerOn) return close(); for (const fn of watchers) fn(state); };
}

/* Windows of their own, and staying on top of other apps. */
const sizes = {timer: [400, 640], charts: [1000, 800], ideas: [860, 640], hansei: [780, 780]};
async function pop(win){
  try {
    const j = await ask("pop?win=" + win), [w, h] = sizes[win];
    if (!j.already) open("/" + win, "terranova-" + win, `popup,width=${w},height=${h},left=${screenX + Math.max(0, (outerWidth - w) / 2 | 0)},top=${screenY + 40}`);
  } catch (e) { say(e.message, 9000); }
}
document.addEventListener("click", e => {
  const b = e.target.closest("[data-pop],[data-pin]");
  if (!b) return;
  if (b.dataset.pop) pop(b.dataset.pop);
  else {
    const on = !state?.pins[page];
    tell(`pin?win=${page}&on=${+on}`);
    say(on ? "This window now stays on top of other apps." : "Other apps can cover this window again.", 2500);
  }
});
addEventListener("DOMContentLoaded", () => watch(s => { // when every button is there
  for (const b of document.querySelectorAll("[data-pin]")) {
    b.setAttribute("aria-pressed", !!s.pins[page]);
    b.title = s.pins[page] ? "On top of other apps. Click to stop." : "Keep this window on top of other apps";
  }
}));

const two = n => String(n).padStart(2, "0");
function clock(secs){ // 45:00, or 1:05:00
  secs = Math.max(0, Math.ceil(secs - .05));
  const h = secs / 3600 | 0, m = secs / 60 % 60 | 0;
  return (h ? h + ":" + two(m) : m) + ":" + two(secs % 60);
}
function spell(secs){ // 1 h 5 min
  const m = Math.round(secs / 60), h = m / 60 | 0;
  return h ? h.toLocaleString() + " h" + (m % 60 ? " " + m % 60 + " min" : "") : m + " min";
}
const left = t => t.running ? Math.max(0, (t.end - Date.now()) / 1000) : t.left;
if (page === "main" || page === "timer") addEventListener("contextmenu", e => e.preventDefault());
