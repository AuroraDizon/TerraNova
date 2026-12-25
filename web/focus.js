/* The timer: the hourglass, the time left, and a ring that fills. The same in the main window, behind
   the Earth, as in the window of its own. */
{
  const el = $("#focus"), out = page === "timer";
  el.innerHTML = `
  <header class="bar">
    ${out ? "" : `<button class="quiet" id="back" type="button">${icons.back}The planets</button>`}
    <span class="gap"></span>
    ${out ? "" : `<button class="quiet" data-pop="timer" type="button">${icons.pop}Pop out</button>`}
    <button class="quiet" data-pin type="button">${icons.pin}Stay on top</button>
  </header>
  <div class="stage"><div class="dial">
    <svg viewBox="0 0 400 400" aria-hidden="true">
      <defs>
        <linearGradient id="metal" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#f3dcae"/><stop offset=".3" stop-color="#8d6a38"/><stop offset=".5" stop-color="#e9c988"/><stop offset=".72" stop-color="#6d4f28"/><stop offset="1" stop-color="#d9b676"/></linearGradient>
        <linearGradient id="violet" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#c9a4ff"/><stop offset="1" stop-color="#7a45d6"/></linearGradient>
      </defs>
      <circle class="ticks" cx="200" cy="200" r="178" pathLength="600"/><circle class="ticks five" cx="200" cy="200" r="176" pathLength="600"/>
      <circle class="rail" cx="200" cy="200" r="192"/>
      <g transform="rotate(-90 200 200)"><circle class="gone glow" cx="200" cy="200" r="192" pathLength="1000"/><circle class="gone" cx="200" cy="200" r="192" pathLength="1000"/><g id="bead"><circle cx="392" cy="200" r="9" fill="#b98cff" opacity=".28"/><circle cx="392" cy="200" r="4.500" fill="#f1e6ff"/></g></g>
    </svg>
    <canvas></canvas>
    <button class="time" type="button" title="Click to change the time"><span role="timer"></span></button><button class="what" type="button"></button>
  </div></div>
  <div class="keys">
    <button id="less" class="round" type="button" title="5 minutes less" aria-label="5 minutes less">−5</button>
    <button id="play" class="round" type="button"></button>
    <button id="more" class="round" type="button" title="5 minutes more" aria-label="5 minutes more">+5</button>
  </div>
  <div class="chips">
    <button class="quiet" id="project" type="button">${icons.tag}<span></span></button>
    <button class="quiet" id="break" type="button">${icons.cup}<span></span></button>
    <button class="quiet" id="sounds-open" type="button">${icons.note}Sounds</button>
    <button class="quiet" id="again" type="button">${icons.again}<span></span></button>
  </div>
  <nav class="chips links" aria-label="More">
    <button class="quiet" data-pop="charts" type="button">${icons.charts}Charts</button>
    <button class="quiet" data-pop="ideas" type="button">${icons.ideas}Ideas</button>
    <button class="quiet" data-pop="hansei" type="button">${icons.hansei}Hansei</button>
  </nav>
  <div id="lengths" class="sheet" popover>
    <h2>How long?</h2><p></p>
    <div class="picks">${[30, 45, 60, 90].map(m => `<button type="button" data-long="${m}">${m === 60 ? "1 hour" : m === 90 ? "1½ hours" : m + " min"}</button>`).join("")}</div>
    <form class="row"><input id="minutes" type="number" min="1" max="600" step="1" placeholder="Minutes" aria-label="Minutes"><button class="bright">Set</button></form>
  </div>
  <div id="projects" class="sheet" popover>
    <h2>What are you working on?</h2>
    <ul></ul>
    <form class="row"><input id="other" type="text" maxlength="60" placeholder="Something else" aria-label="Something else" autocomplete="off"><button class="bright">Use it</button></form>
  </div>
  <div id="breaks" class="sheet" popover>
    <h2>Add a break</h2><p></p>
    <div class="picks">${[[5, "5 min"], [15, "15 min"], [30, "30 min"], [60, "1 hour"]].map(([m, t]) => `<button type="button" data-min="${m}">${t}</button>`).join("")}</div>
    <div class="row"><button type="button" id="no-break">No break</button><button type="button" id="now-break" class="bright">Take it now</button></div>
  </div>
  <div id="sounds" class="sheet" popover>
    <div class="head"><h2>Sounds</h2><button type="button" id="hush" class="round"></button></div>
    <ul>${[["song", ""], ["rain", "Rain"], ["river", "Running river"], ["forest", "Rustling forest"], ["night", "Night, with owls"], ["fire", "Soft fire"], ["crackle", "Crackling fire"], ["bells", "Meditation bells"], ["heart", "Heartbeat"], ["white", "White noise"]].map(([id, name]) =>
      `<li data-sound="${id}"><button type="button" class="pick"><i></i><span>${name}</span></button>${id === "song" ? `<button type="button" id="song-choose" class="small"></button>` : ""}<input type="range" min="0" max="100" aria-label="${name || "Your song"}, volume"></li>`).join("")}</ul>
    <label class="tick"><input id="timed" type="checkbox"> Start and stop with the timer</label>
    <label class="tick"><input id="chime" type="checkbox"> Chime when the time is up</label>
  </div>`;

  const glass = new Hourglass($("canvas", el)), time = $(".time span", el), what = $(".what", el), gone = el.querySelectorAll(".gone");
  let t, before, listed;
  const put = (node, s) => { if (node.textContent !== s) node.textContent = s; };

  function tick(){
    if (!t) return;
    const l = left(t), part = t.total ? Math.min(1, l / t.total) : 0;
    put(time, clock(l));
    time.parentNode.classList.toggle("long", l >= 3600);
    for (const c of gone) c.style.strokeDasharray = `${(1 - part) * 1000} 1000`;
    $("#bead").style.transform = `rotate(${(1 - part) * 360}deg)`;
    glass.set(part, t.running);
  }
  function show(s){
    t = s.timer;
    const rest = t.phase === "break";
    const fresh = t.ready || t.running && t.left === t.total; // full again
    if (before && fresh && !t.done && (before.done || !before.ready && t.ready) && glass.top < .995) glass.turn(1).then(tick);
    before = t;
    el.classList.toggle("rest", rest); el.classList.toggle("running", t.running);
    put(what, t.done ? "Done. " + spell(t.total) + " of focus" : rest ? "Break" : t.slept ? "Paused: the computer slept" : t.running ? t.project || "Focus" : t.ready ? "Change the time" : "Paused");
    const play = $("#play"); play.innerHTML = t.running ? icons.pause : icons.play;
    play.title = t.running ? "Pause" : "Play"; play.setAttribute("aria-label", play.title);
    what.disabled = !t.ready; what.classList.toggle("link", t.ready);
    put($("#lengths p"), rest ? "This is only for the break you're on." : t.ready || t.done ? "It stays this way until you change it." : "This changes the time you're on now, too. What you've worked so far still counts.");
    for (const b of el.querySelectorAll("[data-long]")) b.setAttribute("aria-pressed", (t.done ? t.length : t.total) === b.dataset.long * 60);
    put($("#project span"), t.project || "Choose a project"); $("#project").classList.toggle("on", !!t.project); $("#project").title = t.project;
    const names = JSON.stringify([t.project, t.projects]);
    if (names !== listed) {
      listed = names;
      $("#projects ul").replaceChildren(...["", ...t.projects].map(n => {
        const li = document.createElement("li"), b = document.createElement("button"), s = document.createElement("span");
        b.type = "button"; b.className = "pick"; b.setAttribute("aria-pressed", n === t.project);
        s.textContent = n || "No project"; b.append(document.createElement("i"), s); b.onclick = () => choose(n);
        li.append(b); return li;
      }));
    }
    put($("#break span"), t.break ? spell(t.break).replace(/^1 h$/, "1 hour") + " break after this" : "Add a break");
    $("#break").hidden = rest; $("#break").classList.toggle("on", !!t.break);
    put($("#again span"), rest ? "End the break" : "Start over"); $("#again").disabled = t.ready;
    put($("#breaks p"), t.ready || t.done ? "There are no breaks unless you add one. It starts by itself after your next focus time, or right now." : "There are no breaks unless you add one. It starts by itself when this focus time is up.");
    for (const b of el.querySelectorAll("[data-min]")) b.setAttribute("aria-pressed", t.break === b.dataset.min * 60);
    $("#now-break").disabled = !t.break;

    const o = s.song;
    $("#sounds-open").classList.toggle("on", o.playing);
    $("#hush").innerHTML = o.playing ? icons.pause : icons.play; $("#hush").disabled = !o.any;
    $("#hush").title = o.playing ? "Pause the sounds" : "Play the sounds"; $("#hush").setAttribute("aria-label", $("#hush").title);
    for (const li of el.querySelectorAll("[data-sound]")) {
      const id = li.dataset.sound, on = !!o.on[id], range = $("input", li);
      $(".pick", li).setAttribute("aria-pressed", on);
      range.hidden = !on;
      if (document.activeElement !== range) range.value = o.volume[id];
      if (id === "song") { put($(".pick span", li), o.gone ? `I can't find “${o.name}”` : o.name || "Your own song, on repeat"); $(".pick", li).title = o.name; put($("#song-choose"), o.name ? "Change" : "Choose"); }
    }
    $("#timed").checked = o.timed; $("#chime").checked = t.sound;
    tick();
  }
  watch(show);
  setInterval(tick, 250);

  const press = {less: "timer?do=add&n=-300", more: "timer?do=add&n=300", again: "timer?do=reset", "no-break": "timer?do=break&n=0", "now-break": "timer?do=break-now"};
  for (const id in press) $("#" + id).onclick = () => { tell(press[id]); if (/-break/.test(id)) $("#" + id).closest(".sheet").hidePopover(); };
  const toggle = () => tell("timer?do=" + (t.running ? "pause" : "play"));
  $("#play").onclick = toggle;
  const lengths = () => { $("#minutes").value = ""; $("#lengths").showPopover(); };
  $(".time", el).onclick = what.onclick = lengths;
  const long = m => ask("length?n=" + Math.round(m * 60)).then(() => $("#lengths").hidePopover(), e => put($("#lengths p"), e.message)); // the message has to be in the box: it covers the rest
  for (const b of el.querySelectorAll("[data-long]")) b.onclick = () => long(b.dataset.long);
  $("#lengths form").onsubmit = e => { e.preventDefault(); if ($("#minutes").value) long($("#minutes").value); else $("#minutes").focus(); };
  function choose(name){ tell("project?name=" + encodeURIComponent(name)); $("#other").value = ""; $("#projects").hidePopover(); }
  $("#project").onclick = () => { $("#projects").showPopover(); $("#projects [aria-pressed=true]").focus({focusVisible: false}); };
  $("#projects form").onsubmit = e => { e.preventDefault(); if ($("#other").value.trim()) choose($("#other").value); else $("#other").focus(); };
  $("#break").onclick = () => $("#breaks").showPopover();
  for (const b of el.querySelectorAll("[data-min]")) b.onclick = () => tell("timer?do=break&n=" + b.dataset.min * 60).then(() => { if (!t.ready && !t.done) $("#breaks").hidePopover(); });
  $("#sounds-open").onclick = () => $("#sounds").showPopover();
  $("#hush").onclick = () => tell("song?do=" + (state.song.playing ? "pause" : "play"));
  const pickSong = () => tell("song?do=choose");
  $("#song-choose").onclick = pickSong;
  $("#timed").onchange = e => tell("song?do=timed&n=" + +e.target.checked);
  $("#chime").onchange = e => tell("timer?do=sound&n=" + +e.target.checked);
  for (const li of el.querySelectorAll("[data-sound]")) {
    const id = li.dataset.sound; let sending;
    $(".pick", li).onclick = () => id === "song" && (!state.song.name || state.song.gone) ? pickSong() : tell(`song?do=${state.song.on[id] ? "off" : "on"}&id=${id}`);
    $("input", li).oninput = e => { clearTimeout(sending); sending = setTimeout(() => tell(`song?do=volume&id=${id}&n=${e.target.value}`), 60); };
  }
  addEventListener("keydown", e => {
    if (e.key !== " " || e.target.closest("button,input,textarea,dialog,[popover]") || !out && document.body.dataset.view !== "focus") return;
    e.preventDefault(); toggle();
  });
}
