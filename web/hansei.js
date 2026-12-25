/* Looking back on the week: one page for each, from Monday to Sunday. */
{
  const boxes = ["well", "not", "change"].map(id => $("#" + id));
  const key = d => `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`;
  const add = (d, n) => new Date(d.getFullYear(), d.getMonth(), d.getDate() + n);
  const monday = d => add(d, -((d.getDay() + 6) % 7));
  const say2 = (d, more) => d.toLocaleDateString(undefined, {day: "numeric", month: "long", ...more});
  let weeks = {}, at = monday(new Date()), time = [];
  const keep = keeper(() => ["hansei?week=" + key(at), weeks[key(at)]]);

  function show(){
    const w = weeks[key(at)] || {}, end = add(at, 6), before = weeks[key(add(at, -7))]?.change?.trim();
    for (const b of boxes) { b.value = w[b.id] || ""; fit(b); }
    $("#week").textContent = `${say2(at)} to ${say2(end, {year: "numeric"})}`;
    $("#next").disabled = add(at, 7) > new Date();
    $("#before").hidden = !before; $("#before span").textContent = before || "";
    $(".saved").textContent = "";
    const a = at / 1000, b = add(at, 7) / 1000;
    let sum = 0; for (const e of time) if (!e.w) sum += Math.max(0, Math.min(b, e.s + e.n) - Math.max(a, e.s));
    $("#worked").textContent = sum >= 60 ? `You focused for ${spell(sum)} this week.` : "";
  }
  function fit(b){ b.style.height = "auto"; b.style.height = b.scrollHeight + 2 + "px"; }
  for (const b of boxes) b.oninput = () => { (weeks[key(at)] ||= {well: "", not: "", change: ""})[b.id] = b.value; fit(b); keep.changed(); };
  const go = async n => { await keep.now(); at = add(at, n); show(); };
  $("#prev").onclick = () => go(-7); $("#next").onclick = () => go(7);
  addEventListener("resize", () => boxes.forEach(fit));
  Promise.all([ask("writing"), ask("time"), document.fonts.ready]).then(([j, t]) => { weeks = j.hansei; time = t.entries; show(); $("#well").focus(); }).catch(e => say(e.message, 0));
}
