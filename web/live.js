/* One line to Terra Nova for all its windows together: a browser only allows six at a time. */
const ports = new Set();
let last;
new EventSource("/api/live").onmessage = e => { last = e.data; for (const p of ports) p.postMessage(last); };
onconnect = e => { const p = e.ports[0]; ports.add(p); if (last) p.postMessage(last); };
