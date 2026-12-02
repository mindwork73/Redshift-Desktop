const api = () => window.go.main.App;
const $ = (id) => document.getElementById(id);

let state = null;
let busy = false;
const pings = {};

const protoLabel = {
  "AmneziaWG": "AmneziaWG · UDP",
  "VLESS+Reality": "VLESS Reality · TCP",
  "VLESS+TLS": "VLESS TLS · TCP",
  "VLESS": "VLESS · TCP",
  "Trojan+TLS": "Trojan · TCP",
  "Hysteria 2": "Hysteria 2 · UDP",
  "Shadowsocks": "Shadowsocks",
  "VMess": "VMess",
};

function describe(server) {
  let label = protoLabel[server.protocol] || server.protocol;
  if (server.network === "xhttp") label = "XHTTP Reality · TCP";
  return label;
}

function allServers() {
  return (state?.sources || []).flatMap((s) => s.servers || []);
}

function findServer(id) {
  return allServers().find((s) => s.id === id);
}

function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
}

function shortURL(u) {
  if (u.startsWith("vpn://")) return "Ключ AmneziaWG";
  if (/^[a-z0-9]+:\/\//.test(u) && !u.startsWith("http")) return u.split("://")[0] + "://…";
  try { const x = new URL(u); return x.host + x.pathname.replace(/[^/]{12,}$/, "…"); } catch { return u; }
}

function formatProfile(p) {
  if (!p) return "";
  const parts = [];
  if (p.plan) parts.push("Тариф: " + p.plan);
  if (p.expiry > 0) {
    const d = new Date(p.expiry * 1000);
    const days = Math.ceil((d - Date.now()) / 86400000);
    parts.push(days >= 0 ? `Подписка до ${d.toLocaleDateString("ru-RU")} (${days} дн.)` : "Подписка закончилась");
  } else if (p.expiresAt) {
    parts.push("Подписка до " + p.expiresAt);
  }
  return parts.join(" · ");
}

function render() {
  if (!state) return;
  $("admin-warning").hidden = state.isAdmin;
  $("version").textContent = state.version;

  const power = $("power");
  power.classList.toggle("on", state.connected && !busy);
  power.classList.toggle("busy", busy);
  power.disabled = busy;
  const label = $("status-label");
  label.className = "status-label" + (busy ? " busy" : state.connected ? " on" : "");
  label.textContent = busy ? "Подключение…" : state.connected ? "Подключено" : "Не подключено";
  if (!state.connected) $("latency").textContent = "";

  const current = findServer(state.selected);
  $("current-flag").textContent = current ? current.flag || "🌐" : "🌐";
  $("current-name").textContent = current ? current.name : "Сервер не выбран";
  $("current-proto").textContent = current ? describe(current) : "Добавьте подписку или ключ";

  const profileText = (state.sources || []).map((s) => formatProfile(s.profile)).filter(Boolean)[0] || "";
  $("profile").hidden = !profileText;
  $("profile").textContent = profileText;

  $("notice").hidden = !state.notice;
  $("notice").textContent = state.notice || "";
  $("error").hidden = !state.error;
  $("error").textContent = state.error || "";

  renderServers();
  renderSources();
  renderSettings();
}

function renderServers() {
  const list = $("server-list");
  list.replaceChildren();
  const sources = state.sources || [];
  if (!sources.length) {
    list.append(el("p", "hint", "Серверов пока нет. Откройте «Добавить»."));
    return;
  }
  for (const src of sources) {
    list.append(el("div", "source-title", src.isLink ? "Ключи" : "Подписка · " + shortURL(src.url)));
    for (const s of src.servers || []) {
      const item = el("button", "server-item" + (s.id === state.selected ? " selected" : ""));
      item.append(el("span", "flag", s.flag || "🌐"));
      const text = el("span", "server-text");
      text.append(el("span", "server-name", s.name), el("span", "server-proto", describe(s)));
      item.append(text, el("span", "ping", pings[s.id] || ""));
      item.onclick = () => act(() => api().Select(s.id), true);
      list.append(item);
    }
  }
}

function renderSources() {
  const box = $("sources");
  box.replaceChildren();
  for (const src of state.sources || []) {
    const row = el("div", "source-row");
    row.append(el("span", "", shortURL(src.url) + ` · ${src.servers?.length || 0} серв.`));
    const del = el("button", "", "Удалить");
    del.onclick = () => act(() => api().RemoveSource(src.url));
    row.append(del);
    box.append(row);
  }
}

let settingsDirty = false;
function renderSettings() {
  if (settingsDirty) return;
  const s = state.settings || {};
  $("set-mode").value = s.mode || "rule";
  $("set-ru").checked = !!s.bypassRussia;
  $("set-ads").checked = !!s.blockAds;
  $("set-auto").checked = !!s.autoConnect;
  $("set-autostart").checked = !!s.autoStart;
  $("set-failover").checked = !s.disableFailover;
  $("set-verbose").checked = !!s.verboseLog;
  const mode = s.siteMode || "off";
  $("sites-summary").textContent = mode === "only" ? "Только сайты из списка через VPN"
    : mode === "except" ? "Все сайты, кроме списка, через VPN" : "Выключено";
}

async function act(fn, connecting = false) {
  if (connecting && state?.connected) { busy = true; render(); }
  try {
    state = await fn();
  } catch (e) {
    state = await api().GetState();
  } finally {
    busy = false;
    render();
  }
}

async function togglePower() {
  if (busy) return;
  if (state.connected) return act(() => api().Disconnect());
  busy = true;
  render();
  try {
    state = await api().Connect();
  } catch {
    state = await api().GetState();
  }
  busy = false;
  render();
  if (state.connected) measure();
}

async function measure() {
  $("latency").textContent = "Проверяем соединение…";
  try {
    const ms = await api().TestConnection();
    $("latency").textContent = `Задержка ${ms} мс`;
  } catch (e) {
    $("latency").textContent = String(e).replace(/^Error:\s*/, "");
  }
}

async function pingAll() {
  await Promise.all(allServers().map(async (s) => {
    try { pings[s.id] = (await api().PingServer(s.id)) + " мс"; }
    catch (e) { pings[s.id] = String(e) === "UDP" ? "UDP" : "—"; }
  }));
  renderServers();
}

function show(view) {
  for (const v of ["home", "servers", "add", "settings", "sites"]) $("view-" + v).hidden = v !== view;
  const tab = view === "sites" ? "settings" : view;
  document.querySelectorAll(".tabs button").forEach((b) => b.classList.toggle("active", b.dataset.view === tab));
  if (view === "servers") pingAll();
  if (view === "sites") openSites();
}

function wire() {
  document.querySelectorAll(".tabs button").forEach((b) => (b.onclick = () => show(b.dataset.view)));
  $("power").onclick = togglePower;
  $("current-server").onclick = () => show("servers");
  $("refresh").onclick = () => act(() => api().Refresh()).then(pingAll);
  $("paste").onclick = async () => { $("import-input").value = await api().PasteFromClipboard(); };
  $("open-bot").onclick = () => api().OpenBot();
  $("import").onclick = async () => {
    const value = $("import-input").value.trim();
    if (!value) return;
    $("import").disabled = true;
    try {
      state = await api().Import(value);
      $("import-input").value = "";
      show("servers");
    } catch {
      state = await api().GetState();
      show("home");
    } finally {
      $("import").disabled = false;
      render();
    }
  };
  for (const id of ["set-mode", "set-ru", "set-ads", "set-auto", "set-autostart", "set-failover", "set-verbose"]) {
    $(id).addEventListener("input", () => { settingsDirty = true; });
  }
  $("set-autostart").addEventListener("change", () => {
    // starting with Windows is only useful together with connecting
    if ($("set-autostart").checked) $("set-auto").checked = true;
  });
  $("save-settings").onclick = async () => {
    const settings = {
      mode: $("set-mode").value,
      bypassRussia: $("set-ru").checked,
      blockAds: $("set-ads").checked,
      autoConnect: $("set-auto").checked,
      autoStart: $("set-autostart").checked,
      disableFailover: !$("set-failover").checked,
      verboseLog: $("set-verbose").checked,
    };
    settingsDirty = false;
    await act(() => api().SaveSettings(settings), true);
  };
  $("check-update").onclick = async () => {
    const status = $("update-status");
    status.textContent = "Проверяем…";
    try {
      const u = await api().CheckUpdate();
      if (u.available) {
        showUpdate(u);
        status.textContent = `Доступна версия ${u.version}.`;
        const btn = el("button", "link", " Установить");
        btn.onclick = installUpdate;
        status.append(btn);
      } else {
        status.textContent = "У вас последняя версия.";
      }
    } catch (e) {
      status.textContent = "Не удалось проверить: " + e;
    }
  };
  $("update-install").onclick = installUpdate;
  $("open-logs").onclick = () => api().OpenLogs();
  window.runtime.EventsOn("update", showUpdate);
  window.runtime.EventsOn("update-progress", (p) => {
    const text = p.stage === "install" ? "Устанавливаем, RedShift перезапустится…" : `Скачиваем… ${p.percent}%`;
    $("update-sub").textContent = text;
    $("update-status").textContent = text;
  });
  wireSites();
  window.runtime.EventsOn("state", (s) => { state = s; busy = false; render(); });
  window.runtime.EventsOn("connecting", () => { busy = true; render(); });
  window.runtime.EventsOn("autopick-probing", () => {
    $("notice").hidden = false;
    $("notice").textContent = "Подбираем сервер, который лучше всего работает в вашей сети…";
  });
  window.runtime.EventsOn("failover-probing", (name) => {
    $("notice").hidden = false;
    $("notice").textContent = `«${name}» не отвечает — ищем рабочий сервер…`;
  });
}

window.addEventListener("DOMContentLoaded", async () => {
  wire();
  state = await api().GetState();
  render();
});

const SITES_PAGE = 300;
let sitesList = [];
let sitesShown = SITES_PAGE;
let clearArmed = false;

function editingMode() {
  return $("sites-mode").value;
}

function sitesStatus(text) {
  $("sites-status").textContent = text || "";
}

function plural(n, one, few, many) {
  const m10 = n % 10, m100 = n % 100;
  if (m10 === 1 && m100 !== 11) return one;
  if (m10 >= 2 && m10 <= 4 && (m100 < 10 || m100 >= 20)) return few;
  return many;
}

async function openSites() {
  const mode = state?.settings?.siteMode || "off";
  $("sites-enabled").checked = mode !== "off";
  if (mode !== "off") $("sites-mode").value = mode;
  else {
    try { $("sites-mode").value = localStorage.getItem("sitesMode") || "only"; } catch {}
  }
  $("import-choice").hidden = true;
  sitesStatus("");
  await loadSites();
}

async function loadSites() {
  const view = await api().GetSites(editingMode());
  sitesList = view.entries || [];
  sitesShown = SITES_PAGE;
  renderSitesHint();
  renderSiteList();
  document.querySelector("#view-sites .site-scroll").scrollTop = 0;
}

function renderSitesHint() {
  const on = $("sites-enabled").checked;
  const only = editingMode() === "only";
  $("sites-mode-hint").textContent = !on
    ? "Выключено: весь трафик идёт по обычным правилам. Список можно готовить заранее."
    : only
      ? "Через VPN пойдут только сайты и IP из списка, остальное — напрямую."
      : "Сайты и IP из списка пойдут напрямую, всё остальное — через VPN.";
}

function renderSiteList() {
  const q = $("site-search").value.trim().toLowerCase();
  const filtered = q ? sitesList.filter((e) => e.hostname.includes(q) || (e.ip || "").includes(q)) : sitesList;
  $("site-count").textContent = q
    ? `${filtered.length} из ${sitesList.length}`
    : `${sitesList.length} ${plural(sitesList.length, "запись", "записи", "записей")}`;
  const box = $("site-list");
  box.replaceChildren();
  if (!filtered.length) {
    box.append(el("div", "site-row hint", sitesList.length ? "Ничего не найдено" : "Список пуст. Добавьте сайт или импортируйте файл."));
  }
  for (const e of filtered.slice(0, sitesShown)) {
    const row = el("div", "site-row");
    row.append(el("span", "host", e.hostname));
    if (e.ip) row.append(el("span", "ip", e.ip));
    const del = el("button", "", "×");
    del.title = "Удалить";
    del.onclick = () => sitesChange(() => api().RemoveSites(editingMode(), [e.hostname]), `Удалено: ${e.hostname}`);
    row.append(del);
    box.append(row);
  }
  const more = $("site-more");
  more.replaceChildren();
  if (filtered.length > sitesShown) {
    const btn = el("button", "link", `Показать ещё (${filtered.length - sitesShown})`);
    btn.onclick = () => { sitesShown += SITES_PAGE * 3; renderSiteList(); };
    more.append(btn);
  }
  $("site-export").disabled = !sitesList.length;
  $("site-clear").disabled = !sitesList.length;
}

async function sitesChange(fn, okText) {
  try {
    const r = await fn();
    await loadSites();
    if (typeof okText === "function") sitesStatus(okText(r));
    else if (okText) sitesStatus(okText);
  } catch (e) {
    sitesStatus("Ошибка: " + e);
  }
}

async function applySiteMode() {
  const mode = $("sites-enabled").checked ? editingMode() : "off";
  try { localStorage.setItem("sitesMode", editingMode()); } catch {}
  renderSitesHint();
  try {
    state = await api().SetSiteMode(mode);
    render();
    sitesStatus(state.connected ? "Применено, VPN переподключён." : "");
  } catch (e) {
    sitesStatus("Ошибка: " + e);
  }
}

function wireSites() {
  $("open-sites").onclick = () => show("sites");
  $("sites-back").onclick = () => show("settings");
  $("sites-enabled").onchange = applySiteMode;
  $("sites-mode").onchange = async () => {
    await loadSites();
    if ($("sites-enabled").checked) await applySiteMode();
    else try { localStorage.setItem("sitesMode", editingMode()); } catch {}
  };
  $("site-search").oninput = () => {
    sitesShown = SITES_PAGE;
    renderSiteList();
    document.querySelector("#view-sites .site-scroll").scrollTop = 0;
  };
  const add = () => {
    const text = $("site-input").value.trim();
    if (!text) return;
    sitesChange(() => api().AddSites(editingMode(), text), (r) => {
      $("site-input").value = "";
      return r.added > 0
        ? `Добавлено: ${r.added}` + (r.skipped ? `, пропущено: ${r.skipped}` : "")
        : "Уже есть в списке";
    });
  };
  $("site-add").onclick = add;
  $("site-input").onkeydown = (e) => { if (e.key === "Enter") add(); };
  $("site-import").onclick = () => { $("import-choice").hidden = !$("import-choice").hidden; };
  const doImport = (replace) => {
    $("import-choice").hidden = true;
    sitesChange(() => api().ImportSites(editingMode(), replace), (r) =>
      r.total === 0 && r.added === 0 ? "" :
      (replace ? `Список заменён: ${r.total} ${plural(r.total, "запись", "записи", "записей")}` : `Добавлено: ${r.added}, всего ${r.total}`) +
      (r.skipped ? `, пропущено строк: ${r.skipped}` : ""));
  };
  $("import-add").onclick = () => doImport(false);
  $("import-replace").onclick = () => doImport(true);
  $("site-export").onclick = async () => {
    try {
      const path = await api().ExportSites(editingMode());
      if (path) sitesStatus("Сохранено: " + path);
    } catch (e) {
      sitesStatus("Ошибка: " + e);
    }
  };
  $("site-clear").onclick = () => {
    const btn = $("site-clear");
    if (!clearArmed) {
      clearArmed = true;
      btn.textContent = "Точно очистить?";
      btn.classList.add("confirm");
      setTimeout(() => { clearArmed = false; btn.textContent = "Очистить"; btn.classList.remove("confirm"); }, 4000);
      return;
    }
    clearArmed = false;
    btn.textContent = "Очистить";
    btn.classList.remove("confirm");
    sitesChange(() => api().ClearSites(editingMode()), "Список очищен");
  };
}

let pendingUpdate = null;

function showUpdate(u) {
  if (!u || !u.available) return;
  pendingUpdate = u;
  $("update-banner").hidden = false;
  $("update-title").textContent = `Доступна версия ${u.version}`;
  $("update-sub").textContent = u.changelog || "Нажмите, чтобы обновить";
  $("update-sub").title = u.changelog || "";
}

async function installUpdate() {
  $("update-banner").hidden = false;
  $("update-install").disabled = true;
  $("update-sub").textContent = "Готовим обновление…";
  try {
    await api().InstallUpdate();
  } catch (e) {
    $("update-install").disabled = false;
    $("update-sub").textContent = "Ошибка: " + e;
    $("update-status").textContent = "Ошибка: " + e;
  }
}
