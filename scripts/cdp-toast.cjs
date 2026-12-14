// CDP live-verify: the terminal's toasts and screen-reader announcements reach
// the page. The terminal raises neither on its own; app.js hands createTerminal
// @cplieger/ui's toast and announce, so this fails when that wiring, the ui
// modules, their stylesheet, the assets it loads or the CSP that admits them
// goes missing.
// Server: LISTEN_ADDR=:7681 SESSION_CMD="sh scripts/emit-fixture.sh" ./web-terminal-server-bin
// Zero deps. Exit 0 = PASS, non-zero = FAIL. Usage: node scripts/cdp-toast.cjs
const CDP = process.env.CDP_URL || "http://127.0.0.1:9222";
const URL = process.env.WT_URL || "http://127.0.0.1:7681/";
const SETTLE_MS = Number(process.env.SETTLE_MS || 8000);
// Past announce's 100 ms pause and the toast's 560 ms entrance.
const STEP_MS = 1000;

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
  const titles = [];
  const csp = [];
  addEventListener('securitypolicyviolation', (e) => csp.push(e.violatedDirective + ' ' + e.blockedURI));
  new MutationObserver((ms) => {
    const regions = new Set();
    let toasts = false;
    const note = (n) => {
      const el = n.nodeType === 1 ? n : n.parentElement;
      const region = el?.closest('[aria-live]:not([aria-live="off"])');
      if (region) regions.add(region);
      toasts ||= el?.closest('.cp-toaster') != null;
    };
    for (const m of ms) { note(m.target); m.addedNodes.forEach(note); }
    for (const region of regions) {
      const text = (region.textContent || '').trim();
      if (text !== '') said.push({ politeness: region.getAttribute('aria-live'), text });
    }
    if (toasts) {
      for (const t of document.querySelectorAll('.cp-toast-text strong')) {
        const title = t.textContent ?? '';
        if (title.startsWith('Pasting:') && !titles.includes(title)) titles.push(title);
      }
    }
  }).observe(document, { subtree: true, childList: true, characterData: true });
  window.__wtSaid = said;
  window.__wtTitles = titles;
  window.__wtCsp = csp;
})();`;

(async () => {
  const target = await fetch(`${CDP}/json/new?about:blank`, { method: "PUT" }).then((r) => r.json());
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((res, rej) => { ws.addEventListener("open", res); ws.addEventListener("error", rej); });
  let id = 0;
  const errors = [];
  const failedLoads = [];
  ws.addEventListener("message", (ev) => {
    let m;
    try { m = JSON.parse(ev.data); } catch { return; }
    if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") errors.push(m.params.args.map((a) => a.value ?? a.description ?? "").join(" "));
    if (m.method === "Runtime.exceptionThrown") errors.push("EXC: " + (m.params.exceptionDetails.exception?.description ?? m.params.exceptionDetails.text));
    if (m.method === "Network.responseReceived" && m.params.response.status >= 400) failedLoads.push(m.params.response.status + " " + m.params.response.url);
    if (m.method === "Network.loadingFailed") failedLoads.push(m.params.errorText + " " + m.params.type);
  });
  const ev = async (expression, userGesture = false) => {
    const r = await rpc(ws, ++id, "Runtime.evaluate", { expression, returnByValue: true, userGesture });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text);
    return r.result.value;
  };
  const key = async (keyName, vk) => {
    const base = { key: keyName, code: keyName, windowsVirtualKeyCode: vk };
    await rpc(ws, ++id, "Input.dispatchKeyEvent", { type: "rawKeyDown", ...base });
    await rpc(ws, ++id, "Input.dispatchKeyEvent", { type: "keyUp", ...base });
  };
  const said = () => ev(`window.__wtSaid.map((s) => s.text)`);
  const checks = {};
  const check = (label, pass) => { checks[label] = pass; console.log(`${pass ? "PASS" : "FAIL"}  ${label}`); };

  await rpc(ws, ++id, "Page.enable", {});
  await rpc(ws, ++id, "Runtime.enable", {});
  await rpc(ws, ++id, "Network.enable", {});
  await rpc(ws, ++id, "Page.addScriptToEvaluateOnNewDocument", { source: RECORDER });
  await rpc(ws, ++id, "Page.navigate", { url: URL });
  await rpc(ws, ++id, "Page.bringToFront", {}).catch(() => {});
  await rpc(ws, ++id, "Emulation.setFocusEmulationEnabled", { enabled: true }).catch(() => {});
  await sleep(SETTLE_MS);

  console.log("=== 1. F2 on the tab chip starts a rename, which is announced ===");
  const chip = await ev(`(() => { const c = document.querySelector('.wt-tab-active'); c?.focus(); return c?.textContent?.trim() ?? null; })()`);
  await key("F2", 113);
  await sleep(STEP_MS);
  const editing = await ev(`document.activeElement?.getAttribute('aria-label')`);
  const afterRename = await said();
  console.log(JSON.stringify({ chip, editing, said: afterRename }));
  check("the chip opened its rename field", editing === "Rename terminal");
  check("\"Renaming ...\" reached a live region", afterRename.some((t) => t.startsWith("Renaming ")));
  await key("Escape", 27);
  await sleep(STEP_MS);
  const afterCancel = await said();
  check("\"Rename cancelled ...\" reached a live region", afterCancel.some((t) => t.startsWith("Rename cancelled")));

  console.log("=== 2. copying a terminal selection raises the \"Copied\" toast ===");
  const selected = await ev(`(() => {
    const row = [...document.querySelectorAll('.term-output > :not(.term-trim-marker)')].find((r) => (r.textContent || '').trim() !== '');
    if (!row) return '';
    const range = document.createRange();
    range.selectNodeContents(row);
    getSelection().removeAllRanges();
    getSelection().addRange(range);
    document.execCommand('copy');
    return getSelection().toString();
  })()`, true);
  await sleep(STEP_MS);
  const shown = await ev(`(() => {
    const stack = document.querySelector('.cp-toaster');
    const t = stack?.querySelector('.cp-toast');
    if (!t) return null;
    const r = t.getBoundingClientRect();
    return {
      open: stack.matches(':popover-open'),
      title: t.querySelector('.cp-toast-text strong')?.textContent ?? '',
      kind: t.dataset.kind,
      display: getComputedStyle(t).display,
      right: Math.round(innerWidth - r.right), bottom: Math.round(innerHeight - r.bottom),
      width: Math.round(r.width), height: Math.round(r.height),
    };
  })()`);
  const afterCopy = await said();
  console.log(JSON.stringify({ selected: selected.length, toast: shown, said: afterCopy }));
  check("a terminal row was selected for the copy", selected.length > 0);
  check("the \"Copied\" toast is shown in the open popover stack", shown !== null && shown.open && shown.title === "Copied");
  check("the \"Copied\" toast is a success toast", shown !== null && shown.kind === "success");
  // A grid toast at the window's corner only comes from ui's stylesheet; the UA
  // popover style would centre a block box.
  check("the toast is styled by ui's stylesheet at the inline-end bottom corner", shown !== null && shown.display === "grid" && shown.width > 0 && shown.height > 0 && shown.right >= 0 && shown.right < 64 && shown.bottom >= 0 && shown.bottom < 160);
  check("the toast's words reached a live region", afterCopy.includes("Copied"));
  check("no asset failed to load", failedLoads.length === 0);

  console.log("=== 3. a paste the socket cannot take at once keeps one sticky, busy, quiet progress toast ===");
  const before = (await said()).length;
  // Past the engine's 1 MiB outbox, so the rest waits as cancelable paste bytes,
  // and long enough that the cancel below lands before it is all sent.
  await ev(`(() => {
    const dt = new DataTransfer();
    dt.setData('text/plain', 'x'.repeat(12 << 20));
    document.querySelector('.term-input').dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true }));
  })()`, true);
  const titles = new Set();
  let most = 0;
  let timed = false;
  let idle = false;
  for (let i = 0; i < 30; i++) {
    await sleep(200);
    const p = await ev(`[...document.querySelectorAll('.cp-toast-slot:not([data-cp-leaving])')]
      .filter((s) => (s.querySelector('.cp-toast-text strong')?.textContent ?? '').startsWith('Pasting:'))
      .map((s) => ({
        title: s.querySelector('.cp-toast-text strong').textContent,
        timed: s.querySelector('.cp-toast-time') !== null,
        busy: s.querySelector('.cp-toast-lead.cp-loader') !== null,
      }))`);
    most = Math.max(most, p.length);
    for (const t of p) { titles.add(t.title); timed ||= t.timed; idle ||= !t.busy; }
    // Cancelled while bytes still wait: a paste all sent raises no outcome.
    if (titles.size >= 3) break;
  }
  await ev(`document.querySelector('.term-input').focus()`);
  await key("Escape", 27);
  await sleep(STEP_MS);
  const left = await ev(`[...document.querySelectorAll('.cp-toast-slot:not([data-cp-leaving])')]
    .filter((s) => (s.querySelector('.cp-toast-text strong')?.textContent ?? '').startsWith('Pasting:')).length`);
  const afterPaste = (await said()).slice(before);
  const first = (await ev(`window.__wtTitles`))[0] ?? null;
  // A region holds several messages at once, so every count a write reads is taken.
  const spoken = afterPaste.flatMap((t) => t.match(/Pasting: \d+ KB left/g) ?? []);
  const counts = new Set(spoken);
  console.log(JSON.stringify({ most, timed, idle, first, titles: [...titles], counts: [...counts], left, said: afterPaste.filter((t) => !t.startsWith("Copied")) }));
  check("one progress toast at a time", most === 1);
  check("the progress toast is sticky through its updates", most === 1 && !timed);
  check("the progress toast's title follows the count", titles.size > 1);
  check("the progress toast shows its loader through its updates", most === 1 && !idle);
  check("only the first count reached a live region, once", first !== null && spoken.length === 1 && first.startsWith(spoken[0]));
  check("the \"Paste cancelled\" outcome reached a live region", afterPaste.some((t) => t.includes("Paste cancelled")));
  check("the progress toast is gone once no paste bytes wait", left === 0);

  const csp = await ev(`window.__wtCsp`);
  console.log("=== console errors ===");
  console.log(errors.length ? errors.slice(0, 20).join("\n") : "(none)");
  console.log("=== CSP violations ===");
  console.log(csp.length ? csp.join("\n") : "(none)");
  console.log("=== failed loads ===");
  console.log(failedLoads.length ? failedLoads.join("\n") : "(none)");
  check("no console errors or exceptions", errors.length === 0);
  check("no CSP violations", csp.length === 0);

  const ok = Object.values(checks).every(Boolean);
  console.log(ok ? "\nTOAST VERIFY: PASS" : "\nTOAST VERIFY: FAIL");
  ws.close();
  await fetch(`${CDP}/json/close/${target.id}`).catch(() => {});
  process.exit(ok ? 0 : 1);
})().catch((e) => { console.error("VERIFY ERROR:", e.message); process.exit(2); });
