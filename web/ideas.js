/* Loose ideas, newest first. */
{
  const box = $("#idea"), list = $("#list");
  let ideas = [], now = null;
  const keep = keeper(() => ["idea", {id: now.id, text: now.text, made: now.made}]);
  const fresh = () => ({id: Date.now().toString(36) + Math.random().toString(36).slice(2, 8), text: "", made: Date.now() / 1000 | 0, at: 0});
  const name = i => i.text.trim().split("\n")[0].slice(0, 80) || "New idea";
  const date = s => new Date(s * 1000).toLocaleDateString(undefined, {day: "numeric", month: "long", year: "numeric"});

  function draw(){
    list.replaceChildren(...ideas.map(i => {
      const li = document.createElement("li"), b = document.createElement("button"), s = document.createElement("small");
      b.type = "button"; b.textContent = name(i); s.textContent = date(i.made); b.append(s);
      b.setAttribute("aria-current", i === now); b.onclick = () => pick(i);
      li.append(b); return li;
    }));
    $("#made").textContent = "Started " + date(now.made);
  }
  async function pick(i, focus = true){
    await keep.now();
    if (now && now !== i && !now.text.trim()) ideas = ideas.filter(x => x !== now); // an empty page isn't an idea
    now = i; box.value = i.text; draw();
    if (focus) box.focus();
  }
  function start(){
    if (!now?.text.trim() && now) { box.focus(); return; }
    const i = fresh(); ideas.unshift(i); pick(i);
  }
  box.oninput = () => { now.text = box.value; keep.changed(); const b = $("[aria-current=true]", list); if (b) b.firstChild.data = name(now); };
  $("#new").onclick = start;
  $("#drop").onclick = async () => {
    const was = now, at = ideas.indexOf(now);
    if (!was.text.trim()) return;
    await keep.now();
    try { await ask("idea-drop?id=" + was.id); } catch (e) { say(e.message, 9000); return; }
    ideas.splice(at, 1);
    if (!ideas.length) ideas.push(fresh());
    now = null; await pick(ideas[Math.min(at, ideas.length - 1)], false);
    const p = $("#say"); say("Deleted. ", 9000);
    const undo = document.createElement("button"); undo.type = "button"; undo.textContent = "Bring it back"; p.append(undo);
    undo.onclick = async () => { say(""); ideas.splice(at, 0, was); now = was; keep.changed(); await keep.now(); if (!ideas.some(x => x !== was && x.text)) ideas = [was]; now = null; pick(was); };
  };
  ask("writing").then(j => {
    ideas = j.ideas.sort((a, b) => b.made - a.made);
    if (!ideas.length) ideas.push(fresh());
    pick(ideas[0]);
  }).catch(e => say(e.message, 0));
}
