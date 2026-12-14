// CDP live-verify: an OSC 8 link renders as a link only when @cplieger/ui/link's
// gate admits its destination. The engine imports that module, so an import map
// without it fails the page's module graph and nothing renders.
// Server: LISTEN_ADDR=:7681 SESSION_CMD="sh scripts/emit-links.sh" ./web-terminal-server-bin
// Zero deps. Exit 0 = PASS, non-zero = FAIL. Usage: node scripts/cdp-link.cjs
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

(async () => {
  const target = await fetch(`${CDP}/json/new?about:blank`, { method: "PUT" }).then((r) => r.json());
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((res, rej) => { ws.addEventListener("open", res); ws.addEventListener("error", rej); });
  let id = 0;
  const errors = [];
  ws.addEventListener("message", (ev) => {
    let m;
    try { m = JSON.parse(ev.data); } catch { return; }
    if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") {
      errors.push("error: " + m.params.args.map((a) => a.value ?? a.description ?? "").join(" "));
    }
    if (m.method === "Runtime.exceptionThrown") {
      errors.push("EXC: " + (m.params.exceptionDetails.exception?.description ?? m.params.exceptionDetails.text));
    }
  });
  const ev = async (expression) => {
    const r = await rpc(ws, ++id, "Runtime.evaluate", { expression, returnByValue: true });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text);
    return r.result.value;
  };
  const checks = {};
  const check = (label, pass) => { checks[label] = pass; console.log(`${pass ? "PASS" : "FAIL"}  ${label}`); };

  await rpc(ws, ++id, "Page.enable", {});
  await rpc(ws, ++id, "Runtime.enable", {});
  await rpc(ws, ++id, "Page.navigate", { url: URL });
  await rpc(ws, ++id, "Page.bringToFront", {}).catch(() => {});

  const OUT = `document.querySelector('.term-output, #term-output')`;
  let done = false;
  for (let waited = 0; waited < WAIT_MS && !done; waited += 250) {
    await sleep(250);
    done = await ev(`(${OUT}?.textContent ?? '').includes('LINKS-DONE')`);
  }
  const snap = await ev(`(() => {
    const out = ${OUT};
    const anchors = out ? [...out.querySelectorAll('a')].map((a) => ({
      text: a.textContent, href: a.getAttribute('href'), cls: a.className, target: a.target, rel: a.rel,
    })) : [];
    const plain = (label) => {
      const span = out ? [...out.querySelectorAll('span')].find((s) => s.textContent.includes(label)) : undefined;
      return span !== undefined && span.closest('a') === null;
    };
    return { anchors, jsPlain: plain('open-js'), userPlain: plain('open-user') };
  })()`);

  console.log("=== console errors and exceptions ===");
  console.log(errors.length ? errors.slice(0, 20).join("\n") : "(none)");
  console.log("=== snapshot ===");
  console.log(JSON.stringify({ done, ...snap }));
  console.log("=== verdict ===");
  check("no console errors or exceptions", errors.length === 0);
  check("the fixture rendered (LINKS-DONE is on screen)", done);
  const ok = snap.anchors.find((a) => a.text.includes("open-ok"));
  check("the https link is the one link on screen", snap.anchors.length === 1 && ok !== undefined);
  check("it points at the URL the gate checked", ok?.href === "https://example.com/ok");
  check("it is an OSC 8 link that opens apart from the page",
    ok?.cls === "term-link" && ok?.target === "_blank" && ok?.rel === "noopener noreferrer");
  check("the javascript: destination is plain text", snap.jsPlain);
  check("the destination with user info is plain text", snap.userPlain);

  const pass = Object.values(checks).every(Boolean);
  console.log(pass ? "\nLINK VERIFY: PASS" : "\nLINK VERIFY: FAIL");
  ws.close();
  await fetch(`${CDP}/json/close/${target.id}`).catch(() => {});
  process.exit(pass ? 0 : 1);
})().catch((e) => { console.error("VERIFY ERROR:", e.message); process.exit(2); });
