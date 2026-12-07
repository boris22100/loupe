(() => {
const THEME_KEY = "loupe_theme";
const themeBtns = Array.from(document.querySelectorAll("[data-set-theme]"));
function appliquerTheme(theme, persister = false) {
const t = ["bowiz", "sombre", "clair"].includes(theme) ? theme : "bowiz";
document.documentElement.dataset.theme = t;
themeBtns.forEach((b) => b.classList.toggle("active", b.dataset.setTheme === t));
if (persister) {
try { localStorage.setItem(THEME_KEY, t); } catch (_) {}
}
}
function themeInitial(defautServeur) {
try {
const saved = localStorage.getItem(THEME_KEY);
if (saved) return saved;
} catch (_) {}
return defautServeur || "bowiz";
}
appliquerTheme(themeInitial("bowiz"), false);
themeBtns.forEach((b) => b.addEventListener("click", () => appliquerTheme(b.dataset.setTheme, true)));
const elViewDisabled = document.getElementById("view-disabled");
const elViewLogin = document.getElementById("view-login");
const elViewAdmin = document.getElementById("main-content");
const elBtnLogout = document.getElementById("btn-logout");
const elUserLabel = document.getElementById("admin-user-label");
const elLoginForm = document.getElementById("login-form");
const elLoginUser = document.getElementById("login-user");
const elLoginPass = document.getElementById("login-pass");
const elLoginError = document.getElementById("login-error");
const elDirty = document.getElementById("dirty-indicator");
const elFeedback = document.getElementById("save-feedback");
const elBtnExportYaml = document.getElementById("btn-export-yaml");
const elImportYamlFile = document.getElementById("import-yaml-file");
const elBtnSave = document.getElementById("btn-save-cfg");
const elBtnReload = document.getElementById("btn-reload-cfg");
const elCfgNom = document.getElementById("cfg-nom");
const elCfgSousTitre = document.getElementById("cfg-sous-titre");
const elCfgIntervalle = document.getElementById("cfg-intervalle");
const elCfgTheme = document.getElementById("cfg-theme");
const elCfgConfirm = document.getElementById("cfg-confirm");
const elCfgFuseau = document.getElementById("cfg-fuseau");
const elCfgRet=document.getElementById("cfg-retention");
const elCanauxList = document.getElementById("canaux-list");
const elBtnAddCanal = document.getElementById("btn-add-canal");
const elMaintStatusLine = document.getElementById("maint-status-line");
const elBtnMaintToggle = document.getElementById("btn-maint-toggle");
const elMaintMotif = document.getElementById("maint-motif");
const elMaintDuree = document.getElementById("maint-duree");
const elBtnMaintApply = document.getElementById("btn-maint-apply");
const elBtnAddFenetre = document.getElementById("btn-add-fenetre");
const elFenetresList = document.getElementById("fenetres-list");
const elPubActif = document.getElementById("pub-actif");
const elPubLatence = document.getElementById("pub-latence");
const elPubTitre = document.getElementById("pub-cfg-titre");
const elPubSousTitre = document.getElementById("pub-cfg-sous-titre");
const elPubBandeau = document.getElementById("pub-bandeau");
const elPubMaintOpt = document.getElementById("pub-maint-opt");
const elPubGroupesOpt = document.getElementById("pub-groupes-opt");
const elPubDispo = document.getElementById("pub-dispo");
const elPubHist = document.getElementById("pub-hist");
const elPubTheme = document.getElementById("pub-theme");
const elPubCompteurs = document.getElementById("pub-compteurs");
const elPPublique = document.getElementById("p-publique");
const elPgFile = document.getElementById("pg-file");
const elPgText = document.getElementById("pg-text");
const elPgGroup = document.getElementById("pg-group");
const elPgNewGroupWrap = document.getElementById("pg-new-group-wrap");
const elPgNewGroup = document.getElementById("pg-new-group");
const elPgSiteFilter = document.getElementById("pg-site-filter");
const elPgWithInternal = document.getElementById("pg-with-internal");
const elPgSkipDup = document.getElementById("pg-skip-dup");
const elPgSummary = document.getElementById("pg-summary");
const elPgError = document.getElementById("pg-error");
const elPgPreview = document.getElementById("pg-preview");
const elPgBtnParse = document.getElementById("pg-btn-parse");
const elPgBtnAll = document.getElementById("pg-btn-all");
const elPgBtnNone = document.getElementById("pg-btn-none");
const elPgBtnImport = document.getElementById("pg-btn-import");
const elBulkFile = document.getElementById("bulk-file");
const elBulkGroup = document.getElementById("bulk-group");
const elBulkNewGroupWrap = document.getElementById("bulk-new-group-wrap");
const elBulkNewGroup = document.getElementById("bulk-new-group");
const elBulkMode = document.getElementById("bulk-mode");
const elBulkDomainModeWrap = document.getElementById("bulk-domain-mode-wrap");
const elBulkDomainMode = document.getElementById("bulk-domain-mode");
const elBulkDnsServerWrap = document.getElementById("bulk-dns-server-wrap");
const elBulkDnsServer = document.getElementById("bulk-dns-server");
const elBulkText = document.getElementById("bulk-text");
const elBulkSummary = document.getElementById("bulk-summary");
const elBulkPreview = document.getElementById("bulk-preview");
const elBtnBulkClear = document.getElementById("btn-bulk-clear");
const elBtnBulkApply = document.getElementById("btn-bulk-apply");
const elNewGroupName = document.getElementById("new-group-name");
const elBtnAddGroup = document.getElementById("btn-add-group");
const elAdminGroups = document.getElementById("admin-groups");
const elModalBackdrop = document.getElementById("probe-modal-backdrop");
const elModalTitle = document.getElementById("probe-modal-title");
const elModalClose = document.getElementById("probe-modal-close");
const elModalCancel = document.getElementById("probe-modal-cancel");
const elBtnModalTest = document.getElementById("btn-modal-test");
const elBtnQuickAgent = document.getElementById("btn-quick-agent");
const elBtnModalSaveDeploy = document.getElementById("btn-modal-save-deploy");
const elModalTestResult = document.getElementById("probe-test-result");
const elProbeForm = document.getElementById("probe-form");
const elPNom = document.getElementById("p-nom");
const elPType = document.getElementById("p-type");
const elPDynamic = document.getElementById("p-dynamic-fields");
const elAgBackdrop = document.getElementById("agent-modal-backdrop");
const elAgSub = document.getElementById("ag-modal-sub");
const elAgClose = document.getElementById("ag-modal-close");
const elAgClose2 = document.getElementById("ag-btn-close2");
const elAgEndpoint = document.getElementById("ag-endpoint");
const elAgInterval = document.getElementById("ag-interval");
const elAgArch = document.getElementById("ag-arch");
const elAgDocker = document.getElementById("ag-docker");
const elAgSnippet = document.getElementById("ag-snippet");
const elAgCopy = document.getElementById("ag-btn-copy");
const elAgCopyMsg = document.getElementById("ag-copy-msg");
const agTabBtns = Array.from(document.querySelectorAll("[data-ag-tab]"));
let agCourant = null;
let agTabActif = "compose";
const PORTS_TLS = new Set([443, 465, 636, 853, 993, 995, 8443]);
let cfg = null;
let dirty = false;
let editCtx = null;
let bulkParsed = [];
let pgData = null; // { org, sites, ressources: [{..., checked}] }
function esc(str) {
return String(str ?? "")
.replace(/&/g, "&amp;")
.replace(/</g, "&lt;")
.replace(/>/g, "&gt;")
.replace(/"/g, "&quot;");
}
function dotClass(statut) {
if (statut === "erreur") return "dot dot-erreur";
if (statut === "degrade") return "dot dot-degrade";
if (statut === "vide") return "dot dot-vide";
return "dot dot-ok";
}
function libelleStatut(statut) {
if (statut === "erreur") return "ERREUR";
if (statut === "degrade") return "DÉGRADÉ";
return "OK";
}
function setDirty(state) {
dirty = state;
elDirty.textContent = state ? "Modifications non enregistrées" : "Configuration synchronisée";
elDirty.classList.toggle("dirty", state);
}
function setFeedback(msg, isErr = false) {
elFeedback.textContent = msg;
elFeedback.className = "save-feedback " + (msg ? (isErr ? "err" : "ok") : "");
}
function resumeSonde(s) {
switch (s.type) {
case "agent": return `agent:${s.agent_id || "—"} (timeout ${s.delai_expiration || 90}s)`;
case "pangolin": {
const parts = [];
if (s.url) parts.push(s.url);
if (s.cible_interne) parts.push(`→ ${s.cible_interne}`);
if (s.sso_actif) parts.push("[SSO]");
return parts.join(" ") || "—";
}
case "http": return s.url || "—";
case "tcp":
case "ping":
case "tls": return s.cible || "—";
case "smtp":
case "smtps":
case "imap":
case "imaps": return `${s.cible || "—"}${s.starttls ? " (STARTTLS)" : ""}`;
case "dns": return `${s.domaine || "—"} @ ${s.serveur || "—"}`;
case "adguard": return s.url || "—";
case "docker": return s.socket || "/var/run/docker.sock";
case "docker_conteneur": return s.conteneur || s.cible || "—";
case "systeme": return `CPU ${s.seuil_cpu || 90}% · RAM ${s.seuil_ram || 90}% · Disque ${s.seuil_disque || 85}%`;
case "temperature": return `CPU ${s.seuil_cpu || 80}°C · NVMe ${s.seuil_nvme || 65}°C`;
default: return s.cible || s.url || "—";
}
}
function renderTestResultHTML(res) {
const st = res.statut || "erreur";
const val = res.valeur ? `<strong>${esc(res.valeur)}</strong> · ` : "";
return `
<span class="${dotClass(st)}"></span>
<strong>${esc(libelleStatut(st))}</strong>
<span>(${Number(res.latence_ms || 0)} ms)</span>
<span>— ${val}${esc(res.detail || "")}</span>
`;
}
async function executerTestSonde(sonde) {
const resp = await fetch("/api/admin/tester", {
method: "POST",
headers: { "Content-Type": "application/json" },
body: JSON.stringify(sonde),
});
if (resp.status === 401) {
afficherLogin();
throw new Error("Session expirée");
}
const data = await resp.json();
if (!resp.ok) throw new Error(data.erreur || `HTTP ${resp.status}`);
return data;
}
function renderGeneral() {
elCfgNom.value = cfg.general.nom || "Loupe";
elCfgSousTitre.value = cfg.general.sous_titre || "";
elCfgIntervalle.value = cfg.general.intervalle || "30s";
elCfgTheme.value = cfg.general.theme || "bowiz";
elCfgFuseau.value = cfg.general.fuseau || "Europe/Paris";
elCfgRet.value=cfg.general.retention_jours||30;
elCfgConfirm.value = cfg.alertes.confirmation_echecs || 2;
renderCanaux();
renderMaintenance();
renderStatutPublic();
}
function renderMaintenance() {
const m = cfg.maintenance || { active: false, motif: "", fin_unix: 0, fenetres: [] };
elMaintMotif.value = m.motif || "";
const enCours = Boolean(m.active && (m.fin_unix === 0 || Date.now() / 1000 < m.fin_unix));
if (enCours) {
const fin = m.fin_unix ? ` (jusqu'à ${new Date(m.fin_unix * 1000).toLocaleString("fr-FR")})` : " (sans fin automatique)";
elMaintStatusLine.textContent = `Maintenance manuelle ACTIVE${fin} — alertes en silence.`;
elBtnMaintToggle.textContent = "Désactiver la maintenance";
} else {
elMaintStatusLine.textContent = "Alertes actives (aucune maintenance manuelle en cours).";
elBtnMaintToggle.textContent = "Activer la maintenance";
}
const fenetres = m.fenetres || [];
if (fenetres.length === 0) {
elFenetresList.innerHTML = '<div class="hint-text">Aucune fenêtre planifiée.</div>';
return;
}
elFenetresList.innerHTML = fenetres
.map(
(f, idx) => `
<div class="fenetre-row" data-fen-idx="${idx}">
<input type="text" data-ffield="nom" value="${esc(f.nom)}" placeholder="Sauvegarde nocturne" aria-label="Nom de la fenêtre">
<input type="text" data-ffield="debut" value="${esc(f.debut)}" placeholder="03:00" aria-label="Heure début">
<input type="text" data-ffield="fin" value="${esc(f.fin)}" placeholder="04:00" aria-label="Heure fin">
<input type="text" data-ffield="jours" value="${esc((f.jours || []).join(","))}" placeholder="tous (ou lun,dim)" aria-label="Jours">
<input type="text" data-ffield="groupes" value="${esc((f.groupes || []).join(","))}" placeholder="tous les groupes" aria-label="Groupes">
<label class="check-field"><input type="checkbox" data-ffield="actif" ${f.actif ? "checked" : ""}> Actif</label>
<button type="button" class="btn-danger" data-del-fen="${idx}">Suppr.</button>
</div>
`
)
.join("");
}
function estSondePubliqueEffectif(s) {
if (s.publique === true) return true;
if (s.publique === false) return false;
const t = String(s.type || "").toLowerCase();
if (t !== "http" && t !== "https" && t !== "pangolin") return false;
try {
const h = new URL(s.url || "").hostname.toLowerCase();
if (!h || h === "localhost" || !h.includes(".") || h.endsWith(".local") || h.endsWith(".arpa") || h.endsWith(".internal")) return false;
if (/^(10\.|127\.|192\.168\.|169\.254\.|172\.(1[6-9]|2\d|3[01])\.)/.test(h)) return false;
return true;
} catch (_) { return false; }
}
function renderStatutPublic() {
const sp = cfg.statut_public || {};
elPubActif.checked = sp.actif !== false;
elPubLatence.checked = Boolean(sp.afficher_latence);
elPubBandeau.checked = sp.afficher_bandeau_global !== false;
elPubMaintOpt.checked = sp.afficher_maintenance !== false;
elPubGroupesOpt.checked = sp.afficher_groupes !== false;
elPubDispo.checked = sp.afficher_disponibilite !== false;
elPubHist.checked = sp.afficher_historique !== false;
elPubTheme.checked = sp.afficher_selecteur_theme !== false;
elPubCompteurs.checked = sp.afficher_compteurs !== false;
elPubTitre.value = sp.titre || "Statut des services";
elPubSousTitre.value = sp.sous_titre || "Disponibilité en temps réel";
}
async function basculerMaintenanceRapide(active) {
elBtnMaintToggle.disabled = true;
elBtnMaintApply.disabled = true;
setFeedback("Mise à jour du mode maintenance…");
try {
const resp = await fetch("/api/admin/maintenance", {
method: "POST",
headers: { "Content-Type": "application/json" },
body: JSON.stringify({
active,
motif: elMaintMotif.value.trim(),
duree_min: active ? parseInt(elMaintDuree.value, 10) || 0 : 0,
}),
});
if (resp.status === 401) { afficherLogin(); return; }
const data = await resp.json();
if (!resp.ok) {
setFeedback(data.erreur || "Erreur maintenance", true);
return;
}
cfg.maintenance = data.maintenance || cfg.maintenance;
renderMaintenance();
setFeedback(active ? "Mode maintenance activé (alertes en silence)." : "Mode maintenance désactivé.", false);
} catch (err) {
setFeedback(`Erreur réseau : ${err.message}`, true);
} finally {
elBtnMaintToggle.disabled = false;
elBtnMaintApply.disabled = false;
}
}
elBtnMaintToggle.addEventListener("click", () => {
const m = cfg.maintenance || {};
const enCours = Boolean(m.active && (m.fin_unix === 0 || Date.now() / 1000 < m.fin_unix));
basculerMaintenanceRapide(!enCours);
});
elBtnMaintApply.addEventListener("click", () => basculerMaintenanceRapide(true));
elBtnAddFenetre.addEventListener("click", () => {
cfg.maintenance = cfg.maintenance || { active: false, fenetres: [] };
cfg.maintenance.fenetres = cfg.maintenance.fenetres || [];
cfg.maintenance.fenetres.push({ nom: "Sauvegarde nocturne", debut: "03:00", fin: "04:00", jours: [], groupes: [], actif: true });
renderMaintenance();
setDirty(true);
});
elFenetresList.addEventListener("input", (e) => {
const row = e.target.closest(".fenetre-row");
const field = e.target.dataset.ffield;
if (!row || !field) return;
const idx = parseInt(row.dataset.fenIdx, 10);
const f = cfg.maintenance.fenetres[idx];
if (field === "actif") {
f.actif = e.target.checked;
} else if (field === "jours" || field === "groupes") {
f[field] = e.target.value.split(",").map((x) => x.trim()).filter(Boolean);
} else {
f[field] = e.target.value;
}
setDirty(true);
});
elFenetresList.addEventListener("click", (e) => {
const btn = e.target.closest("[data-del-fen]");
if (!btn) return;
cfg.maintenance.fenetres.splice(parseInt(btn.dataset.delFen, 10), 1);
renderMaintenance();
setDirty(true);
});
[elPubActif, elPubLatence, elPubBandeau, elPubMaintOpt, elPubGroupesOpt, elPubDispo, elPubHist, elPubTheme, elPubCompteurs, elPubTitre, elPubSousTitre].forEach((el) => {
el.addEventListener("input", () => {
cfg.statut_public = {
actif: elPubActif.checked,
afficher_latence: elPubLatence.checked,
afficher_bandeau_global: elPubBandeau.checked,
afficher_maintenance: elPubMaintOpt.checked,
afficher_groupes: elPubGroupesOpt.checked,
afficher_disponibilite: elPubDispo.checked,
afficher_historique: elPubHist.checked,
afficher_selecteur_theme: elPubTheme.checked,
afficher_compteurs: elPubCompteurs.checked,
titre: elPubTitre.value.trim(),
sous_titre: elPubSousTitre.value.trim(),
};
setDirty(true);
});
});
function renderCanaux() {
const canaux = cfg.alertes.canaux || [];
if (canaux.length === 0) {
elCanauxList.innerHTML = '<div class="hint-text">Aucun canal configuré.</div>';
return;
}
elCanauxList.innerHTML = canaux
.map(
(c, idx) => `
<div class="canal-row" data-canal-idx="${idx}">
<input type="text" data-cfield="nom" value="${esc(c.nom)}" placeholder="Nom du canal">
<select data-cfield="type">
${["mattermost", "discord", "ntfy", "webhook"]
.map((t) => `<option value="${t}" ${c.type === t ? "selected" : ""}>${t}</option>`)
.join("")}
</select>
<input type="text" data-cfield="url" value="${esc(c.url)}" placeholder="\${LOUPE_WEBHOOK_URL}">
<button type="button" class="btn-danger" data-del-canal="${idx}">Suppr.</button>
</div>
`
)
.join("");
}
function populateGroupSelect(selectEl, wrapEl, defaultNew) {
const current = selectEl.value;
const opts = (cfg.groupes || [])
.map((g, idx) => `<option value="${idx}">${esc(g.nom)} (${(g.sondes || []).length})</option>`)
.join("");
selectEl.innerHTML = opts + '<option value="__new__">+ Créer un nouveau groupe…</option>';
if (current && Array.from(selectEl.options).some((o) => o.value === current)) {
selectEl.value = current;
} else if (defaultNew) {
const idxPg = (cfg.groupes || []).findIndex((g) => g.nom.toUpperCase().includes("PANGOLIN"));
selectEl.value = idxPg >= 0 ? String(idxPg) : "__new__";
}
wrapEl.classList.toggle("hidden", selectEl.value !== "__new__");
}
function renderGroupSelects() {
populateGroupSelect(elBulkGroup, elBulkNewGroupWrap, false);
populateGroupSelect(elPgGroup, elPgNewGroupWrap, true);
}
let agentsMeta = { version_serveur: "", agents: {} };
async function chargerAgentsMeta() {
try {
const resp = await fetch("/api/admin/agents", { cache: "no-store" });
if (!resp.ok) return;
const data = await resp.json();
agentsMeta = {
version_serveur: data && data.version_serveur ? String(data.version_serveur) : "",
agents: data && data.agents ? data.agents : {},
};
if (typeof renderGroups === "function") {
renderGroups();
}
} catch (_) {}
}
function resoudreAgentId(s) {
if (!s || typeof s !== "object") return "";
if (s.agent_id) return String(s.agent_id).trim();
if (s.cible && String(s.cible).startsWith("agent:")) return String(s.cible).slice(6).trim();
return String(s.id || "").trim();
}
function badgeVersionAgent(s) {
if (!s || s.type !== "agent") return "";
try {
const id = resoudreAgentId(s);
const raw = (agentsMeta && agentsMeta.agents) || {};
const list = Array.isArray(raw) ? raw : Object.values(raw);
const e = (!Array.isArray(raw) && id && raw[id]) || list.find((x) => x && ((x.Rapport && x.Rapport.agent_id === id) || x.agent_id === id));
const ver = String((e && ((e.Rapport && e.Rapport.version) || e.version)) || "").trim();
if (!ver) return ' <span class="hint-text">(sans version)</span>';
const srv = String((agentsMeta && agentsMeta.version_serveur) || "").trim();
const warn = srv && ver !== srv;
return ` <span class="${warn ? "type-tag warn" : "type-tag"}">v${esc(ver)}${warn ? ` · maj (${esc(srv)})` : ""}</span>`;
} catch (_) { return ""; }
}
function renderGroups() {
try {
renderGroupSelects();
const groupes = cfg.groupes || [];
if (groupes.length === 0) {
elAdminGroups.innerHTML = '<div class="muted-text">Aucun groupe configuré. Ajoute un groupe ci-dessus ou importe un blueprint Pangolin.</div>';
return;
}
elAdminGroups.innerHTML = groupes
.map((g, gi) => {
const sondes = g.sondes || [];
const rows = sondes.length
? sondes
.map(
(s, si) => `
<div class="admin-probe-item" data-probe-item="${gi}-${si}">
<div class="admin-probe-row">
<div class="admin-probe-info">
<span class="type-tag">${esc(s.type)}</span><button type="button" class="pub-toggle ${estSondePubliqueEffectif(s) ? "on" : ""}" data-act="toggle-pub" data-gi="${gi}" data-si="${si}" title="Basculer l'affichage sur /statut">${estSondePubliqueEffectif(s) ? "Public" : "Privé"}</button>
<strong>${esc(s.nom)}</strong>${badgeVersionAgent(s)}
<span class="admin-probe-sub" title="${esc(resumeSonde(s))}">${esc(resumeSonde(s))}</span>
</div>
<div class="save-actions">
${s.type === "agent" ? `<button type="button" class="btn-small" data-act="deploy-agent" data-gi="${gi}" data-si="${si}">Déployer</button>` : ""}<button type="button" class="btn-small" data-act="test-probe" data-gi="${gi}" data-si="${si}">Tester</button>
<button type="button" class="btn-small" data-act="up-probe" data-gi="${gi}" data-si="${si}" ${si === 0 ? "disabled" : ""}>↑</button>
<button type="button" class="btn-small" data-act="down-probe" data-gi="${gi}" data-si="${si}" ${si === sondes.length - 1 ? "disabled" : ""}>↓</button>
<button type="button" class="btn-small" data-act="edit-probe" data-gi="${gi}" data-si="${si}">Éditer</button>
<button type="button" class="btn-danger" data-act="del-probe" data-gi="${gi}" data-si="${si}">Suppr.</button>
</div>
</div>
<div class="inline-test-slot hidden" id="test-slot-${gi}-${si}"></div>
</div>
`
)
.join("")
: '<div class="admin-probe-row"><span class="hint-text">Aucune sonde dans ce groupe (badge gris sur le tableau de bord).</span></div>';
return `
<div class="admin-group">
<div class="admin-group-head">
<input class="group-name-input" type="text" value="${esc(g.nom)}" data-group-name="${gi}">
<div class="save-actions">
<button type="button" class="btn-small" data-act="toggle-group-pub" data-gi="${gi}" title="Afficher ou masquer toutes les sondes de ce groupe sur /statut">${sondes.length > 0 && sondes.every(estSondePubliqueEffectif) ? "Masquer /statut" : "Tout sur /statut"}</button>
<button type="button" class="btn-small" data-act="add-probe" data-gi="${gi}">+ Ajouter une sonde</button>
<button type="button" class="btn-small" data-act="up-group" data-gi="${gi}" ${gi === 0 ? "disabled" : ""}>↑</button>
<button type="button" class="btn-small" data-act="down-group" data-gi="${gi}" ${gi === groupes.length - 1 ? "disabled" : ""}>↓</button>
<button type="button" class="btn-danger" data-act="del-group" data-gi="${gi}">Suppr. groupe</button>
</div>
</div>
<div>${rows}</div>
</div>
`;
})
.join("");
} catch (e) {
if (typeof elAdminGroups !== "undefined" && elAdminGroups) elAdminGroups.innerHTML = `<div class="test-result erreur">${esc(e.message || e)}</div>`;
}
}
function ressourcesVisiblesPg() {
if (!pgData) return [];
const filtre = elPgSiteFilter.value;
return pgData.ressources.filter((r) => filtre === "__all__" || r.site === filtre);
}
function renderPgPreview() {
if (!pgData) {
elPgPreview.innerHTML = "";
elPgBtnImport.disabled = true;
elPgBtnAll.classList.add("hidden");
elPgBtnNone.classList.add("hidden");
return;
}
const visibles = ressourcesVisiblesPg();
const coches = visibles.filter((r) => r.checked).length;
const orgTxt = pgData.org ? ` (org : ${pgData.org})` : "";
elPgSummary.textContent = `${visibles.length} ressource(s) affichée(s)${orgTxt} · ${coches} sélectionnée(s)`;
elPgBtnImport.disabled = coches === 0;
elPgBtnImport.textContent = coches > 0 ? `Importer la sélection (${coches})` : "Importer la sélection";
elPgBtnAll.classList.remove("hidden");
elPgBtnNone.classList.remove("hidden");
const showInt = elPgWithInternal.checked;
elPgPreview.innerHTML = visibles
.map(
(r) => `
<label class="pg-row ${r.actif ? "" : "pg-disabled"}">
<input type="checkbox" class="pg-row-check" data-pg-slug="${esc(r.slug)}" ${r.checked ? "checked" : ""}>
<div class="pg-row-main">
<div class="pg-row-top">
<strong>${esc(r.nom)}</strong>
<span class="type-tag">${esc(r.mode)}</span>
${r.sso_actif ? '<span class="sso-tag">SSO</span>' : ""}
${!r.actif ? '<span class="type-tag">DÉSACTIVÉ</span>' : ""}
${r.site ? `<span class="site-tag">${esc(r.site)}</span>` : ""}
</div>
<div class="pg-row-targets">
<span>${esc(r.url || "(pas d'URL HTTP)")}</span>
${r.cible_interne && (showInt || !r.url) ? `<span class="pg-arrow">→ ${esc(r.cible_interne)}</span>` : ""}
</div>
</div>
</label>
`
)
.join("");
}
async function analyserBlueprintTexte(contenu) {
elPgError.classList.add("hidden");
if (!contenu.trim()) {
pgData = null;
elPgSummary.textContent = "Charge un fichier blueprints.yaml ou colle son contenu puis analyse.";
renderPgPreview();
return;
}
elPgBtnParse.disabled = true;
elPgSummary.textContent = "Analyse du blueprint Pangolin…";
try {
const resp = await fetch("/api/admin/pangolin/parse", {
method: "POST",
headers: { "Content-Type": "application/x-yaml; charset=utf-8" },
body: contenu,
});
if (resp.status === 401) {
afficherLogin();
return;
}
const data = await resp.json();
if (!resp.ok) {
pgData = null;
elPgError.textContent = data.erreur || "Impossible d'analyser ce blueprint.";
elPgError.classList.remove("hidden");
elPgSummary.textContent = "Analyse échouée.";
renderPgPreview();
return;
}
data.ressources = (data.ressources || []).map((r) => ({
...r,
checked: Boolean(r.actif),
}));
pgData = data;
elPgSiteFilter.innerHTML =
'<option value="__all__">Tous les sites</option>' +
(data.sites || []).map((s) => `<option value="${esc(s)}">${esc(s)}</option>`).join("");
if (data.org && elPgNewGroup.value.trim() === "PANGOLIN") {
elPgNewGroup.value = "PANGOLIN";
}
renderPgPreview();
} catch (err) {
elPgError.textContent = `Erreur réseau : ${err.message}`;
elPgError.classList.remove("hidden");
} finally {
elPgBtnParse.disabled = false;
}
}
elPgFile.addEventListener("change", (e) => {
const file = e.target.files?.[0];
if (!file) return;
const reader = new FileReader();
reader.onload = () => {
const texte = String(reader.result || "");
elPgText.value = texte;
analyserBlueprintTexte(texte);
elPgFile.value = "";
};
reader.readAsText(file);
});
elPgBtnParse.addEventListener("click", () => analyserBlueprintTexte(elPgText.value));
elPgGroup.addEventListener("change", () => {
elPgNewGroupWrap.classList.toggle("hidden", elPgGroup.value !== "__new__");
});
elPgSiteFilter.addEventListener("change", renderPgPreview);
elPgWithInternal.addEventListener("change", renderPgPreview);
elPgPreview.addEventListener("change", (e) => {
if (!pgData || !e.target.dataset.pgSlug) return;
const item = pgData.ressources.find((r) => r.slug === e.target.dataset.pgSlug);
if (item) {
item.checked = e.target.checked;
renderPgPreview();
}
});
elPgBtnAll.addEventListener("click", () => {
ressourcesVisiblesPg().forEach((r) => { r.checked = true; });
renderPgPreview();
});
elPgBtnNone.addEventListener("click", () => {
ressourcesVisiblesPg().forEach((r) => { r.checked = false; });
renderPgPreview();
});
elPgBtnImport.addEventListener("click", () => {
if (!pgData) return;
const selection = ressourcesVisiblesPg().filter((r) => r.checked);
if (selection.length === 0) return;
let gi;
if (elPgGroup.value === "__new__") {
const nom = elPgNewGroup.value.trim() || "PANGOLIN";
cfg.groupes.push({ nom: nom.toUpperCase(), sondes: [] });
gi = cfg.groupes.length - 1;
} else {
gi = parseInt(elPgGroup.value, 10);
}
if (!cfg.groupes[gi]) return;
const existURLs = new Set();
const existNoms = new Set();
if (elPgSkipDup.checked) {
for (const g of cfg.groupes) {
for (const s of g.sondes || []) {
if (s.url) existURLs.add(s.url.toLowerCase().replace(/\/+$/, ""));
if (s.nom) existNoms.add(s.nom.toLowerCase().trim());
}
}
}
const withInt = elPgWithInternal.checked;
let ajoutes = 0;
let ignores = 0;
for (const r of selection) {
const normURL = (r.url || "").toLowerCase().replace(/\/+$/, "");
const normNom = (r.nom || "").toLowerCase().trim();
if (elPgSkipDup.checked && ((normURL && existURLs.has(normURL)) || (!normURL && existNoms.has(normNom)))) {
ignores++;
continue;
}
const sonde = {
nom: r.nom,
type: "pangolin",
};
if (r.url) sonde.url = r.url;
if (r.verifier_tls) sonde.verifier_tls = true;
if (r.sso_actif) sonde.sso_actif = true;
if (r.cible_interne && (withInt || !r.url)) sonde.cible_interne = r.cible_interne;
if (r.site) sonde.site_pangolin = r.site;
cfg.groupes[gi].sondes.push(sonde);
if (normURL) existURLs.add(normURL);
existNoms.add(normNom);
ajoutes++;
}
renderGroups();
elPgGroup.value = String(gi);
elPgNewGroupWrap.classList.add("hidden");
if (ajoutes > 0) {
setDirty(true);
const dupMsg = ignores > 0 ? ` (${ignores} doublon(s) ignoré(s))` : "";
setFeedback(`${ajoutes} ressource(s) Pangolin ajoutée(s)${dupMsg} — pense à enregistrer.`, false);
} else {
setFeedback(`Aucune nouvelle sonde ajoutée (${ignores} doublon(s) déjà présent(s)).`, false);
}
});
function renderProbeFields(type, s = {}) {
const val = (k, def = "") => (s[k] !== undefined && s[k] !== null && s[k] !== "" ? s[k] : def);
let html = "";
switch (type) {
case "agent": {
const autoSec = val("agent_secret") || genererSecretHex();
html = `
<div class="form-grid-2">
<label class="field"><span>Identifiant unique (<code>AGENT_ID</code>)</span><input name="agent_id" type="text" required value="${esc(val("agent_id"))}" placeholder="ex: pidns ou nas-boris"></label>
<label class="field"><span>Expiration battement (secondes)</span><input name="delai_expiration" type="number" value="${esc(val("delai_expiration", 90))}"></label>
</div>
<label class="field"><span>Secret partagé (<code>AGENT_SECRET</code> ou <code>\${VAR}</code>)</span><div class="inline-add"><input name="agent_secret" type="text" required style="flex:1" value="${esc(autoSec)}"><button type="button" class="btn-secondary" id="btn-gen-secret">Générer</button></div></label>
<div class="form-grid-3">
<label class="field"><span>Seuil CPU (%)</span><input name="seuil_cpu" type="number" value="${esc(val("seuil_cpu", 90))}"></label>
<label class="field"><span>Seuil RAM (%)</span><input name="seuil_ram" type="number" value="${esc(val("seuil_ram", 90))}"></label>
<label class="field"><span>Seuil Disque (%)</span><input name="seuil_disque" type="number" value="${esc(val("seuil_disque", 85))}"></label>
</div>
<div class="form-grid-2">
<label class="field"><span>Seuil Temp CPU (°C)</span><input name="seuil_temp_cpu" type="number" value="${esc(val("seuil_temp_cpu", 80))}"></label>
<label class="field"><span>Seuil NVMe (°C)</span><input name="seuil_nvme" type="number" value="${esc(val("seuil_nvme", 65))}"></label>
</div>`;
break;
}
case "pangolin":
html = `
<label class="field"><span>URL publique Pangolin (https://...)</span><input name="url" type="text" value="${esc(val("url"))}" placeholder="https://borismallach.fr"></label>
<label class="field"><span>Cible interne (http://, https:// ou tcp://hôte:port)</span><input name="cible_interne" type="text" value="${esc(val("cible_interne"))}" placeholder="https://linkstack-linkstack-1:443"></label>
<div class="form-grid-2">
<label class="field"><span>Site Pangolin (optionnel)</span><input name="site_pangolin" type="text" value="${esc(val("site_pangolin"))}" placeholder="favorable-gunnisons-prairie-dog"></label>
<label class="field"><span>Code HTTP attendu (0 = auto)</span><input name="code_attendu" type="number" value="${esc(val("code_attendu"))}"></label>
</div>
<div class="form-grid-2">
<label class="check-field"><input name="verifier_tls" type="checkbox" ${s.verifier_tls !== false ? "checked" : ""}> Vérifier l'expiration TLS</label>
<label class="check-field"><input name="sso_actif" type="checkbox" ${s.sso_actif ? "checked" : ""}> Protégé par SSO Pangolin</label>
</div>`;
break;
case "http":
html = `
<label class="field"><span>URL (http:// ou https://)</span><input name="url" type="text" required value="${esc(val("url"))}" placeholder="https://example.org"></label>
<div class="form-grid-2">
<label class="field"><span>Code HTTP attendu</span><input name="code_attendu" type="number" value="${esc(val("code_attendu", 200))}"></label>
<label class="check-field" style="margin-top:20px;"><input name="verifier_tls" type="checkbox" ${s.verifier_tls ? "checked" : ""}> Vérifier l'expiration TLS</label>
</div>`;
break;
case "ping":
html = `<label class="field"><span>Adresse IP ou nom d'hôte</span><input name="cible" type="text" required value="${esc(val("cible"))}" placeholder="192.168.1.1"></label>`;
break;
case "tcp":
html = `<label class="field"><span>Hôte et port (hôte:port)</span><input name="cible" type="text" required value="${esc(val("cible"))}" placeholder="host.docker.internal:22"></label>`;
break;
case "smtp":
case "imap":
html = `<label class="field"><span>Hôte et port (hôte:port)</span><input name="cible" type="text" required value="${esc(val("cible"))}" placeholder="mail.example.org:587"></label><label class="check-field"><input name="starttls" type="checkbox" ${s.starttls ? "checked" : ""}> Négocier STARTTLS</label>`;
break;
case "smtps":
case "imaps":
html = `<label class="field"><span>Hôte et port (hôte:port)</span><input name="cible" type="text" required value="${esc(val("cible"))}" placeholder="mail.example.org:993"></label>`;
break;
case "tls":
html = `
<div class="form-grid-2">
<label class="field"><span>Cible (hôte:port)</span><input name="cible" type="text" required value="${esc(val("cible"))}" placeholder="mail.mallach.fr:993"></label>
<label class="field"><span>Nom serveur SNI (optionnel)</span><input name="nom_serveur" type="text" value="${esc(val("nom_serveur"))}"></label>
</div>
<div class="form-grid-2">
<label class="field"><span>Alerte dégradée (jours)</span><input name="jours_alerte" type="number" value="${esc(val("jours_alerte", 14))}"></label>
<label class="field"><span>Alerte critique (jours)</span><input name="jours_critique" type="number" value="${esc(val("jours_critique", 3))}"></label>
</div>`;
break;
case "dns":
html = `
<div class="form-grid-2">
<label class="field"><span>Serveur DNS (IP ou IP:port)</span><input name="serveur" type="text" required value="${esc(val("serveur", "192.168.1.6"))}"></label>
<label class="field"><span>Domaine à résoudre</span><input name="domaine" type="text" required value="${esc(val("domaine"))}" placeholder="example.org"></label>
</div>`;
break;
case "adguard":
html = `
<label class="field"><span>URL API AdGuard Home</span><input name="url" type="text" required value="${esc(val("url", "http://192.168.1.6:8080"))}"></label>
<div class="form-grid-2">
<label class="field"><span>Utilisateur (ou \${ADGUARD_USER})</span><input name="utilisateur" type="text" value="${esc(val("utilisateur", "${ADGUARD_USER}"))}"></label>
<label class="field"><span>Mot de passe (ou \${ADGUARD_PASS})</span><input name="mot_de_passe" type="text" value="${esc(val("mot_de_passe", "${ADGUARD_PASS}"))}"></label>
</div>`;
break;
case "docker":
html = `
<label class="field"><span>Socket Docker</span><input name="socket" type="text" value="${esc(val("socket", "/var/run/docker.sock"))}"></label>
<label class="field"><span>Conteneurs ignorés (séparés par virgule)</span><input name="ignorer" type="text" value="${esc((s.ignorer || []).join(", "))}" placeholder="ex: backup-job, watchtower"></label>`;
break;
case "docker_conteneur":
html = `
<div class="form-grid-2">
<label class="field"><span>Nom exact du conteneur</span><input name="conteneur" type="text" required value="${esc(val("conteneur", val("cible")))}" placeholder="nextcloud"></label>
<label class="field"><span>Socket Docker</span><input name="socket" type="text" value="${esc(val("socket", "/var/run/docker.sock"))}"></label>
</div>`;
break;
case "systeme":
html = `
<div class="form-grid-3">
<label class="field"><span>Seuil CPU (%)</span><input name="seuil_cpu" type="number" value="${esc(val("seuil_cpu", 90))}"></label>
<label class="field"><span>Seuil RAM (%)</span><input name="seuil_ram" type="number" value="${esc(val("seuil_ram", 90))}"></label>
<label class="field"><span>Seuil Disque (%)</span><input name="seuil_disque" type="number" value="${esc(val("seuil_disque", 85))}"></label>
</div>
<div class="form-grid-2">
<label class="field"><span>Chemin disque (optionnel)</span><input name="chemin_disque" type="text" value="${esc(val("chemin_disque"))}" placeholder="/host/rootfs"></label>
<label class="field"><span>Chemin proc (optionnel)</span><input name="chemin_proc" type="text" value="${esc(val("chemin_proc"))}" placeholder="/host/proc"></label>
</div>`;
break;
case "temperature":
html = `
<div class="form-grid-2">
<label class="field"><span>Seuil CPU (°C)</span><input name="seuil_cpu" type="number" value="${esc(val("seuil_cpu", 80))}"></label>
<label class="field"><span>Seuil NVMe (°C)</span><input name="seuil_nvme" type="number" value="${esc(val("seuil_nvme", 65))}"></label>
</div>
<label class="field"><span>Chemin sysfs (optionnel)</span><input name="chemin_sys" type="text" value="${esc(val("chemin_sys"))}" placeholder="/host/sys"></label>`;
break;
}
elPDynamic.innerHTML = html;
}
function construireSondeDepuisForm() {
const fd = new FormData(elProbeForm);
const type = elPType.value;
const sonde = { nom: elPNom.value.trim(), type };
if (elPPublique.value === "true") sonde.publique = true;
else if (elPPublique.value === "false") sonde.publique = false;
const getStr = (k) => String(fd.get(k) || "").trim();
const getInt = (k) => {
const v = parseInt(getStr(k), 10);
return Number.isFinite(v) && v > 0 ? v : 0;
};
switch (type) {
case "agent":
sonde.agent_id = getStr("agent_id");
sonde.agent_secret = getStr("agent_secret");
if (getInt("delai_expiration")) sonde.delai_expiration = getInt("delai_expiration");
if (getInt("seuil_cpu")) sonde.seuil_cpu = getInt("seuil_cpu");
if (getInt("seuil_ram")) sonde.seuil_ram = getInt("seuil_ram");
if (getInt("seuil_disque")) sonde.seuil_disque = getInt("seuil_disque");
if (getInt("seuil_temp_cpu")) sonde.seuil_temp_cpu = getInt("seuil_temp_cpu");
if (getInt("seuil_nvme")) sonde.seuil_nvme = getInt("seuil_nvme");
break;
case "pangolin":
if (getStr("url")) sonde.url = getStr("url");
if (getStr("cible_interne")) sonde.cible_interne = getStr("cible_interne");
if (getStr("site_pangolin")) sonde.site_pangolin = getStr("site_pangolin");
if (getInt("code_attendu")) sonde.code_attendu = getInt("code_attendu");
sonde.verifier_tls = elProbeForm.querySelector('input[name="verifier_tls"]')?.checked || false;
sonde.sso_actif = elProbeForm.querySelector('input[name="sso_actif"]')?.checked || false;
break;
case "http":
sonde.url = getStr("url");
if (getInt("code_attendu")) sonde.code_attendu = getInt("code_attendu");
sonde.verifier_tls = elProbeForm.querySelector('input[name="verifier_tls"]')?.checked || false;
break;
case "ping":
case "tcp":
case "smtps":
case "imaps":
sonde.cible = getStr("cible");
break;
case "smtp":
case "imap":
sonde.cible = getStr("cible");
sonde.starttls = elProbeForm.querySelector('input[name="starttls"]')?.checked || false;
break;
case "tls":
sonde.cible = getStr("cible");
if (getStr("nom_serveur")) sonde.nom_serveur = getStr("nom_serveur");
if (getInt("jours_alerte")) sonde.jours_alerte = getInt("jours_alerte");
if (getInt("jours_critique")) sonde.jours_critique = getInt("jours_critique");
break;
case "dns":
sonde.serveur = getStr("serveur");
sonde.domaine = getStr("domaine");
break;
case "adguard":
sonde.url = getStr("url");
if (getStr("utilisateur")) sonde.utilisateur = getStr("utilisateur");
if (getStr("mot_de_passe")) sonde.mot_de_passe = getStr("mot_de_passe");
break;
case "docker":
if (getStr("socket")) sonde.socket = getStr("socket");
if (getStr("ignorer")) {
sonde.ignorer = getStr("ignorer").split(",").map((x) => x.trim()).filter(Boolean);
}
break;
case "docker_conteneur":
sonde.conteneur = getStr("conteneur");
if (getStr("socket")) sonde.socket = getStr("socket");
break;
case "systeme":
if (getInt("seuil_cpu")) sonde.seuil_cpu = getInt("seuil_cpu");
if (getInt("seuil_ram")) sonde.seuil_ram = getInt("seuil_ram");
if (getInt("seuil_disque")) sonde.seuil_disque = getInt("seuil_disque");
if (getStr("chemin_disque")) sonde.chemin_disque = getStr("chemin_disque");
if (getStr("chemin_proc")) sonde.chemin_proc = getStr("chemin_proc");
break;
case "temperature":
if (getInt("seuil_cpu")) sonde.seuil_cpu = getInt("seuil_cpu");
if (getInt("seuil_nvme")) sonde.seuil_nvme = getInt("seuil_nvme");
if (getStr("chemin_sys")) sonde.chemin_sys = getStr("chemin_sys");
break;
}
return sonde;
}
function ouvrirModalSonde(gi, si) {
editCtx = { gi, si };
const existante = si >= 0 ? cfg.groupes[gi].sondes[si] : { type: "http", code_attendu: 200, verifier_tls: true };
elModalTitle.textContent = si >= 0 ? "Modifier la sonde" : `Ajouter une sonde — ${cfg.groupes[gi].nom}`;
elPNom.value = existante.nom || "";
elPType.value = existante.type || "http";
elPPublique.value = existante.publique === true ? "true" : existante.publique === false ? "false" : "auto";
renderProbeFields(elPType.value, existante);
elBtnModalSaveDeploy.classList.toggle("hidden", elPType.value !== "agent");
elModalTestResult.className = "test-result hidden";
elModalTestResult.innerHTML = "";
elModalBackdrop.classList.remove("hidden");
elModalBackdrop.setAttribute("aria-hidden", "false");
elPNom.focus();
}
function fermerModalSonde() {
editCtx = null;
elModalBackdrop.classList.add("hidden");
elModalBackdrop.setAttribute("aria-hidden", "true");
}
elPType.addEventListener("change", () => {
renderProbeFields(elPType.value, {});
elBtnModalSaveDeploy.classList.toggle("hidden", elPType.value !== "agent");
elModalTestResult.className = "test-result hidden";
});
function slugAgent(s) {
return String(s || "").toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "");
}
elPNom.addEventListener("input", () => {
if (elPType.value !== "agent") return;
const inp = elPDynamic.querySelector('input[name="agent_id"]');
if (inp && !inp.dataset.manual) inp.value = slugAgent(elPNom.value);
});
elPDynamic.addEventListener("input", (e) => {
if (e.target && e.target.name === "agent_id") e.target.dataset.manual = "1";
});
if (elBtnQuickAgent) {
elBtnQuickAgent.addEventListener("click", () => {
if (!cfg.groupes || cfg.groupes.length === 0) cfg.groupes = [{ nom: "INFRASTRUCTURE", sondes: [] }];
let gi = cfg.groupes.findIndex((g) => /infra|noeud|serveur/i.test(g.nom));
if (gi < 0) gi = 0;
ouvrirModalSonde(gi, -1);
elPType.value = "agent";
renderProbeFields("agent", {});
elBtnModalSaveDeploy.classList.remove("hidden");
elPNom.placeholder = "Ex: NAS Boris ou pidns";
elPNom.focus();
});
}
elBtnModalSaveDeploy.addEventListener("click", async () => {
if (!editCtx || !elProbeForm.reportValidity()) return;
const sonde = construireSondeDepuisForm();
const grp = cfg.groupes[editCtx.gi];
if (editCtx.si >= 0) grp.sondes[editCtx.si] = sonde;
else grp.sondes.push(sonde);
fermerModalSonde();
renderGroups();
setDirty(true);
const ok = await sauvegarderConfig();
if (ok) ouvrirModalAgent(sonde);
});
elBtnModalTest.addEventListener("click", async () => {
if (!elProbeForm.reportValidity()) return;
const sonde = construireSondeDepuisForm();
elBtnModalTest.disabled = true;
elModalTestResult.className = "test-result";
elModalTestResult.textContent = "Test en cours…";
try {
const res = await executerTestSonde(sonde);
elModalTestResult.className = `test-result ${res.statut || "erreur"}`;
elModalTestResult.innerHTML = renderTestResultHTML(res);
} catch (err) {
elModalTestResult.className = "test-result erreur";
elModalTestResult.textContent = `Échec du test : ${err.message}`;
} finally {
elBtnModalTest.disabled = false;
}
});
elProbeForm.addEventListener("submit", (e) => {
e.preventDefault();
if (!editCtx) return;
const sonde = construireSondeDepuisForm();
const grp = cfg.groupes[editCtx.gi];
if (editCtx.si >= 0) {
grp.sondes[editCtx.si] = sonde;
} else {
grp.sondes.push(sonde);
}
fermerModalSonde();
renderGroups();
setDirty(true);
setFeedback("");
});
function genererSecretHex() {
const b = new Uint8Array(24);
crypto.getRandomValues(b);
return Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");
}
elPDynamic.addEventListener("click", (e) => {
if (e.target && e.target.id === "btn-gen-secret") {
const inp = elPDynamic.querySelector('input[name="agent_secret"]');
if (inp) inp.value = genererSecretHex();
}
});
function genererSnippetAgent() {
if (!agCourant) return;
const ep = (elAgEndpoint.value.trim() || window.location.origin).replace(/\/+$/, "");
const id = agCourant.agent_id || "mon-noeud";
const sec = agCourant.agent_secret || "CHANGER_SECRET";
const itv = elAgInterval.value.trim() || "30s";
const arch = elAgArch.value || "amd64";
const withDocker = elAgDocker.checked;
if (agTabActif === "compose") {
const s2 = "  ", s4 = "    ", s6 = "      ";
const lines = [
"services:",
s2 + "loupe-agent:",
s4 + "image: ghcr.io/boris22100/loupe:latest",
s4 + `container_name: loupe-agent-${id}`,
s4 + 'command: ["--agent"]',
s4 + "restart: unless-stopped",
s4 + "environment:",
s6 + `- LOUPE_ENDPOINT=${ep}`,
s6 + `- AGENT_ID=${id}`,
s6 + `- AGENT_SECRET=${sec}`,
s6 + `- AGENT_INTERVAL=${itv}`,
s6 + "# - AGENT_PROCESSUS=stalwart-mail,nginx",
s6 + "# - AGENT_BUFFER_MAX=60",
];
if (withDocker) {
lines.push(s4 + "group_add:", s6 + '- "999"');
}
lines.push(
s4 + "volumes:",
s6 + "- /proc:/host/proc:ro",
s6 + "- /sys:/host/sys:ro",
s6 + "- /:/host/rootfs:ro",
);
if (withDocker) {
lines.push(s6 + "- /var/run/docker.sock:/var/run/docker.sock:ro");
}
elAgSnippet.textContent = lines.join("\n");
return;
}
if (agTabActif === "run") {
const dFlag = withDocker ? ' -v /var/run/docker.sock:/var/run/docker.sock:ro' : "";
elAgSnippet.textContent =
`docker run -d --name loupe-agent-${id} --restart unless-stopped \\\n` +
`  -e LOUPE_ENDPOINT="${ep}" -e AGENT_ID="${id}" -e AGENT_SECRET="${sec}" -e AGENT_INTERVAL="${itv}" \\\n` +
`  -v /proc:/host/proc:ro -v /sys:/host/sys:ro -v /:/host/rootfs:ro${dFlag} \\\n` +
`  ghcr.io/boris22100/loupe:latest --agent`;
return;
}
elAgSnippet.textContent = [
`# Installation systemd (${arch}) — à exécuter en root ou via sudo`,
`curl -fsSL https://github.com/boris22100/loupe/releases/latest/download/loupe-linux-${arch} -o /usr/local/bin/loupe`,
"chmod 755 /usr/local/bin/loupe",
"id -u loupe-agent >/dev/null 2>&1 || useradd -r -s /usr/sbin/nologin loupe-agent",
...(withDocker ? ["usermod -aG docker loupe-agent 2>/dev/null || true"] : []),
"cat <<'ENV' > /etc/loupe-agent.env",
`LOUPE_ENDPOINT=${ep}`,
`AGENT_ID=${id}`,
`AGENT_SECRET=${sec}`,
`AGENT_INTERVAL=${itv}`,
"# AGENT_PROCESSUS=stalwart-mail,nginx",
"# AGENT_BUFFER_MAX=60",
"ENV",
"chmod 600 /etc/loupe-agent.env && chown loupe-agent:loupe-agent /etc/loupe-agent.env",
"cat <<'UNIT' > /etc/systemd/system/loupe-agent.service",
"[Unit]",
"Description=Loupe Agent Push",
"After=network-online.target",
"Wants=network-online.target",
"[Service]",
"Type=simple",
"User=loupe-agent",
"EnvironmentFile=/etc/loupe-agent.env",
"ExecStart=/usr/local/bin/loupe --agent",
"Restart=always",
"RestartSec=5",
"NoNewPrivileges=true",
"ProtectSystem=strict",
"ProtectHome=true",
"[Install]",
"WantedBy=multi-user.target",
"UNIT",
"systemctl daemon-reload && systemctl enable --now loupe-agent",
].join("\n");
}
function ouvrirModalAgent(sonde) {
agCourant = sonde;
elAgSub.textContent = `${sonde.nom} · AGENT_ID=${sonde.agent_id || "—"}`;
if (!elAgEndpoint.value) elAgEndpoint.value = window.location.origin;
elAgCopyMsg.textContent = "";
genererSnippetAgent();
elAgBackdrop.classList.remove("hidden");
elAgBackdrop.setAttribute("aria-hidden", "false");
}
function fermerModalAgent() {
agCourant = null;
elAgBackdrop.classList.add("hidden");
elAgBackdrop.setAttribute("aria-hidden", "true");
}
const elAgPanel = document.getElementById("ag-panel");
function activerOngletAgent(btn) {
agTabActif = btn.dataset.agTab;
agTabBtns.forEach((x) => {
const sel = x === btn;
x.classList.toggle("active", sel);
x.setAttribute("aria-selected", sel ? "true" : "false");
x.setAttribute("tabindex", sel ? "0" : "-1");
});
if (elAgPanel && btn.id) elAgPanel.setAttribute("aria-labelledby", btn.id);
genererSnippetAgent();
}
agTabBtns.forEach((b, idx) => {
b.addEventListener("click", () => activerOngletAgent(b));
b.addEventListener("keydown", (e) => {
let cible = -1;
if (e.key === "ArrowRight") cible = (idx + 1) % agTabBtns.length;
else if (e.key === "ArrowLeft") cible = (idx - 1 + agTabBtns.length) % agTabBtns.length;
else if (e.key === "Home") cible = 0;
else if (e.key === "End") cible = agTabBtns.length - 1;
if (cible >= 0) {
e.preventDefault();
agTabBtns[cible].focus();
activerOngletAgent(agTabBtns[cible]);
}
});
});
[elAgEndpoint, elAgInterval, elAgArch, elAgDocker].forEach((el) => el.addEventListener("input", genererSnippetAgent));
elAgClose.addEventListener("click", fermerModalAgent);
elAgClose2.addEventListener("click", fermerModalAgent);
elAgBackdrop.addEventListener("click", (e) => { if (e.target === elAgBackdrop) fermerModalAgent(); });
elAgCopy.addEventListener("click", async () => {
try {
await navigator.clipboard.writeText(elAgSnippet.textContent);
elAgCopyMsg.textContent = "Copié dans le presse-papiers.";
elAgCopyMsg.className = "save-feedback ok";
} catch (_) {
elAgCopyMsg.textContent = "Sélectionne le bloc manuellement.";
elAgCopyMsg.className = "save-feedback err";
}
});
elModalClose.addEventListener("click", fermerModalSonde);
elModalCancel.addEventListener("click", fermerModalSonde);
elModalBackdrop.addEventListener("click", (e) => {
if (e.target === elModalBackdrop) fermerModalSonde();
});
elBtnExportYaml.addEventListener("click", async () => {
if (dirty && !confirm("Des modifications ne sont pas encore enregistrées. Exporter tout de même le fichier YAML actuellement sauvegardé sur le serveur ?")) {
return;
}
setFeedback("Export YAML…");
try {
const resp = await fetch("/api/admin/config/yaml", { cache: "no-store" });
if (resp.status === 401) {
afficherLogin();
return;
}
if (!resp.ok) {
const data = await resp.json().catch(() => ({}));
setFeedback(data.erreur || `Erreur export HTTP ${resp.status}`, true);
return;
}
const blob = await resp.blob();
const cd = resp.headers.get("Content-Disposition") || "";
const match = cd.match(/filename="?([^"]+)"?/i);
const nom = match ? match[1] : "loupe.yml";
const url = URL.createObjectURL(blob);
const a = document.createElement("a");
a.href = url;
a.download = nom;
document.body.appendChild(a);
a.click();
a.remove();
URL.revokeObjectURL(url);
setFeedback(`Fichier ${nom} téléchargé.`, false);
} catch (err) {
setFeedback(`Erreur export : ${err.message}`, true);
}
});
elImportYamlFile.addEventListener("change", (e) => {
const file = e.target.files?.[0];
if (!file) return;
if (!confirm(`Remplacer toute la configuration actuelle par le fichier "${file.name}" ?`)) {
elImportYamlFile.value = "";
return;
}
const reader = new FileReader();
reader.onload = async () => {
setFeedback("Validation et import YAML…");
try {
const resp = await fetch("/api/admin/config/yaml", {
method: "POST",
headers: { "Content-Type": "application/x-yaml; charset=utf-8" },
body: String(reader.result || ""),
});
if (resp.status === 401) {
afficherLogin();
return;
}
const data = await resp.json();
if (!resp.ok) {
setFeedback(data.erreur || "Import YAML refusé", true);
return;
}
await chargerConfig();
await chargerAgentsMeta();
setFeedback(`YAML "${file.name}" importé et rechargé à chaud.`, false);
} catch (err) {
setFeedback(`Erreur import : ${err.message}`, true);
} finally {
elImportYamlFile.value = "";
}
};
reader.readAsText(file);
});
function nettoyerHote(raw) {
return raw.replace(/^https?:\/\//i, "").split("/")[0].trim();
}
function analyserLigne(ligneBrute, mode, domainMode, dnsServeur) {
let customNom = "";
let cible = ligneBrute.trim();
if (cible.includes("|")) {
const idx = cible.indexOf("|");
customNom = cible.slice(0, idx).trim();
cible = cible.slice(idx + 1).trim();
} else if (cible.includes(";")) {
const idx = cible.indexOf(";");
customNom = cible.slice(0, idx).trim();
cible = cible.slice(idx + 1).trim();
} else if (cible.includes(",") && !/^https?:\/\//i.test(cible)) {
const idx = cible.indexOf(",");
customNom = cible.slice(0, idx).trim();
cible = cible.slice(idx + 1).trim();
}
if (!cible) return null;
const estURL = /^https?:\/\//i.test(cible);
const estIPv4 = /^(?:\d{1,3}\.){3}\d{1,3}$/.test(cible);
const matchHostPort = cible.match(/^([a-zA-Z0-9.-]+):(\d{1,5})$/);
let typeFinal = mode;
if (mode === "auto") {
if (estURL) {
typeFinal = "http";
} else if (matchHostPort) {
const port = parseInt(matchHostPort[2], 10);
typeFinal = PORTS_TLS.has(port) ? "tls" : "tcp";
} else if (estIPv4) {
typeFinal = "ping";
} else {
typeFinal = domainMode || "http";
}
}
switch (typeFinal) {
case "http": {
const url = estURL ? cible : `https://${cible}`;
let nomDef = cible;
try { nomDef = new URL(url).hostname; } catch (_) {}
return {
nom: customNom || nomDef,
type: "http",
url,
code_attendu: 200,
verifier_tls: url.toLowerCase().startsWith("https://"),
};
}
case "ping": {
const host = nettoyerHote(cible).replace(/:\d+$/, "");
return { nom: customNom || `Ping ${host}`, type: "ping", cible: host };
}
case "tcp": {
const hp = nettoyerHote(cible);
const finalCible = hp.includes(":") ? hp : `${hp}:443`;
return { nom: customNom || `TCP ${finalCible}`, type: "tcp", cible: finalCible };
}
case "tls": {
const hp = nettoyerHote(cible);
const finalCible = hp.includes(":") ? hp : `${hp}:443`;
return { nom: customNom || `TLS ${finalCible}`, type: "tls", cible: finalCible, jours_alerte: 14, jours_critique: 3 };
}
case "dns": {
const dom = nettoyerHote(cible).replace(/:\d+$/, "");
return { nom: customNom || `DNS ${dom}`, type: "dns", serveur: dnsServeur || "192.168.1.6", domaine: dom };
}
case "docker_conteneur":
return { nom: customNom || `Conteneur ${cible}`, type: "docker_conteneur", conteneur: cible };
default:
return null;
}
}
function majApercuBulk() {
const mode = elBulkMode.value;
const domainMode = elBulkDomainMode.value;
elBulkDomainModeWrap.classList.toggle("hidden", mode !== "auto");
elBulkDnsServerWrap.classList.toggle("hidden", !(mode === "dns" || (mode === "auto" && domainMode === "dns")));
const lignes = elBulkText.value.split(/\r?\n/);
bulkParsed = [];
for (const raw of lignes) {
const l = raw.trim();
if (!l || l.startsWith("#")) continue;
const sonde = analyserLigne(l, mode, domainMode, elBulkDnsServer.value.trim());
if (sonde) bulkParsed.push(sonde);
}
const n = bulkParsed.length;
elBulkSummary.textContent = `${n} sonde${n > 1 ? "s" : ""} détectée${n > 1 ? "s" : ""}`;
elBtnBulkApply.disabled = n === 0;
if (n === 0) {
elBulkPreview.innerHTML = "";
return;
}
elBulkPreview.innerHTML = bulkParsed
.slice(0, 40)
.map(
(s) => `
<div class="bulk-item">
<div class="bulk-item-main">
<span class="type-tag">${esc(s.type)}</span>
<strong>${esc(s.nom)}</strong>
</div>
<span class="bulk-item-target">${esc(resumeSonde(s))}</span>
</div>
`
)
.join("") + (n > 40 ? `<div class="hint-text">… et ${n - 40} autres sondes.</div>` : "");
}
elBulkGroup.addEventListener("change", () => {
elBulkNewGroupWrap.classList.toggle("hidden", elBulkGroup.value !== "__new__");
});
elBulkMode.addEventListener("change", majApercuBulk);
elBulkDomainMode.addEventListener("change", majApercuBulk);
elBulkDnsServer.addEventListener("input", majApercuBulk);
elBulkText.addEventListener("input", majApercuBulk);
elBulkFile.addEventListener("change", (e) => {
const file = e.target.files?.[0];
if (!file) return;
const reader = new FileReader();
reader.onload = () => {
const contenu = String(reader.result || "").trim();
if (contenu) {
elBulkText.value = elBulkText.value.trim()
? elBulkText.value.trim() + "\n" + contenu
: contenu;
majApercuBulk();
}
elBulkFile.value = "";
};
reader.readAsText(file);
});
elBtnBulkClear.addEventListener("click", () => {
elBulkText.value = "";
majApercuBulk();
});
elBtnBulkApply.addEventListener("click", () => {
if (!bulkParsed.length) return;
let gi;
if (elBulkGroup.value === "__new__") {
const nom = elBulkNewGroup.value.trim() || "IMPORT";
cfg.groupes.push({ nom: nom.toUpperCase(), sondes: [] });
gi = cfg.groupes.length - 1;
elBulkNewGroup.value = "";
} else {
gi = parseInt(elBulkGroup.value, 10);
}
if (!cfg.groupes[gi]) return;
cfg.groupes[gi].sondes.push(...bulkParsed);
const ajoutes = bulkParsed.length;
elBulkText.value = "";
majApercuBulk();
renderGroups();
elBulkGroup.value = String(gi);
elBulkNewGroupWrap.classList.add("hidden");
setDirty(true);
setFeedback(`${ajoutes} sonde(s) ajoutée(s) — pense à enregistrer.`, false);
});
[elCfgNom, elCfgSousTitre, elCfgIntervalle, elCfgTheme, elCfgConfirm, elCfgFuseau, elCfgRet].forEach((el) => {
el.addEventListener("input", () => {
cfg.general.nom = elCfgNom.value.trim();
cfg.general.sous_titre = elCfgSousTitre.value.trim();
cfg.general.intervalle = elCfgIntervalle.value.trim();
cfg.general.theme = elCfgTheme.value;
cfg.general.fuseau = elCfgFuseau.value.trim();
cfg.general.retention_jours=Math.max(1,Math.min(365,+elCfgRet.value||30));
cfg.alertes.confirmation_echecs = parseInt(elCfgConfirm.value, 10) || 2;
setDirty(true);
});
});
elBtnAddCanal.addEventListener("click", () => {
cfg.alertes.canaux.push({ nom: "nouveau-canal", type: "mattermost", url: "${LOUPE_WEBHOOK_URL}" });
renderCanaux();
setDirty(true);
});
elCanauxList.addEventListener("input", (e) => {
const row = e.target.closest(".canal-row");
const field = e.target.dataset.cfield;
if (!row || !field) return;
const idx = parseInt(row.dataset.canalIdx, 10);
cfg.alertes.canaux[idx][field] = e.target.value;
setDirty(true);
});
elCanauxList.addEventListener("click", (e) => {
const btn = e.target.closest("[data-del-canal]");
if (!btn) return;
cfg.alertes.canaux.splice(parseInt(btn.dataset.delCanal, 10), 1);
renderCanaux();
setDirty(true);
});
elBtnAddGroup.addEventListener("click", () => {
const nom = elNewGroupName.value.trim();
if (!nom) return;
cfg.groupes.push({ nom: nom.toUpperCase(), sondes: [] });
elNewGroupName.value = "";
renderGroups();
setDirty(true);
});
elAdminGroups.addEventListener("input", (e) => {
if (e.target.dataset.groupName !== undefined) {
const gi = parseInt(e.target.dataset.groupName, 10);
cfg.groupes[gi].nom = e.target.value;
renderGroupSelects();
setDirty(true);
}
});
elAdminGroups.addEventListener("click", async (e) => {
const btn = e.target.closest("[data-act]");
if (!btn) return;
const act = btn.dataset.act;
const gi = parseInt(btn.dataset.gi, 10);
const si = parseInt(btn.dataset.si, 10);
if (act === "test-probe") {
const sonde = cfg.groupes[gi]?.sondes?.[si];
const slot = document.getElementById(`test-slot-${gi}-${si}`);
if (!sonde || !slot) return;
btn.disabled = true;
slot.classList.remove("hidden");
slot.innerHTML = '<div class="test-result">Test en cours…</div>';
try {
const res = await executerTestSonde(sonde);
slot.innerHTML = `<div class="test-result ${esc(res.statut || "erreur")}">${renderTestResultHTML(res)}</div>`;
} catch (err) {
slot.innerHTML = `<div class="test-result erreur">Échec du test : ${esc(err.message)}</div>`;
} finally {
btn.disabled = false;
}
return;
}
if (act === "deploy-agent") {
ouvrirModalAgent(cfg.groupes[gi].sondes[si]);
} else if (act === "toggle-pub") {
const s = cfg.groupes[gi].sondes[si];
s.publique = !estSondePubliqueEffectif(s);
renderGroups();
setDirty(true);
} else if (act === "toggle-group-pub") {
const sondes = cfg.groupes[gi].sondes || [];
const toutPublic = sondes.length > 0 && sondes.every(estSondePubliqueEffectif);
sondes.forEach((s) => { s.publique = !toutPublic; });
renderGroups();
setDirty(true);
} else if (act === "add-probe") {
ouvrirModalSonde(gi, -1);
} else if (act === "edit-probe") {
ouvrirModalSonde(gi, si);
} else if (act === "del-probe") {
cfg.groupes[gi].sondes.splice(si, 1);
renderGroups();
setDirty(true);
} else if (act === "up-probe" && si > 0) {
const arr = cfg.groupes[gi].sondes;
[arr[si - 1], arr[si]] = [arr[si], arr[si - 1]];
renderGroups();
setDirty(true);
} else if (act === "down-probe" && si < cfg.groupes[gi].sondes.length - 1) {
const arr = cfg.groupes[gi].sondes;
[arr[si + 1], arr[si]] = [arr[si], arr[si + 1]];
renderGroups();
setDirty(true);
} else if (act === "up-group" && gi > 0) {
[cfg.groupes[gi - 1], cfg.groupes[gi]] = [cfg.groupes[gi], cfg.groupes[gi - 1]];
renderGroups();
setDirty(true);
} else if (act === "down-group" && gi < cfg.groupes.length - 1) {
[cfg.groupes[gi + 1], cfg.groupes[gi]] = [cfg.groupes[gi], cfg.groupes[gi + 1]];
renderGroups();
setDirty(true);
} else if (act === "del-group") {
if (confirm(`Supprimer le groupe "${cfg.groupes[gi].nom}" et ses sondes ?`)) {
cfg.groupes.splice(gi, 1);
renderGroups();
setDirty(true);
}
}
});
async function chargerConfig() {
setFeedback("Chargement…");
const resp = await fetch("/api/admin/config", { cache: "no-store" });
if (resp.status === 401) {
afficherLogin();
return;
}
const data = await resp.json();
if (!resp.ok) {
setFeedback(data.erreur || "Erreur de chargement", true);
return;
}
cfg = data;
cfg.general = cfg.general || {};
cfg.alertes = cfg.alertes || { confirmation_echecs: 2, canaux: [] };
cfg.alertes.canaux = cfg.alertes.canaux || [];
cfg.groupes = cfg.groupes || [];
cfg.maintenance = cfg.maintenance || { active: false, fenetres: [] };
cfg.maintenance.fenetres = cfg.maintenance.fenetres || [];
cfg.statut_public = cfg.statut_public || { actif: true };
try {
renderGeneral();
renderGroups();
majApercuBulk();
setDirty(false);
} finally {
setFeedback("");
}
}
elBtnReload.addEventListener("click", chargerConfig);
async function sauvegarderConfig() {
elBtnSave.disabled = true;
setFeedback("Enregistrement…");
try {
const resp = await fetch("/api/admin/config", {
method: "PUT",
headers: { "Content-Type": "application/json" },
body: JSON.stringify(cfg),
});
const data = await resp.json();
if (resp.status === 401) { afficherLogin(); return false; }
if (!resp.ok) { setFeedback(data.erreur || "Échec de l'enregistrement", true); return false; }
setDirty(false);
setFeedback("Enregistré et rechargé à chaud.", false);
return true;
} catch (err) {
setFeedback(`Erreur réseau : ${err.message}`, true);
return false;
} finally {
elBtnSave.disabled = false;
}
}
elBtnSave.addEventListener("click", sauvegarderConfig);
function afficherDisabled() {
elViewDisabled.classList.remove("hidden");
elViewLogin.classList.add("hidden");
elViewAdmin.classList.add("hidden");
elBtnLogout.classList.add("hidden");
}
function afficherLogin() {
elViewDisabled.classList.add("hidden");
elViewLogin.classList.remove("hidden");
elViewAdmin.classList.add("hidden");
elBtnLogout.classList.add("hidden");
elUserLabel.textContent = "Non connecté";
elLoginPass.focus();
}
function afficherAdmin(user) {
elViewDisabled.classList.add("hidden");
elViewLogin.classList.add("hidden");
elViewAdmin.classList.remove("hidden");
elBtnLogout.classList.remove("hidden");
elUserLabel.textContent = `Connecté : ${user}`;
}
elLoginForm.addEventListener("submit", async (e) => {
e.preventDefault();
elLoginError.classList.add("hidden");
try {
const resp = await fetch("/api/auth/login", {
method: "POST",
headers: { "Content-Type": "application/json" },
body: JSON.stringify({
utilisateur: elLoginUser.value.trim(),
mot_de_passe: elLoginPass.value,
}),
});
const data = await resp.json();
if (!resp.ok) {
elLoginError.textContent = data.erreur || "Connexion refusée.";
elLoginError.classList.remove("hidden");
return;
}
elLoginPass.value = "";
afficherAdmin(data.utilisateur);
await chargerConfig();
await chargerAgentsMeta();
} catch (err) {
elLoginError.textContent = `Erreur réseau : ${err.message}`;
elLoginError.classList.remove("hidden");
}
});
elBtnLogout.addEventListener("click", async () => {
await fetch("/api/auth/logout", { method: "POST" });
afficherLogin();
});
window.addEventListener("beforeunload", (e) => {
if (dirty) {
e.preventDefault();
e.returnValue = "";
}
});
async function init() {
try {
const resp = await fetch("/api/auth/moi", { cache: "no-store" });
const data = await resp.json();
if (data.theme) appliquerTheme(themeInitial(data.theme), false);
if (!data.admin_actif) {
afficherDisabled();
return;
}
if (data.authentifie) {
afficherAdmin(data.utilisateur);
await chargerConfig();
} else {
afficherLogin();
}
} catch (_) {
afficherLogin();
}
}
init();
})();
