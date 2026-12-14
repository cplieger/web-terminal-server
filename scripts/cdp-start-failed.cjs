// CDP live-verify: a session whose process cannot start raises the danger toast
// "Could not start the terminal", and its words reach the assertive live region.
// app.js maps web-terminal-ui's toast severity onto @cplieger/ui's kind, which
// alone picks the region, so this fails when that mapping goes missing.
// Server: LISTEN_ADDR=:7681 SESSION_CMD=/nonexistent/web-terminal-server-cdp ./web-terminal-server-bin
// Zero deps. Exit 0 = PASS, non-zero = FAIL. Usage: node scripts/cdp-start-failed.cjs
const CDP = process.env.CDP_URL || "http://127.0.0.1:9222";
const URL = process.env.WT_URL || "http://127.0.0.1:7681/";
const WAIT_MS = Number(process.env.WAIT_MS || 15000);

function rpc(ws, id, method, params) {
  return new Promise((resolve, reject) => {
    const onMsg = (ev) => {
      let m;
      try { m = JSON.parse(ev.data); } catch { return; }
      if (m.id === id) {
        ws.removeEventListener("message", onMsg);
        m.error ? reject(new Error(method + ": " + JSON.stringify(m.error))) : resolve(m.result);
      }
    };
    ws.addEventListener("message", onMsg);
    ws.send(JSON.stringify({ id, method, params }));
  });
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// Installed before the page's own scripts: a live region is emptied and
// rewritten on every message, so only a record of each write shows what was said.
// One write can surface as several mutations, so a region is noted once per callback.
const RECORDER = `(() => {
  const said = [];
  new MutationObserver((ms) => {
    const regions = new Set();
    const note = (n) => {
      const el = n.nodeType === 1 ? n : n.parentElement;
      const region = el?.closest('[aria-live]:not([aria-live="off"])');
      if (region) regions.add(region);
    };
    for (const m of ms) { note(m.target); m.addedNodes.forEach(note); }
    for (const region of regions) {
      const text = (region.textContent || '').trim();
      if (text !== '') said.push({ politeness: region.getAttribute('aria-live'), text });
    }
  }).observe(document, { subtree: true, childList: true, characterData: true });
  window.__wtSaid = said;
})();`;

(async () => {
  const target = await fetch(`${CDP}/json/new?about:blank`, { method: "PUT" }).then((r) => r.json());
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((res, rej) => { ws.addEventListener("open", res); ws.addEventListener("error", rej); });
  let id = 0;
  const ev = async (expression) => {
    const r = await rpc(ws, ++id, "Runtime.evaluate", { expression, returnByValue: true });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text);
    return r.result.value;
  };
  const checks = {};
  const check = (label, pass) => { checks[label] = pass; console.log(`${pass ? "PASS" : "FAIL"}  ${label}`); };

  await rpc(ws, ++id, "Page.enable", {});
  await rpc(ws, ++id, "Runtime.enable", {});
  await rpc(ws, ++id, "Page.addScriptToEvaluateOnNewDocument", { source: RECORDER });
  await rpc(ws, ++id, "Page.navigate", { url: URL });
  await rpc(ws, ++id, "Page.bringToFront", {}).catch(() => {});

  console.log("=== a session that cannot start raises a danger toast, said assertively ===");
  const TOAST = `[...document.querySelectorAll('.cp-toast-slot:not([data-cp-leaving]) .cp-toast')]
    .find((t) => (t.querySelector('.cp-toast-text strong')?.textContent ?? '').startsWith('Could not start the terminal'))`;
  let shown = null;
  for (let waited = 0; waited < WAIT_MS && shown === null; waited += 250) {
    await sleep(250);
    shown = await ev(`(() => { const t = ${TOAST}; return t ? { kind: t.dataset.kind } : null; })()`);
  }
  // Past announce's 100 ms pause.
  await sleep(1000);
  const said = await ev(`window.__wtSaid.filter((s) => s.text.includes('Could not start the terminal'))`);
  console.log(JSON.stringify({ toast: shown, said }));
  check("the \"Could not start the terminal\" toast is shown", shown !== null);
  check("the toast is a danger toast", shown !== null && shown.kind === "danger");
  check("its words reached the assertive live region", said.some((s) => s.politeness === "assertive"));
  check("its words reached no polite live region", !said.some((s) => s.politeness === "polite"));

  const ok = Object.values(checks).every(Boolean);
  console.log(ok ? "\nSTART-FAILED VERIFY: PASS" : "\nSTART-FAILED VERIFY: FAIL");
  ws.close();
  await fetch(`${CDP}/json/close/${target.id}`).catch(() => {});
  process.exit(ok ? 0 : 1);
})().catch((e) => { console.error("VERIFY ERROR:", e.message); process.exit(2); });
