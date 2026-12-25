/* Saving while you write. Each box gives its own way to save; what's typed is sent after a short
   rest, and when the window is left or closed. */
function keeper(send){
  const el = $(".saved");
  let timer, waiting = false, line = Promise.resolve();
  async function go(closing){
    clearTimeout(timer);
    if (!waiting) return line;
    waiting = false;
    const [what, body] = send();
    // one after another, so an older text can't land on top of a newer one
    const job = () => ask(what, JSON.stringify(body), closing && {keepalive: true}).then(() => { if (!waiting) el.textContent = "Saved"; },
      e => { waiting = true; el.textContent = "Not saved"; say(e.message + " Your text is still here.", 0); timer = setTimeout(go, 5000); });
    return line = closing ? job() : line.then(job);
  }
  addEventListener("pagehide", () => go(true));
  addEventListener("blur", () => go());
  return {
    changed(){ waiting = true; el.textContent = ""; clearTimeout(timer); timer = setTimeout(go, 600); },
    now: () => go(),
  };
}
