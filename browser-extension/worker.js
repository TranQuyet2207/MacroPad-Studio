// No page scripts, history storage, query strings, fragments, or tab titles.
let port,
  serial = 0,
  retry;
const browser = navigator.userAgent.includes("Edg/")
  ? "msedge.exe"
  : "chrome.exe";
function connect() {
  if (port) return;
  clearTimeout(retry);
  const p = chrome.runtime.connectNative("studio.macropad.bridge");
  port = p;
  p.onDisconnect.addListener(() => {
    void chrome.runtime.lastError;
    if (p === port) {
      port = null;
      retry = setTimeout(connect, 2500);
    }
  });
  p.onMessage.addListener(() => {});
  update();
}
async function update() {
  const revision = ++serial;
  const p = port;
  if (!p) return;
  const report = { Browser: browser, Origin: "", Path: "", ID: 0, Window: 0 };
  try {
    const win = await chrome.windows.getLastFocused();
    const [tab] = win.focused
      ? await chrome.tabs.query({ windowId: win.id, active: true })
      : [];
    if (win.focused && win.type === "normal" && tab && !tab.incognito) {
      report.Window = win.id;
      report.ID = tab.id;
      const u = new URL(tab.pendingUrl || tab.url);
      if (["https:", "http:"].includes(u.protocol)) {
        report.Origin = u.origin;
        report.Path = u.pathname.slice(0, 1024);
      }
    }
  } catch {}
  if (revision !== serial || port !== p) return;
  try {
    p.postMessage(report);
  } catch {}
}
for (const event of [
  chrome.tabs.onActivated,
  chrome.tabs.onRemoved,
  chrome.tabs.onReplaced,
  chrome.windows.onFocusChanged,
  chrome.windows.onRemoved,
]) {
  event.addListener(update);
}
chrome.tabs.onUpdated.addListener((id, change, tab) => {
  if (tab.active && (change.url || change.status)) update();
});
setInterval(update, 500);
connect();
