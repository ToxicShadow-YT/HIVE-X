const state = { events: [], attackers: [], stats: null };

function escapeHtml(value) {
  return String(value ?? "").replace(/[&<>"']/g, char => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;"
  }[char]));
}

function timeLabel(value) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "--";
  return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

function riskClass(risk) {
  return risk >= 70 ? "high" : risk >= 45 ? "medium" : "low";
}

async function loadData() {
  const [events, stats, attackers] = await Promise.all([
    fetch("/api/events?limit=100").then(r => r.json()),
    fetch("/api/stats").then(r => r.json()),
    fetch("/api/attackers").then(r => r.json())
  ]);
  state.events = events.events;
  state.stats = stats;
  state.attackers = attackers.attackers;
  render();
}

function renderStats() {
  document.getElementById("total-events").textContent = state.stats.total_events;
  document.getElementById("unique-attackers").textContent = state.stats.unique_attackers;
  document.getElementById("high-risk").textContent = state.stats.high_risk_incidents;
  document.getElementById("event-count").textContent = `${state.events.length} events`;
}

function renderEvents(targetId, limit) {
  const events = limit ? state.events.slice(0, limit) : state.events;
  const target = document.getElementById(targetId);
  target.innerHTML = events.map(event => `
    <div class="event-row">
      <span class="event-time">${escapeHtml(timeLabel(event.timestamp))}</span>
      <span class="protocol">${escapeHtml(event.protocol)}</span>
      <span class="event-action">${escapeHtml(event.action)}</span>
      <span class="event-detail">${escapeHtml(event.details)}</span>
      <span class="risk ${riskClass(event.risk)}">${Number(event.risk)}</span>
    </div>
  `).join("") || `<div class="event-row"><span>No events captured</span></div>`;
}

function renderChart() {
  const protocols = state.stats.protocols || [];
  const max = Math.max(...protocols.map(item => item.count), 1);
  document.getElementById("protocol-chart").innerHTML = protocols.map(item => `
    <div class="bar-row">
      <span>${escapeHtml(item.protocol)}</span>
      <div class="bar-track"><div class="bar-fill" style="width:${Math.round(item.count / max * 100)}%"></div></div>
      <strong>${item.count}</strong>
    </div>
  `).join("") || "<p class=\"event-detail\">No protocol activity</p>";
}

function renderAttackers(targetId) {
  const target = document.getElementById(targetId);
  target.innerHTML = `
    <div class="attacker-row header"><span>Source IP</span><span>Protocols</span><span>Last Seen</span><span>Events</span><span>Risk</span></div>
    ${state.attackers.map(attacker => {
      const risk = attacker.max_risk;
      return `<div class="attacker-row">
        <span class="attacker-ip">${escapeHtml(attacker.source_ip)}</span>
        <span>${escapeHtml(attacker.protocols)}</span>
        <span>${escapeHtml(timeLabel(attacker.last_seen))}</span>
        <span>${attacker.event_count}</span>
        <span class="severity ${riskClass(risk)}">${risk}</span>
      </div>`;
    }).join("") || `<div class="attacker-row"><span>No attackers observed</span></div>`}`;
}

function renderServices() {
  const services = [
    ["SSH", "2222", "Remote login lure", "Captures handshake and login attempts"],
    ["HTTP", "8081", "Fake admin portal", "Records requests and scanner paths"],
    ["FTP", "2121", "Decoy file share", "Logs USER, PASS and LIST commands"],
    ["SMB", "4455", "Windows share lure", "Captures lateral movement probes"],
    ["MySQL", "3307", "Fake database", "Records login and handshake attempts"],
    ["Redis", "6380", "Open cache lure", "Captures unauthenticated commands"],
  ];
  document.getElementById("service-grid").innerHTML = services.map(([name, port, title, detail]) => `
    <article class="service-card">
      <div class="service-card-head"><h2>${name}</h2><span class="service-port">:${port}</span></div>
      <p><strong>${title}</strong><br>${detail}</p>
      <span class="severity low">LISTENING</span>
    </article>
  `).join("");
}

function render() {
  renderStats();
  renderEvents("events-list", 12);
  renderEvents("all-events");
  renderChart();
  renderAttackers("attackers-list");
  renderAttackers("all-attackers");
  renderServices();
}

document.querySelectorAll(".nav-item").forEach(button => {
  button.addEventListener("click", () => {
    document.querySelectorAll(".nav-item").forEach(item => item.classList.remove("active"));
    document.querySelectorAll(".view").forEach(view => view.classList.remove("active"));
    button.classList.add("active");
    document.getElementById(`${button.dataset.view}-view`).classList.add("active");
    document.getElementById("page-title").textContent = button.textContent;
  });
});

document.getElementById("refresh-btn").addEventListener("click", loadData);

const stream = new EventSource("/api/stream");
stream.onmessage = () => loadData();
window.addEventListener("DOMContentLoaded", loadData);
