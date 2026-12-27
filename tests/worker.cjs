// Mock Chrome events, execute the actual service worker and verify the active URL payload.
const vm = require("node:vm"),
  fs = require("node:fs"),
  assert = require("node:assert/strict"),
  crypto = require("node:crypto");
const manifest = JSON.parse(fs.readFileSync("browser-extension/manifest.json"));
const id = crypto
  .createHash("sha256")
  .update(Buffer.from(manifest.key, "base64"))
  .digest("hex")
  .slice(0, 32)
  .replace(/./g, (h) => String.fromCharCode(parseInt(h, 16) + 97));
assert.equal(
  "chrome-extension://" + id + "/",
  fs.readFileSync("scripts/origin.txt", "utf8"),
);
assert.ok(fs.readFileSync("desktop/localapi/id.go", "utf8").includes(id));
const event = () => ({
  addListener(fn) {
    this.fire = fn;
  },
});
const wait = () => new Promise((resolve) => setImmediate(resolve));
async function simulate(edge) {
  let messages = [],
    timer,
    retry,
    tab = {
      active: true,
      url: "https://chatgpt.com/c/123?ignored=1#hello",
      id: 1,
    },
    win = { focused: true, id: 1, type: "normal" };
  const port = {
    onMessage: event(),
    onDisconnect: event(),
    postMessage(m) {
      messages.push(m);
    },
  };
  const chrome = {
    runtime: {
      connectNative(name) {
        assert.equal(name, "studio.macropad.bridge");
        return port;
      },
    },
    tabs: {
      query: async (q) => {
        assert.equal(q.active, true);
        return [tab];
      },
      onActivated: event(),
      onUpdated: event(),
      onRemoved: event(),
      onReplaced: event(),
    },
    windows: {
      getLastFocused: async () => win,
      onFocusChanged: event(),
      onRemoved: event(),
    },
  };
  vm.runInNewContext(fs.readFileSync("browser-extension/worker.js", "utf8"), {
    chrome,
    URL,
    navigator: { userAgent: edge ? "Edg/141.0" : "Chrome/141.0" },
    clearTimeout() {},
    setTimeout(f) {
      retry = f;
    },
    setInterval(f) {
      timer = f;
    },
  });
  await wait();
  const last = () => messages.at(-1);
  assert.equal(last().Browser, edge ? "msedge.exe" : "chrome.exe");
  assert.equal(last().Origin, "https://chatgpt.com");
  assert.equal(last().Path, "/c/123");
  assert(!JSON.stringify(last()).includes("ignored"));
  tab = { active: true, id: 2, url: "https://www.tinkercad.com/" };
  chrome.tabs.onActivated.fire();
  await wait();
  assert.equal(last().ID, 2);
  assert.equal(last().Origin, "https://www.tinkercad.com");
  tab.url += "design";
  chrome.tabs.onUpdated.fire(2, { url: tab.url }, tab);
  await wait();
  assert.equal(last().Path, "/design");
  win = { ...win, id: 8 };
  chrome.windows.onFocusChanged.fire(8);
  await wait();
  assert.equal(last().Window, 8);
  win.focused = false;
  await timer();
  assert.equal(last().Origin, "");
  win.focused = true;
  tab.incognito = true;
  await timer();
  assert.equal(last().ID, 0);
  tab.incognito = false;
  port.onDisconnect.fire();
  const n = messages.length;
  await timer();
  assert.equal(messages.length, n);
  retry();
  await wait();
  assert.equal(last().ID, 2);
}
(async () => {
  await simulate(false);
  await simulate(true);
  console.log(
    "OK: extension ID, simulated Chrome and Edge events, privacy, reconnect",
  );
})().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
