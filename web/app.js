const view = document.body.dataset.view;
const byId = (id) => document.getElementById(id);
const safe = (value) => String(value ?? "").replace(/[&<>'"]/g, (char) => ({"&":"&amp;","<":"&lt;",">":"&gt;","'":"&#39;",'"':"&quot;"}[char]));
const shortId = (value) => value ? `${value.slice(0, 8)}…` : "—";
const when = (value) => value ? new Date(value).toLocaleString([], {month:"short", day:"2-digit", hour:"2-digit", minute:"2-digit"}) : "—";
const badge = (text, tone = "neutral") => `<span class="badge ${tone}">${safe(text)}</span>`;

async function api(path, options = {}) {
  const response = await fetch(path, {headers:{"Content-Type":"application/json", ...(options.headers || {})}, ...options});
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error || `Request failed (${response.status})`);
  return body;
}

function metric(label, value, detail, tone = "") {
  return `<div class="metric ${tone}"><span class="metric-label">${safe(label)}</span><strong class="metric-value">${safe(value)}</strong><span class="metric-detail">${safe(detail)}</span></div>`;
}

function setConnection(ok, label) {
  byId("health-dot").className = `dot ${ok ? "ok" : "bad"}`;
  byId("health-label").textContent = label;
}

async function loadRuntime() {
  const value = await api("/api/runtime");
  setConnection(value.status === "operational", value.status === "operational" ? "Plant online" : "Attention required");
  return value;
}

function renderOperations(data, runtime) {
  const sessions = data.sessions || [];
  const capacity = data.capacity || {};
  const active = sessions.filter((item) => item.mode !== "idle").length;
  byId("metrics").innerHTML = metric("Active rinks", active, `${sessions.length} sessions registered`, "good") + metric("Condenser load", `${capacity.used_kw || 0} kW`, `${capacity.available_kw || 0} kW available") + metric("Defrost tasks", (data.defrost || []).length, "Current task history") + metric("Runtime issues", runtime.active_issues, runtime.status, runtime.active_issues ? "warning" : "good");
  byId("session-count").textContent = `${sessions.length} current`;
  byId("session-rows").innerHTML = sessions.length ? sessions.map((item) => `<tr><td><strong>${safe(item.rink_id)}</strong></td><td>${safe(item.owner)}</td><td>${badge(item.mode, item.mode === "maintenance" ? "warning" : "")}</td><td>${safe(item.epoch)}</td><td>${when(item.updated_at)}</td></tr>`).join("") : `<tr><td class="empty" colspan="5">No active sessions</td></tr>`;
  const total = Number(capacity.total_kw || 0);
  const used = Number(capacity.used_kw || 0);
  const ratio = total ? Math.max(0, Math.min(100, used / total * 100)) : 0;
  byId("capacity-rail").style.setProperty("--used", `${ratio}%`);
  byId("capacity-rail").innerHTML = `<div class="capacity-used">${safe(used)} kW</div><div class="capacity-free">${safe(capacity.available_kw || 0)} kW free</div>`;
  byId("runtime-rinks").innerHTML = runtime.rinks.map((item) => `<div class="rink-cell"><div class="rink-name"><span>${safe(item.rink_id)}</span>${badge(item.issues.length ? "attention" : "normal", item.issues.length ? "warning" : "")}</div><div class="small">${safe(item.owner || "Unassigned")} · ${safe(item.mode || "idle")}</div><ul class="issue-list">${item.issues.length ? item.issues.map((issue) => `<li>${safe(issue)}</li>`).join("") : "<li>No active issues</li>"}</ul></div>`).join("");
}

function renderEquipment(data, runtime) {
  const equipment = data.equipment || [];
  const alarms = data.alarm_summary || {};
  byId("metrics").innerHTML = metric("Assets online", equipment.length, "Chillers and brine circuits", "good") + metric("Critical alarms", alarms.critical || 0, data.critical_active ? "Intervention required" : "No critical alarm", data.critical_active ? "critical" : "good") + metric("Warnings", alarms.warning || 0, "Active warning queue", alarms.warning ? "warning" : "") + metric("Fresh telemetry", runtime.evidence.filter((item) => item.fresh).length, `${runtime.evidence.length} rink feeds`);
  byId("equipment-count").textContent = `${equipment.length} assets`;
  byId("equipment-rows").innerHTML = equipment.length ? equipment.map((item) => `<tr><td><strong>${safe(item.id)}</strong></td><td>${safe(item.kind)}</td><td>${safe(item.rink_id)}</td><td>${badge(item.state, item.state === "isolated" || item.state === "failed" ? "critical" : "")}</td><td>${safe(item.setpoint)}</td><td>${safe(item.measured)}</td></tr>`).join("") : `<tr><td class="empty" colspan="6">No commissioned assets</td></tr>`;
  byId("evidence-grid").innerHTML = runtime.evidence.map((item) => { const count = Math.min(8, item.thermal_readings + item.humidity_readings); const bars = Array.from({length:8}, (_, index) => `<i style="--h:${index < count ? 30 + index * 8 : 12}%"></i>`).join(""); return `<div class="evidence ${item.fresh ? "" : "stale"}"><div class="rink-name"><span>${safe(item.rink_id)}</span>${badge(item.fresh ? "fresh" : "stale", item.fresh ? "" : "warning")}</div><div class="evidence-bars">${bars}</div><div class="small">${item.thermal_readings} thermal · ${item.humidity_readings} humidity · ${safe(item.available_zones.join(", ") || "no zones")}</div></div>`; }).join("");
}

function renderInterlocks(data, runtime) {
  const permits = data.permits || [];
  const open = permits.filter((item) => item.allowed).length;
  const durable = (data.rinks || []).filter((item) => item.profile_durable).length;
  byId("metrics").innerHTML = metric("Allowed", open, `${permits.length} evaluated`, open ? "good" : "") + metric("Denied", permits.length - open, "Current generation") + metric("Durable profiles", durable, `${(data.rinks || []).length} rink states`) + metric("Ownership issues", runtime.rinks.filter((item) => item.issues.some((issue) => issue.includes("current") || issue.includes("session"))).length, "Session boundary checks", "warning");
  byId("permit-count").textContent = `${permits.length} decisions`;
  byId("permit-rows").innerHTML = permits.length ? permits.map((item) => `<tr><td><strong>${safe(item.rink_id)}</strong></td><td title="${safe(item.session_id)}">${shortId(item.session_id)}</td><td>${badge(item.allowed ? "allowed" : "denied", item.allowed ? "" : "critical")}</td><td>${safe((item.sources || []).join(", ") || "—")}</td><td>${safe((item.reasons || []).join("; ") || "All evidence accepted")}</td></tr>`).join("") : `<tr><td class="empty" colspan="5">No permit decisions</td></tr>`;
  byId("gate-grid").innerHTML = (data.rinks || []).map((item) => `<div class="gate"><div class="rink-name"><span>${safe(item.rink_id)}</span>${badge(item.open ? "open" : "closed", item.open ? "" : "neutral")}</div><p class="small">Profile ${shortId(item.profile_id)} · ${item.profile_durable ? "durable" : "not durable"}</p><p class="small">Session ${shortId(item.session_id)}</p></div>`).join("") || `<div class="empty">No rink gates recorded</div>`;
}

function renderIncidents(data, events, runtime) {
  const incidents = data.incidents || [];
  const active = incidents.filter((item) => item.active);
  byId("metrics").innerHTML = metric("Active incidents", active.length, `${incidents.length} retained`, active.length ? "warning" : "good") + metric("Critical", active.filter((item) => item.severity === "critical").length, "Immediate response", active.some((item) => item.severity === "critical") ? "critical" : "good") + metric("Persisted events", runtime.event_count, "Journal replay source") + metric("Runtime status", runtime.status, `${runtime.active_issues} active issues`, runtime.active_issues ? "warning" : "good");
  byId("incident-count").textContent = `${active.length} active`;
  byId("incident-rows").innerHTML = incidents.length ? incidents.map((item) => `<tr><td>${badge(item.severity, item.severity === "critical" ? "critical" : item.severity === "warning" ? "warning" : "")}</td><td>${safe(item.rink_id)}</td><td>${safe(item.message)}</td><td>${badge(item.active ? "active" : "cleared", item.active ? "warning" : "neutral")}</td><td>${when(item.created_at)}</td><td>${item.active ? `<button class="action-button subtle clear-incident" data-id="${safe(item.id)}">Clear</button>` : ""}</td></tr>`).join("") : `<tr><td class="empty" colspan="6">No incidents recorded</td></tr>`;
  byId("event-stream").innerHTML = (events.events || []).length ? events.events.map((item) => `<div class="event"><time>${when(item.at)}</time><span class="event-kind">${safe(item.kind)}</span><span>${safe(item.rink_id || "plant")} · ${shortId(item.session_id)}</span></div>`).join("") : `<div class="empty">No persisted events</div>`;
  document.querySelectorAll(".clear-incident").forEach((button) => button.addEventListener("click", async () => { await api(`/api/incidents/${button.dataset.id}/clear`, {method:"POST", body:"{}"}); await load(); }));
}

async function load() {
  try {
    const runtime = await loadRuntime();
    if (view === "operations") renderOperations(await api("/api/operations"), runtime);
    if (view === "equipment") renderEquipment(await api("/api/equipment"), runtime);
    if (view === "interlocks") renderInterlocks(await api("/api/interlocks"), runtime);
    if (view === "incidents") renderIncidents(await api("/api/incidents"), await api("/api/events?limit=40"), runtime);
    byId("timestamp").textContent = `Updated ${new Date().toLocaleTimeString([], {hour:"2-digit", minute:"2-digit", second:"2-digit"})}`;
  } catch (error) {
    setConnection(false, error.message);
  }
}

function bindForm(id, statusId, path, map) {
  const form = byId(id);
  if (!form) return;
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const status = byId(statusId);
    status.className = "form-status";
    status.textContent = "Submitting…";
    try {
      const values = Object.fromEntries(new FormData(form));
      const body = map(values);
      await api(path, {method: id === "policy-form" ? "PUT" : "POST", body: JSON.stringify(body)});
      status.textContent = "Applied";
      await load();
    } catch (error) {
      status.className = "form-status error";
      status.textContent = error.message;
    }
  });
}

byId("refresh").addEventListener("click", load);
bindForm("session-form", "session-status", "/api/operations/sessions", (v) => v);
bindForm("policy-form", "policy-status", "/api/equipment/humidity-policy", (v) => ({maximum_dewpoint_c:Number(v.maximum_dewpoint_c), minimum_dwell_seconds:Number(v.minimum_dwell_seconds), maximum_gap_seconds:Number(v.maximum_gap_seconds)}));
bindForm("permit-form", "permit-status", "/api/interlocks/evaluate", (v) => v);
load();
