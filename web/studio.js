import { request, initial } from "./api.js";
import { icon, icons } from "./assets/icons.js";
const $ = (s) => document.querySelector(s),
  $$ = (s) => [...document.querySelectorAll(s)];
const esc = (v) =>
  String(v ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const names = {
  device: "Device",
  profiles: "Profiles",
  actions: "Actions",
  settings: "Settings",
  diagnostics: "Diagnostics",
};
const types = {
  key: ["Phím tắt", "device", "Ctrl+C"],
  text: ["Nhập văn bản", "text", ""],
  website: ["Mở website", "globe", "https://"],
  app: ["Mở ứng dụng", "box", ""],
  file: ["Mở tệp", "lines", ""],
  folder: ["Mở thư mục", "folder", ""],
  delay: ["Đợi (ms)", "clock", "300"],
  mute: ["Mute", "mute"],
  volDown: ["Volume −", "down"],
  volUp: ["Volume +", "up"],
  play: ["Play / Pause", "play"],
  previous: ["Previous", "prev"],
  next: ["Next", "next"],
  screenshot: ["Screenshot", "device"],
  desktop: ["Show Desktop", "device"],
  lock: ["Lock Windows", "lock"],
  taskManager: ["Task Manager", "diagnostics"],
  explorer: ["File Explorer", "folder"],
};
const cmds = [
  ["Copy", "copy", "Ctrl+C"],
  ["Paste", "paste", "Ctrl+V"],
  ["Undo", "undo", "Ctrl+Z"],
  ["Save", "save", "Ctrl+S"],
  ...Object.entries(types).map(([id, [name, ico]]) => [name, ico, null, id]),
];
const blank = (Type) => ({ Type, Value: types[Type][2] || "" });
const opt = (v, name, sel) =>
  `<option value="${esc(v)}" ${sel === v ? "selected" : ""}>${esc(name)}</option>`;
const btn = (cmd, label, i = "", cl = "", extra = "") =>
  `<button data-cmd="${cmd}" class="${cl}" ${extra}>${i ? icon(i) : ""}${esc(label)}</button>`;
const small = (cmd, i, title, disable = false) =>
  btn(
    cmd,
    "",
    i,
    "compact",
    `title="${title}" aria-label="${title}" ${disable ? "disabled" : ""}`,
  );
let state,
  cfg,
  revision,
  page = Object.hasOwn(names, initial) ? initial : "device",
  pid,
  key = 2,
  gesture = "Tap",
  undo = [],
  redo = [],
  saved,
  record = -1,
  busy = false,
  online = true;
const current = () => cfg.Profiles.find((p) => p.ID === pid) || cfg.Profiles[0];
const binding = () => current().Keys[key - 2];
const snapshot = () => JSON.stringify(cfg);
let timer;
function toast(s) {
  clearTimeout(timer);
  $("#toast").textContent = s;
  $("#toast").hidden = false;
  timer = setTimeout(() => ($("#toast").hidden = true), 3800);
}
function mark() {
  const save = $('[data-cmd="save"]');
  if (save)
    save.textContent = busy
      ? "Đang lưu…"
      : saved === snapshot()
        ? "Đã lưu"
        : "Lưu thay đổi";
  if (save) save.disabled = busy || saved === snapshot();
  for (const [id, list] of [
    ["undo", undo],
    ["redo", redo],
  ]) {
    const el = $('[data-cmd="' + id + '"]');
    if (el) el.disabled = !list.length;
  }
}
function remember() {
  const s = snapshot();
  if (undo.at(-1) !== s) undo.push(s);
  if (undo.length > 45) undo.shift();
  redo = [];
}
function change(f) {
  remember();
  f();
  render();
}
function historyMove(src, dest) {
  if (src.length) {
    dest.push(snapshot());
    cfg = JSON.parse(src.pop());
    render();
  }
}
function choose(id) {
  pid = id;
  gesture = "Tap";
  render();
}
function selector() {
  return `<select aria-label="Profile đang chỉnh" id="profile">${cfg.Profiles.map((p) => opt(p.ID, p.Name, pid)).join("")}</select>`;
}
function pad() {
  return `<div class="scene"><div class="pad">${[{ Name: "System", Icon: "power" }, ...current().Keys].map((k, i) => `<button class="key ${i ? "" : "system"} ${key === i + 1 ? "sel" : ""}" data-key="${i + 1}" data-cmd="key:${i + 1}" aria-label="SW${i + 1} ${esc(k.Name)}"><small>SW${i + 1}</small>${i ? "" : '<span class="pin">' + icon("lock") + "</span>"}${icon(k.Icon)}<b>${esc(k.Name || "—")}</b></button>`).join("")}</div></div>`;
}
const stats = () =>
  `<div class="stats"><div><p>Profile đang chạy</p><strong id="active"></strong></div><div><p>Ngữ cảnh hiện tại</p><strong id="context"></strong></div></div>`;
function step(s, i) {
  const [name, ico, def] = types[s.Type];
  return `<div class="step"><div class="row">${icon(ico)}<select aria-label="Hành động ${i + 1}" data-type="${i}">${Object.keys(
    types,
  )
    .map((t) => opt(t, types[t][0], s.Type))
    .join(
      "",
    )}</select>${i ? small("move:" + i, "upArrow", "Đưa lên") : ""}${small("remove:" + i, "trash", "Xóa bước")}</div>
 ${def === undefined ? "" : `<div class="row">${s.Type === "text" ? `<textarea data-value="${i}" placeholder="Văn bản">${esc(s.Value)}</textarea>` : `<input aria-label="Giá trị ${i + 1}" data-value="${i}" value="${esc(s.Value)}" placeholder="${esc(def || "C:\\…")}">`}${s.Type === "key" ? btn("record:" + i, "Ghi", "", "compact") : ""}</div>`}</div>`;
}
function editor() {
  if (key === 1)
    return `<h2>${icon("lock")} SW1 · System</h2><hr><h3>Giữ 2 giây</h3><p class="gap">Chrome và Edge đóng tab bằng Ctrl + W. Ứng dụng khác nhận WM_CLOSE và có thể hỏi lưu tài liệu.</p><p class="gap">Desktop trống mới hiện xác nhận tắt máy. Khi thu nhỏ cửa sổ, thiếu thông tin hoặc bật Test Mode, hệ thống chặn thao tác.</p>`;
  const b = binding();
  return `<div class="row"><h2>SW${key}</h2><span class="badge">GPIO ${key <= 3 ? 5 : 6} · ${(key - 1) % 3}</span></div>
 <label for="keyname">Tên phím</label><input id="keyname" maxlength="30" value="${esc(b.Name)}">
 <label for="keyicon">Biểu tượng</label><div class="row">${icon(b.Icon)}<select id="keyicon">${icons.map((i) => opt(i, i, b.Icon)).join("")}</select></div>
 <label>Kiểu nhấn</label><div class="segment">${[
   ["Tap", "Một lần"],
   ["Long", "Giữ"],
   ["Double", "Nhấn đúp"],
 ]
   .map(([id, n]) =>
     btn(
       "gesture:" + id,
       n + (b[id].length ? " •" : ""),
       "",
       gesture === id ? "sel" : "",
     ),
   )
   .join("")}</div>
 ${b[gesture].map(step).join("")}
 ${btn("add", "Thêm bước", "plus", "", b[gesture].length >= 16 ? "disabled" : "")}
 ${gesture === "Tap" ? `<label><input id="repeat" type="checkbox" ${b.RepeatMS ? "checked" : ""}> Lặp khi giữ</label>${b.RepeatMS ? `<p>Chỉ áp dụng cho âm lượng hoặc phím điều hướng.</p><label>Chu kỳ (80–2000 ms)</label><input id="interval" type="number" min="80" max="2000" value="${b.RepeatMS}">` : ""}` : ""}
 ${gesture === "Long" || b.RepeatMS ? `<label>Ngưỡng giữ (250–5000 ms)</label><input id="hold" type="number" value="${b.HoldMS}">` : ""}
 ${b.Double.length ? '<p class="gap">Nhấn đơn đợi 260 ms sau khi nhả.</p>' : ""}
 <hr><div class="row">${btn("test", "Test Action", "play", "grow", b[gesture].length ? "" : "disabled")}</div>`;
}
function device() {
  return `<div class="workspace"><div class="stack"><section class="card stage"><div class="row top">${selector()}<div class="spacer"></div>${btn("lock", cfg.Locked === pid ? "Bỏ khóa" : "Khóa profile", "lock", cfg.Locked === pid ? "primary" : "")}</div>${pad()}${stats()}</section>
 <div class="row wrap"><span class="badge" id="mode"></span><p id="event"></p><div class="spacer"></div>${btn("nav:actions", "Thư viện", "actions")}</div></div>
 <section class="card" id="editor">${editor()}</section></div>`;
}
function profiles() {
  const p = current();
  return `<div class="workspace"><div class="card"><div class="row wrap"><h2>Ánh xạ profile</h2><div class="spacer"></div>${btn("duplicate", "Nhân bản", "copy")}${btn("delete", "Xóa", "trash", "danger", ["browser", "default"].includes(pid) ? "disabled" : "")}</div>
 <label>Tên profile</label><input id="pname" maxlength="32" value="${esc(p.Name)}">
 <label>Quy tắc · mỗi dòng một mục</label><textarea rows="6" id="rules" spellcheck="false" placeholder="domain:example.com">${esc(p.Rules.join("\n"))}</textarea>
 <p>Ứng dụng dùng <code>app:code.exe</code>, tên miền dùng <code>domain:github.com</code>. Đường dẫn dùng tiền tố như <code>url:https://github.com/settings/</code>. Bỏ query và fragment.</p>
 <div class="row wrap gap">${btn("nav:device", "Chỉnh phím", "device", "primary")}${btn("lock", cfg.Locked === pid ? "Về tự động" : "Khóa profile", "lock")}${btn("exportProfile", "Xuất profile", "download")}</div>
 <hr>${p.Keys.map((k, i) => `<div class="line"><span class="mono">SW${i + 2}</span>${icon(k.Icon)}<b class="grow">${esc(k.Name)}</b>${btn("edit:" + (i + 2), "Chỉnh")}</div>`).join("")}</div>
 <div class="card stack"><div class="row"><h2>Profiles</h2><span class="badge">${cfg.Profiles.length}</span><div class="spacer"></div>${small("new", "plus", "Tạo profile")}</div><div class="list">${cfg.Profiles.map((x) => btn("profile:" + x.ID, x.Name, x.ID === cfg.Locked ? "lock" : "profiles", x.ID === pid ? "sel" : "")).join("")}</div>${btn("import", "Nhập JSON", "upArrow")}</div></div>`;
}
function actions() {
  return `<div class="card"><div class="row wrap"><h2>Gán hành động</h2><div class="spacer"></div>${selector()}<select aria-label="Phím đích" id="target">${current()
    .Keys.map((b, i) => opt(i + 2, "SW" + (i + 2) + " · " + b.Name, key))
    .join(
      "",
    )}</select></div><p class="gap">Chọn hoặc kéo hành động lên phím để thay chức năng nhấn một lần.</p>
 <div class="row gap">${icon("search")}<input id="search" placeholder="Tìm hành động…"></div>
 <div class="library gap">${cmds.map(([n, i], j) => btn("assign:" + j, n, i, "", 'draggable="true"')).join("")}</div><div class="gap">${pad()}</div></div>`;
}
function settings() {
  return `<div class="card"><h2>Thiết bị & ứng dụng</h2>
 <div class="line"><div><b>Cổng USB Serial</b><p>Để trống để dò VID 303A. Ví dụ COM5.</p></div><div><input id="port" value="${esc(cfg.Port)}" placeholder="Auto"></div></div>
 <div class="line"><b>Tự khởi động cùng Windows</b>${btn("startup", state.Startup ? "Đang bật" : "Đang tắt", state.Startup ? "check" : "plus")}</div>
 <div class="line"><b>Chuyển profile</b><div><select id="auto">${opt("", "Tự động", cfg.Locked)}${cfg.Profiles.map((p) => opt(p.ID, "Khóa · " + p.Name, cfg.Locked)).join("")}</select></div></div>
 <div class="line"><b>Giao diện</b>${btn("theme", cfg.Theme === "dark" ? "Dark" : "Light", cfg.Theme === "dark" ? "moon" : "sun")}</div>
 <div class="line"><div><b>Device Test Mode</b><p>Khi bật, tất cả thao tác thật bị chặn.</p></div>${btn("mode", state.Test ? "Đang bật" : "Đang tắt", "diagnostics")}</div>
 <h2 class="gap">Cấu hình JSON</h2><p class="gap">Chỉ nhập tệp tin cậy. Hãy xem lại các phím tắt, ứng dụng và chuỗi thao tác trước khi lưu.</p>
 <div class="row wrap gap">${btn("export", "Xuất cấu hình", "download")}${btn("import", "Nhập JSON", "upArrow")}${btn("restore", "Khôi phục mặc định", "refresh", "danger")}</div></div>`;
}
function diagnostics() {
  return `<div class="card"><div class="row wrap"><h2>USB Serial</h2><div class="spacer"></div>${btn("mode", state.Test ? "Tắt Test Mode" : "Bật Test Mode", "diagnostics")}${btn("reconnect", "Kết nối lại", "refresh")}</div>
 <div id="report"></div>${stats()}<h3>Nhật ký phiên</h3><pre id="log"></pre><p>Đóng Serial Monitor và ứng dụng cũ trước khi kết nối. Chỉ một tiến trình được mở COM.</p></div>`;
}
function render() {
  if (!cfg.Profiles.some((p) => p.ID === pid)) pid = current().ID;
  if (page === "actions" && key === 1) key = 2;
  record = -1;
  document.documentElement.classList.toggle("dark", cfg.Theme === "dark");
  $("#theme").innerHTML =
    icon(cfg.Theme === "light" ? "moon" : "sun") +
    (cfg.Theme === "light" ? "Dark mode" : "Light mode");
  $("#nav").innerHTML = Object.keys(names)
    .map((n) =>
      btn(
        "nav:" + n,
        names[n],
        n,
        page === n ? "sel" : "",
        'title="' + names[n] + '"',
      ),
    )
    .join("");
  $("h1").textContent = names[page];
  $("#tools").innerHTML =
    small("undo", "undo", "Hoàn tác") +
    small("redo", "redo", "Làm lại") +
    small(
      "pause",
      state.Paused ? "play" : "pause",
      state.Paused ? "Tiếp tục" : "Tạm dừng",
    ) +
    btn("save", "Lưu thay đổi", "", "primary");
  $("#page").innerHTML = { device, actions, profiles, settings, diagnostics }[
    page
  ]();
  mark();
  live();
}
function put(id, v) {
  const el = $("#" + id);
  if (el && el.textContent !== v) el.textContent = v;
}
function live() {
  const s = state;
  const pause = $('[data-cmd="pause"]');
  if (pause && pause.title !== (s.Paused ? "Tiếp tục" : "Tạm dừng"))
    pause.outerHTML = small(
      "pause",
      s.Paused ? "play" : "pause",
      s.Paused ? "Tiếp tục" : "Tạm dừng",
    );
  put(
    "status",
    !online
      ? "Offline"
      : s.Paused
        ? "Paused"
        : s.Port
          ? "Connected"
          : "Disconnected",
  );
  $("#status").classList.toggle("live", !!s.Port && !s.Paused && online);
  const usb = `<div class="row">${icon("usb")}ESP32-C3</div><p>${esc(s.Port || "USB CDC")} · ${s.Port ? "FW 2.0" : "115200 baud"}</p>`;
  if ($("#usb").innerHTML !== usb) $("#usb").innerHTML = usb;
  put(
    "active",
    (cfg.Profiles.find((p) => p.ID === s.Active)?.Name || s.Active) +
      (s.Locked ? " · Khóa" : " · Auto"),
  );
  put("context", s.Domain || s.Exe || "Chưa xác định");
  put(
    "mode",
    s.Test
      ? "Test Mode · An toàn"
      : s.Paused
        ? "Đã tạm dừng"
        : "Điều khiển trực tiếp",
  );
  put("event", s.Last || "");
  $$("[data-key]").forEach((el) => {
    let i = Number(el.dataset.key) - 1;
    el.classList.toggle("pressed", online && (s.Down[i] || s.Flash[i] > 0));
  });
  if ($("#report")) {
    const report = [
      ["COM", s.Port || "Disconnected"],
      ["Firmware", s.Port ? "2.0" : "—"],
      ["USB", s.Port ? "CDC · 115200 · 8N1" : "—"],
      ["Browser Extension", s.Extension ? "Connected" : "Disconnected"],
      ["SW1 – SW6", s.Down.map((v) => (v ? 1 : 0)).join("  ")],
      ["Sự kiện", s.Last || "—"],
    ]
      .map(([n, v]) => `<div class="line">${n}<b>${esc(v)}</b></div>`)
      .join("");
    if ($("#report").innerHTML !== report) $("#report").innerHTML = report;
    put("log", s.Log.join("\n"));
  }
}

function exportFile(obj, name) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(
    new Blob([JSON.stringify(obj, null, 2)], { type: "application/json" }),
  );
  a.download = name + ".json";
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}
function assign(j, k = key) {
  if (k < 2 || !cmds[j]) return;
  const [Name, Icon, combo, id] = cmds[j];
  change(() => {
    key = k;
    gesture = "Tap";
    Object.assign(binding(), {
      Name,
      Icon,
      Tap: [combo ? { Type: "key", Value: combo } : blank(id)],
      RepeatMS: 0,
    });
    page = "device";
  });
}
function clone(name) {
  const a = structuredClone(current());
  a.Name = name;
  a.Rules = [];
  a.ID = crypto.randomUUID();
  return a;
}
async function click(target) {
  const [cmd, arg] = target.dataset.cmd.split(":"),
    i = Number(arg);
  const list = () => binding()[gesture];
  switch (cmd) {
    case "nav":
      page = arg;
      render();
      return;
    case "key":
    case "edit":
      key = i;
      gesture = "Tap";
      page = "device";
      render();
      return;
    case "profile":
      choose(arg);
      return;
    case "gesture":
      gesture = arg;
      render();
      return;
    case "add":
      change(() => list().push(blank("key")));
      return;
    case "remove":
      change(() => list().splice(i, 1));
      return;
    case "move":
      change(() => list().splice(i - 1, 0, ...list().splice(i, 1)));
      return;
    case "record":
      record = i;
      target.textContent = "Nhấn phím…";
      target.focus();
      return;
    case "theme":
      change(() => (cfg.Theme = cfg.Theme === "light" ? "dark" : "light"));
      return;
    case "lock":
      change(() => (cfg.Locked = cfg.Locked === pid ? "" : pid));
      toast("Lưu thay đổi để áp dụng chế độ chuyển profile.");
      return;
    case "assign":
      assign(i);
      return;
    case "undo":
      historyMove(undo, redo);
      return;
    case "redo":
      historyMove(redo, undo);
      return;
    case "new":
    case "duplicate": {
      const a = clone(cmd === "new" ? "Profile mới" : current().Name + " (2)");
      if (cmd === "new")
        a.Keys = structuredClone(
          cfg.Profiles.find((p) => p.ID === "default").Keys,
        );
      change(() => {
        cfg.Profiles.push(a);
        pid = a.ID;
      });
      $("#pname").select();
      return;
    }
    case "delete":
      if (
        !["browser", "default"].includes(pid) &&
        confirm("Xóa profile " + current().Name + "?")
      )
        change(() => {
          cfg.Profiles = cfg.Profiles.filter((p) => p.ID !== pid);
          if (cfg.Locked === pid) cfg.Locked = "";
          pid = "default";
        });
      return;
    case "restore":
      if (
        confirm("Thay cấu hình đang chỉnh bằng mặc định? Cần lưu để áp dụng.")
      ) {
        const c = await request("defaults");
        change(() => {
          cfg = c;
          pid = "default";
        });
      }
      return;
    case "export":
      exportFile(cfg, "MacroPadStudio");
      return;
    case "exportProfile":
      exportFile({ Version: 2, Profile: current() }, current().ID);
      return;
    case "import":
      $("#upload").click();
      return;
    case "save": {
      const snap = snapshot();
      busy = true;
      mark();
      try {
        revision = await request("save", { Revision: revision, Config: cfg });
        saved = snap;
        toast("Đã lưu cấu hình cục bộ.");
      } finally {
        busy = false;
        mark();
      }
      return;
    }
    case "test":
      if (
        state.Test ||
        state.Paused ||
        confirm(
          "Thao tác thật sẽ chạy trong cửa sổ này sau 3 giây. Thay đổi focus sẽ hủy. Tiếp tục?",
        )
      )
        toast(await request("test", list()));
      return;
    case "mode":
      if (
        state.Test &&
        !confirm("Tắt Test Mode và cho phép phím điều khiển Windows?")
      )
        return;
    case "startup":
    case "pause":
    case "reconnect":
      await request(cmd);
      state = await request("state");
      render();
      if (cmd === "reconnect") toast("Đã yêu cầu kết nối lại.");
      return;
  }
}
document.addEventListener("click", (e) => {
  const el = e.target.closest("[data-cmd]");
  if (el) {
    if (record >= 0) {
      const prev = $('[data-cmd="record:' + record + '"]');
      if (prev) prev.textContent = "Ghi";
    }
    record = -1;
    click(el).catch((err) => toast(err.message));
  }
});
document.addEventListener("input", (e) => {
  const el = e.target,
    v = el.value;
  if (el.id === "search") {
    $$(".library button").forEach(
      (b) =>
        (b.hidden = !b.textContent.toLowerCase().includes(v.toLowerCase())),
    );
    return;
  }
  let edit;
  switch (el.id) {
    case "keyname":
      edit = () => {
        binding().Name = v;
        $('[data-key="' + key + '"] b').textContent = v;
      };
      break;
    case "pname":
      edit = () => {
        current().Name = v;
        $(".list .sel").lastChild.textContent = v;
      };
      break;
    case "rules":
      edit = () =>
        (current().Rules = v
          .split("\n")
          .map((s) => s.trim())
          .filter(Boolean));
      break;
    case "port":
      edit = () => (cfg.Port = v.trim().toUpperCase());
      break;
    case "hold":
      edit = () => (binding().HoldMS = Number(v));
      break;
    case "interval":
      edit = () => (binding().RepeatMS = Number(v));
      break;
    default:
      if (el.dataset.value !== undefined)
        edit = () => (binding()[gesture][el.dataset.value].Value = v);
  }
  if (edit) {
    if (!el.dataset.edited) {
      remember();
      el.dataset.edited = "1";
    }
    edit();
    mark();
  }
});
document.addEventListener("focusout", (e) => {
  delete e.target.dataset.edited;
});
document.addEventListener("change", async (e) => {
  const el = e.target,
    v = el.value;
  if (el.id === "profile") choose(v);
  if (el.id === "target") {
    key = Number(v);
    render();
  }
  if (el.id === "keyicon") change(() => (binding().Icon = v));
  if (el.id === "repeat")
    change(() => (binding().RepeatMS = el.checked ? 150 : 0));
  if (el.id === "auto") change(() => (cfg.Locked = v));
  if (el.dataset.type !== undefined)
    change(() => (binding()[gesture][el.dataset.type] = blank(v)));
  if (el.id === "upload") {
    try {
      const file = el.files[0];
      if (!file) return;
      if (file.size > 524288) throw Error("Tệp vượt 512 KiB");
      const incoming = JSON.parse(await file.text());
      let candidate = incoming,
        newId = "default";
      if (incoming.Profile && incoming.Version === 2) {
        candidate = structuredClone(cfg);
        const a = incoming.Profile;
        if (candidate.Profiles.some((p) => p.ID === a.ID)) {
          a.ID = crypto.randomUUID();
          a.Rules = [];
          toast("Đã tạo bản sao và bỏ quy tắc trùng.");
        }
        newId = a.ID;
        candidate.Profiles.push(a);
      }
      candidate = await request("validate", candidate);
      if (
        confirm(
          "Chỉ tiếp tục nếu bạn tin cậy nguồn JSON. Xem lại các thao tác trước khi lưu.",
        )
      )
        change(() => {
          cfg = candidate;
          pid = newId;
        });
    } catch (err) {
      toast(err.message);
    } finally {
      el.value = "";
    }
  }
});
document.addEventListener("keydown", (e) => {
  if (record < 0) return;
  e.preventDefault();
  e.stopPropagation();
  if (["Shift", "Control", "Meta", "Alt"].includes(e.key)) return;
  const k =
    {
      Backquote: "\u0060",
      Space: " ",
      Slash: "/",
      Period: ".",
      Comma: ",",
      Equal: "=",
      Minus: "-",
      BracketLeft: "[",
      BracketRight: "]",
      Backslash: "\\",
      Semicolon: ";",
      Quote: "'",
    }[e.code] || e.key.replace(/^Arrow/, "");
  const val = [
    e.ctrlKey && "Ctrl",
    e.altKey && "Alt",
    e.shiftKey && "Shift",
    e.metaKey && "Win",
    k === " " ? "Space" : k.length === 1 ? k.toUpperCase() : k,
  ]
    .filter(Boolean)
    .join("+");
  change(() => (binding()[gesture][record].Value = val));
});
document.addEventListener("dragstart", (e) => {
  const b = e.target.closest("[draggable]");
  if (b)
    e.dataTransfer.setData("application/x-studio", b.dataset.cmd.split(":")[1]);
});
document.addEventListener("dragover", (e) => {
  if (e.target.closest("[data-key]")) e.preventDefault();
});
document.addEventListener("drop", (e) => {
  const el = e.target.closest("[data-key]"),
    v = e.dataTransfer.getData("application/x-studio");
  if (el && v) {
    e.preventDefault();
    assign(Number(v), Number(el.dataset.key));
  }
});
window.addEventListener("beforeunload", (e) => {
  if (cfg && snapshot() !== saved) {
    e.preventDefault();
    e.returnValue = true;
  }
});
async function load() {
  const result = await request("config");
  cfg = result.Config;
  revision = result.Revision;
  saved = snapshot();
  undo = [];
  redo = [];
  state = await request("state");
  pid = state.Active;
  render();
}
async function poll() {
  try {
    state = await request("state");
    online = true;
    if (state.Revision !== revision && !busy && saved === snapshot()) {
      await load();
    }
    const stale = state.Revision !== revision && !busy;
    $("#warning").hidden = !stale;
    if (stale)
      put(
        "warning",
        "Có cấu hình mới. Xuất bản đang chỉnh rồi tải lại để tránh ghi đè.",
      );
    live();
  } catch (e) {
    online = false;
    $("#warning").hidden = false;
    put("warning", "Mất kết nối · " + e.message);
    live();
  }
  setTimeout(poll, document.hidden ? 1100 : 110);
}
load()
  .then(poll)
  .catch((e) => {
    $("#warning").hidden = false;
    put("warning", e.message);
  });
