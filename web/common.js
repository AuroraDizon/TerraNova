const $ = (s, el = document) => el.querySelector(s);
const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
const page = document.body.dataset.page;

function icon(d, fill){ return `<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="${fill ? "currentColor" : "none"}" stroke="${fill ? "none" : "currentColor"}" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`; }
const icons = {
  pin: icon('<path d="M9 3.5h6l-.8 6 3.3 3.5H6.5L9.8 9.500zM12 13v7.5"/>'),
  back: icon('<path d="M14.500 5.500 8 12l6.500 6.500"/>'), next: icon('<path d="M9.500 5.500 16 12l-6.500 6.500"/>'),
  plus: icon('<path d="M12 5.500v13M5.500 12h13"/>'),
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
  catch { throw Error("Solarium has stopped. Close this window and open Solarium again."); }
  if (!r.ok) throw Error(j.error);
  return j;
}
const tell = (what, body) => ask(what, body).catch(e => say(e.message, 9000));

/* What Solarium knows; it sends this again whenever something changes. */
let state = null;
const watchers = [];
function watch(fn){ watchers.push(fn); if (state) fn(state); }
{
  const line = new SharedWorker("/live.js").port;
  line.onmessage = e => { state = JSON.parse(e.data); if (state.leaving) return close(); for (const fn of watchers) fn(state); };
}

/* Staying on top of other apps. */
document.addEventListener("click", e => {
  if (!e.target.closest("[data-pin]")) return;
  const on = !state?.pins[page];
  tell(`pin?win=${page}&on=${+on}`);
  say(on ? "This window now stays on top of other apps." : "Other apps can cover this window again.", 2500);
});
addEventListener("DOMContentLoaded", () => watch(s => { // when every button is there
  for (const b of document.querySelectorAll("[data-pin]")) {
    b.setAttribute("aria-pressed", !!s.pins[page]);
    b.title = s.pins[page] ? "On top of other apps. Click to stop." : "Keep this window on top of other apps";
  }
}));

addEventListener("contextmenu", e => e.preventDefault());
