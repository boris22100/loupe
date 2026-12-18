(()=>{
const THEME_KEY="loupe_theme";
const TAB_KEY="loupe_active_tab";
const themeBtns=Array.from(document.querySelectorAll("[data-set-theme]"));
function appliquerTheme(theme,persister=false){
const t=["bowiz","sombre","clair"].includes(theme)?theme:"bowiz";
document.documentElement.dataset.theme=t;
themeBtns.forEach((b)=> b.classList.toggle("active",b.dataset.setTheme===t));
if (persister){
try{localStorage.setItem(THEME_KEY,t);} catch (_){}
}
}
function themeInitial(defautServeur){
try{
const saved=localStorage.getItem(THEME_KEY);
if (saved) return saved;
} catch (_){}
return defautServeur||"bowiz";
}
appliquerTheme(themeInitial("bowiz"),false);
themeBtns.forEach((b)=>{
b.addEventListener("click",()=>{
appliquerTheme(b.dataset.setTheme,true);
if (sondeActiveID&&dernierDetail){
renderChart(dernierDetail.points,dernierDetail.periode_heures);
}
});
});
const elNom=document.getElementById("app-nom");
const elSousTitre=document.getElementById("app-sous-titre");
const elGlobalDot=document.getElementById("global-dot");
const elCntOk=document.getElementById("cnt-ok");
const elCntDegrade=document.getElementById("cnt-degrade");
const elCntErreur=document.getElementById("cnt-erreur");
const elSseBadge=document.getElementById("sse-badge");
const elScanInfo=document.getElementById("scan-info");
const elGroupTabs=document.getElementById("group-tabs");
const elGroupes=document.getElementById("groupes");
const elDashMaint=document.getElementById("dash-maint");
const elNavStatut=document.getElementById("nav-statut");
const elFooterVersion=document.getElementById("footer-version");
const elFooterUptime=document.getElementById("footer-uptime");
const elBackdrop=document.getElementById("drawer-backdrop");
const elDrawerClose=document.getElementById("drawer-close");
const elDrawerDot=document.getElementById("drawer-dot");
const elDrawerTitre=document.getElementById("drawer-titre");
const elDrawerMeta=document.getElementById("drawer-meta");
const elDrawerLive=document.getElementById("drawer-live");
const elKpiDispo=document.getElementById("kpi-dispo");
const elKpiRepartition=document.getElementById("kpi-repartition");
const elKpiMoy=document.getElementById("kpi-moy");
const elKpiTotal=document.getElementById("kpi-total");
const elKpiP95=document.getElementById("kpi-p95");
const elKpiMinMax=document.getElementById("kpi-minmax");
const elChartContainer=document.getElementById("chart-container");
const elChartHover=document.getElementById("chart-hover-info");
const elIncidents=document.getElementById("incidents-list");
const periodBtns=Array.from(document.querySelectorAll(".period-btn"));
let dernierEtat=null;
let ongletActif=null;
try{ongletActif=sessionStorage.getItem(TAB_KEY);} catch (_){}
let sondeActiveID=null;
let periodeActive=24;
let dernierDetail=null;
let themeServeurApplique=false;
function cssVar(nom){
return getComputedStyle(document.documentElement).getPropertyValue(nom).trim();
}
function esc(str){
return String(str??"")
.replace(/&/g,"&amp;")
.replace(/</g,"&lt;")
.replace(/>/g,"&gt;")
.replace(/"/g,"&quot;");
}
function fmtDecimal(val,dec=1){
return Number(val||0).toFixed(dec).replace(".",",");
}
function fmtHeure(unixSec,avecDate=false){
const d=new Date(unixSec * 1000);
if (avecDate){
return d.toLocaleString("fr-FR",{
day:"2-digit",
month:"2-digit",
hour:"2-digit",
minute:"2-digit",
});
}
return d.toLocaleTimeString("fr-FR",{
hour:"2-digit",
minute:"2-digit",
second:"2-digit",
});
}
function fmtAxe(unixSec,heures){
const d=new Date(unixSec * 1000);
if (heures > 24){
return d.toLocaleString("fr-FR",{
day:"2-digit",
month:"2-digit",
hour:"2-digit",
minute:"2-digit",
});
}
return d.toLocaleTimeString("fr-FR",{hour:"2-digit",minute:"2-digit"});
}
function fmtUptime(demarrageUnix){
if (!demarrageUnix) return "—";
const sec=Math.max(0,Math.floor(Date.now() / 1000) - demarrageUnix);
if (sec < 60) return `actif depuis ${sec} s`;
const min=Math.floor(sec / 60);
if (min < 60) return `actif depuis ${min} min`;
const h=Math.floor(min / 60);
if (h < 24) return `actif depuis ${h} h ${min % 60} min`;
const j=Math.floor(h / 24);
return `actif depuis ${j} j ${h % 24} h`;
}
function dotClass(statut){
if (statut==="erreur") return "dot dot-erreur";
if (statut==="degrade") return "dot dot-degrade";
if (statut==="vide") return "dot dot-vide";
return "dot dot-ok";
}
function couleurStatut(statut){
if (statut==="erreur") return cssVar("--erreur")||"#ef4444";
if (statut==="degrade") return cssVar("--degrade")||"#f59e0b";
if (statut==="vide") return cssVar("--vide")||"#64748b";
return cssVar("--ok")||"#22c55e";
}
function libelleStatut(statut){
if (statut==="erreur") return "Erreur";
if (statut==="degrade") return "Dégradé";
if (statut==="vide") return "Non configuré";
return "OK";
}
function statutGroupe(grp){
if (grp.statut) return grp.statut;
const sondes=grp.sondes||[];
if (sondes.length===0) return "vide";
if (sondes.some((s)=> s.statut==="erreur")) return "erreur";
if (sondes.some((s)=> s.statut==="degrade")) return "degrade";
return "ok";
}
function renderSondeRow(s){
const hist=s.historique||[];
const pad=Math.max(0,16 - hist.length);
const bars=
Array(pad).fill('<span class="spark-bar"></span>').join("") +
hist
.slice(-16)
.map((st)=> `<span class="spark-bar ${esc(st)}"></span>`)
.join("");
return `
<div class="sonde-row" role="button" tabindex="0" data-sonde-id="${esc(s.id)}"><div class="sonde-ident"><span class="${dotClass(s.statut)}"></span><span class="sonde-nom">${esc(s.nom)}</span><span class="type-tag">${esc(s.type)}</span></div><div class="sonde-detail">${esc(s.detail)}</div><div class="sonde-valeur">${esc(s.valeur||"—")}</div><div class="spark" aria-hidden="true">${bars}</div></div>
`;
}
function renderVueOnglets(etat){
const groupes=etat.groupes||[];
if (groupes.length===0){
const elMainPanel=document.getElementById("main-content");
if (elMainPanel) elMainPanel.setAttribute("aria-labelledby","tab-empty");
elGroupTabs.innerHTML=`
<button type="button" id="tab-empty" class="browser-tab active tab-status-vide" role="tab" aria-selected="true" aria-controls="main-content"><span>Non configuré</span><span class="tab-badge vide"><span class="tab-badge-dot"></span>0</span></button>
`;
elGroupes.innerHTML=`
<div class="panel-empty"><span>Aucun groupe de sondes configuré pour le moment.</span><a href="/admin" class="nav-btn">Ouvrir l'administration</a></div>
`;
return;
}
const nomsValides=new Set(groupes.map((g)=> g.nom));
if (ongletActif!=="__tous__"&&!nomsValides.has(ongletActif)){
ongletActif=groupes[0].nom;
}
const totalGlobal=(etat.total_ok||0) + (etat.total_degrade||0) + (etat.total_erreur||0);
const stGlobal=totalGlobal===0?"vide":(etat.statut_global||"ok");
let activeTabId="tab-all";
const tabsHtml=groupes
.map((grp,idx)=>{
const st=statutGroupe(grp);
const actif=ongletActif===grp.nom;
const tabId=`tab-grp-${idx}`;
if (actif) activeTabId=tabId;
const badgeTexte=grp.total===0?"Vide":`${grp.ok}/${grp.total}`;
return `
<button type="button"
id="${tabId}"
class="browser-tab tab-status-${esc(st)} ${actif?"active":""}"
role="tab"
aria-selected="${actif?"true":"false"}" tabindex="${actif?"0":"-1"}"
aria-controls="main-content"
data-tab="${esc(grp.nom)}"
title="${esc(grp.nom)} — ${esc(libelleStatut(st))}"><span>${esc(grp.nom)}</span><span class="tab-badge ${esc(st)}"><span class="tab-badge-dot"></span>${esc(badgeTexte)}
</span></button>
`;
})
.join("");
const allTabHtml=
groupes.length > 1
?`
<button type="button"
id="tab-all"
class="browser-tab browser-tab-all tab-status-${esc(stGlobal)} ${ongletActif==="__tous__"?"active":""}"
role="tab"
aria-selected="${ongletActif==="__tous__"?"true":"false"}" tabindex="${ongletActif==="__tous__"?"0":"-1"}"
aria-controls="main-content"
data-tab="__tous__"
title="Afficher tous les groupes"><span>Tous</span><span class="tab-badge ${esc(stGlobal)}"><span class="tab-badge-dot"></span>${etat.total_ok||0}/${totalGlobal}
</span></button>
`
:"";
elGroupTabs.innerHTML=tabsHtml + allTabHtml;
const elMainPanel=document.getElementById("main-content");
if (elMainPanel) elMainPanel.setAttribute("aria-labelledby",activeTabId);
const tbTous=document.getElementById("tous-toolbar");
if (tbTous) tbTous.classList.toggle("hidden",ongletActif!=="__tous__");
if (ongletActif==="__tous__"){
const q=((document.getElementById("tous-q")||{}).value||"").trim().toLowerCase();
const noOk=!!(document.getElementById("tous-no-ok")||{}).checked;
const tri=!!(document.getElementById("tous-tri")||{}).checked;
const poids={erreur:0,degrade:1,vide:2,ok:3};
const blocs=groupes.map((grp)=>{
let sondes=(grp.sondes||[]).filter((s)=>{
if (noOk&&s.statut==="ok") return false;
if (!q) return true;
return `${s.nom||""} ${s.detail||""} ${grp.nom||""}`.toLowerCase().includes(q);
});
if (tri) sondes=sondes.slice().sort((a,b)=> (poids[a.statut]??9) - (poids[b.statut]??9));
if ((q||noOk)&&sondes.length===0) return "";
const st=statutGroupe(grp);
const badgeTexte=grp.total===0?"Vide":`${grp.ok}/${grp.total}`;
const corps=sondes.length > 0
?`<div class="sonde-list">${sondes.map(renderSondeRow).join("")}</div>`
:`<div class="panel-empty"><span>Aucune sonde configurée dans ce groupe.</span></div>`;
return `<div class="groupe-section-bar"><span class="groupe-nom">${esc(grp.nom)}</span><span class="tab-badge ${esc(st)}"><span class="tab-badge-dot"></span>${esc(badgeTexte)}</span></div>${corps}`;
}).filter(Boolean).join("");
elGroupes.innerHTML=blocs?`<div class="groupes-stack">${blocs}</div>`:`<div class="panel-empty"><span>Aucune sonde ne correspond au filtre.</span></div>`;
return;
}
const grpActif=groupes.find((g)=> g.nom===ongletActif)||groupes[0];
if (!grpActif.sondes||grpActif.sondes.length===0){
elGroupes.innerHTML=`
<div class="panel-empty"><span>Aucune sonde configurée dans le groupe <strong>${esc(grpActif.nom)}</strong>.</span><a href="/admin" class="nav-btn">Ajouter des sondes dans /admin</a></div>
`;
return;
}
elGroupes.innerHTML=`<div class="sonde-list">${grpActif.sondes.map(renderSondeRow).join("")}</div>`;
}
function selectionnerOnglet(nom){
ongletActif=nom;
try{sessionStorage.setItem(TAB_KEY,nom);} catch (_){}
if (dernierEtat) renderVueOnglets(dernierEtat);
}
elGroupTabs.addEventListener("click",(e)=>{
const tab=e.target.closest("[data-tab]");
if (tab) selectionnerOnglet(tab.dataset.tab);
});
elGroupTabs.addEventListener("keydown",(e)=>{
if (e.key!=="ArrowRight"&&e.key!=="ArrowLeft") return;
const tabs=Array.from(elGroupTabs.querySelectorAll("[data-tab]"));
const idx=tabs.indexOf(document.activeElement);
if (idx < 0||tabs.length < 2) return;
e.preventDefault();
const next=tabs[(idx + (e.key==="ArrowRight"?1:-1) + tabs.length) % tabs.length];
selectionnerOnglet(next.dataset.tab);
const refreshed=elGroupTabs.querySelector(`[data-tab="${CSS.escape(next.dataset.tab)}"]`);
if (refreshed) refreshed.focus();
});
function renderEtat(etat){
dernierEtat=etat;
if (!themeServeurApplique&&etat.theme){
appliquerTheme(themeInitial(etat.theme),false);
themeServeurApplique=true;
}
document.title=`${etat.nom||"Loupe"} — ${etat.sous_titre||"Surveillance"}`;
elNom.textContent=etat.nom||"Loupe";
elSousTitre.textContent=etat.sous_titre||"";
elGlobalDot.className=dotClass(etat.statut_global||"vide");
elCntOk.textContent=etat.total_ok??0;
elCntDegrade.textContent=etat.total_degrade??0;
elCntErreur.textContent=etat.total_erreur??0;
if (etat.dernier_balayage_unix){
elScanInfo.textContent=`Maj ${fmtHeure(etat.dernier_balayage_unix)} · ${etat.duree_balayage_ms} ms`;
}
elFooterUptime.textContent=fmtUptime(etat.demarrage_unix);
if (elNavStatut){
elNavStatut.classList.toggle("hidden",etat.statut_public_actif===false);
}
if (elDashMaint){
if (etat.maintenance&&etat.maintenance.active){
const modeTxt=etat.maintenance.automatique?"Fenêtre planifiée":"Mode manuel";
const finTxt=etat.maintenance.fin_unix?` · Fin : ${fmtHeure(etat.maintenance.fin_unix,true)}`:"";
elDashMaint.innerHTML=`<strong>Maintenance active (${esc(modeTxt)}) :</strong> ${esc(etat.maintenance.motif||"Alertes en silence")}${esc(finTxt)} — les alertes sont temporairement désactivées.`;
elDashMaint.classList.remove("hidden");
} else{
elDashMaint.classList.add("hidden");
}
}
renderVueOnglets(etat);
if (sondeActiveID){
rafraichirDetail(sondeActiveID,periodeActive,true);
}
}
function renderChart(points,heures){
if (!points||points.length===0){
elChartContainer.innerHTML='<div class="chart-empty">Pas encore assez de relevés sur cette période.</div>';
elChartHover.textContent="Aucune donnée";
return;
}
const accent=cssVar("--accent")||"#14d8b4";
const border=cssVar("--border")||"#1e3350";
const muted=cssVar("--muted")||"#8ea6c5";
const bg=cssVar("--bg")||"#08101c";
const textCol=cssVar("--text")||"#edf4fc";
const W=620;
const H=215;
const padL=42;
const padR=12;
const padT=14;
const plotH=136;
const plotW=W - padL - padR;
const ribbonY=padT + plotH + 14;
const ribbonH=10;
let maxLat=Math.max(...points.map((p)=> p.latence_ms||0),1);
maxLat=Math.ceil(maxLat * 1.15);
const xOf=(i)=>
points.length===1?padL + plotW / 2:padL + (i / (points.length - 1)) * plotW;
const yOf=(lat)=> padT + plotH - (Math.max(0,lat) / maxLat) * plotH;
const coords=points.map((p,i)=> ({
x:xOf(i),
y:yOf(p.latence_ms||0),
p,
}));
const linePath=coords
.map((c,i)=> `${i===0?"M":"L"}${c.x.toFixed(1)},${c.y.toFixed(1)}`)
.join(" ");
const areaPath=`${linePath} L${coords[coords.length - 1].x.toFixed(1)},${(padT + plotH).toFixed(1)} L${coords[0].x.toFixed(1)},${(padT + plotH).toFixed(1)} Z`;
const gridVals=[0,Math.round(maxLat / 2),maxLat];
const gridSvg=gridVals
.map((v)=>{
const y=yOf(v).toFixed(1);
return `
<line x1="${padL}" y1="${y}" x2="${W - padR}" y2="${y}" stroke="${border}" stroke-dasharray="3 3" /><text x="${padL - 6}" y="${Number(y) + 4}" text-anchor="end" fill="${muted}" font-size="10" font-family="monospace">${v}</text>
`;
})
.join("");
const segW=plotW / points.length;
const ribbonSvg=points
.map((p,i)=>{
const x=(padL + i * segW).toFixed(2);
const w=Math.max(segW + 0.4,1.5).toFixed(2);
return `<rect x="${x}" y="${ribbonY}" width="${w}" height="${ribbonH}" fill="${couleurStatut(p.statut)}" />`;
})
.join("");
const alertDots=coords
.filter((c)=> c.p.statut!=="ok")
.map(
(c)=>
`<circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="3.2" fill="${couleurStatut(c.p.statut)}" stroke="${bg}" stroke-width="1" />`
)
.join("");
const tStart=fmtAxe(points[0].date_unix,heures);
const tMid=fmtAxe(points[Math.floor(points.length / 2)].date_unix,heures);
const tEnd=fmtAxe(points[points.length - 1].date_unix,heures);
elChartContainer.innerHTML=`
<svg id="lat-svg" viewBox="0 0 ${W} ${H}" width="100%" height="auto" role="img" aria-label="Graphique de latence"><defs><linearGradient id="latGrad" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="${accent}" stop-opacity="0.30" /><stop offset="100%" stop-color="${accent}" stop-opacity="0.01" /></linearGradient></defs>
${gridSvg}
<path d="${areaPath}" fill="url(#latGrad)" /><path d="${linePath}" fill="none" stroke="${accent}" stroke-width="1.8" stroke-linejoin="round" />
${alertDots}
<g opacity="0.9">${ribbonSvg}</g><text x="${padL}" y="${H - 6}" fill="${muted}" font-size="10" font-family="monospace">${esc(tStart)}</text><text x="${(padL + plotW / 2).toFixed(1)}" y="${H - 6}" text-anchor="middle" fill="${muted}" font-size="10" font-family="monospace">${esc(tMid)}</text><text x="${W - padR}" y="${H - 6}" text-anchor="end" fill="${muted}" font-size="10" font-family="monospace">${esc(tEnd)}</text><line id="svg-cursor" x1="0" y1="${padT}" x2="0" y2="${padT + plotH}" stroke="${textCol}" stroke-opacity="0.45" stroke-dasharray="2 2" visibility="hidden" /><circle id="svg-focus" cx="0" cy="0" r="4" fill="${accent}" stroke="${bg}" stroke-width="1.5" visibility="hidden" /><rect id="svg-hit" x="${padL}" y="${padT}" width="${plotW}" height="${plotH + ribbonH + 14}" fill="transparent" style="cursor:crosshair" /></svg>
`;
elChartHover.textContent="Survolez le graphique";
const svg=document.getElementById("lat-svg");
const hit=document.getElementById("svg-hit");
const cursor=document.getElementById("svg-cursor");
const focus=document.getElementById("svg-focus");
function majCurseur(clientX){
const rect=svg.getBoundingClientRect();
const svgX=((clientX - rect.left) / rect.width) * W;
const ratio=Math.max(0,Math.min(1,(svgX - padL) / plotW));
const idx=Math.round(ratio * (coords.length - 1));
const c=coords[idx];
if (!c) return;
cursor.setAttribute("x1",c.x.toFixed(1));
cursor.setAttribute("x2",c.x.toFixed(1));
cursor.setAttribute("visibility","visible");
focus.setAttribute("cx",c.x.toFixed(1));
focus.setAttribute("cy",c.y.toFixed(1));
focus.setAttribute("fill",couleurStatut(c.p.statut));
focus.setAttribute("visibility","visible");
elChartHover.textContent=`${fmtHeure(c.p.date_unix,true)} · ${c.p.latence_ms} ms · ${libelleStatut(c.p.statut)}`;
}
hit.addEventListener("mousemove",(e)=> majCurseur(e.clientX));
hit.addEventListener("touchmove",(e)=>{
if (e.touches[0]) majCurseur(e.touches[0].clientX);
},{passive:true});
hit.addEventListener("mouseleave",()=>{
cursor.setAttribute("visibility","hidden");
focus.setAttribute("visibility","hidden");
elChartHover.textContent="Survolez le graphique";
});
}
function renderDetail(d){
dernierDetail=d;
elDrawerDot.className=dotClass(d.statut);
elDrawerTitre.textContent=d.nom;
elDrawerMeta.textContent=`${d.groupe} · ${d.type.toUpperCase()}`;
elDrawerLive.textContent=`${d.valeur||"—"} — ${d.detail||""}`;
elKpiDispo.textContent=d.total_releves > 0?`${fmtDecimal(d.disponibilite_pct,2)} %`:"—";
elKpiRepartition.textContent=`${d.releves_ok} ok · ${d.releves_degrade} dég. · ${d.releves_erreur} err.`;
elKpiMoy.textContent=d.total_releves > 0?`${fmtDecimal(d.latence_moy_ms,1)} ms`:"—";
elKpiTotal.textContent=`${d.total_releves} relevés`;
elKpiP95.textContent=d.total_releves > 0?`${d.latence_p95_ms} ms`:"—";
elKpiMinMax.textContent=d.total_releves > 0?`${d.latence_min_ms} / ${d.latence_max_ms} ms`:"—";
renderChart(d.points,d.periode_heures);
if (!d.incidents||d.incidents.length===0){
elIncidents.innerHTML='<li class="incident-empty">Aucun incident ni changement d\'état sur la période.</li>';
} else{
elIncidents.innerHTML=d.incidents
.map(
(inc)=> `
<li class="incident-item"><span class="${dotClass(inc.statut)}"></span><span class="incident-date">${esc(fmtHeure(inc.date_unix,true))}</span><span class="incident-detail">${esc(inc.detail||libelleStatut(inc.statut))}</span></li>
`
)
.join("");
}
}
async function rafraichirDetail(id,heures,silencieux=false){
if (!silencieux){
elChartContainer.innerHTML='<div class="chart-empty">Chargement de l\'historique…</div>';
}
try{
const resp=await fetch(`/api/sonde?id=${encodeURIComponent(id)}&heures=${heures}`,{
cache:"no-store",
});
if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
const data=await resp.json();
if (sondeActiveID===id){
renderDetail(data);
}
} catch (err){
if (!silencieux){
elChartContainer.innerHTML=`<div class="chart-empty">Impossible de charger l'historique (${esc(err.message)}).</div>`;
}
}
}
async function chargerIncidentsSonde7j(id){
const ul=document.getElementById("drawer-inc-7j");
if (!ul) return;
ul.innerHTML=`<li class="incident-empty">Chargement…</li>`;
try{
const r=await fetch(`/api/incidents?sonde_id=${encodeURIComponent(id)}&jours=7&limite=20`,{cache:"no-store"});
const l=(await r.json()).incidents||[];
if (!l.length){ul.innerHTML=`<li class="incident-empty">Aucun incident sur les 7 derniers jours.</li>`;return;}
ul.innerHTML=l.map((i)=> `<li class="incident-item"><span class="dot dot-${esc(i.statut)}"></span><span class="incident-date">${esc(new Date(i.debut_unix * 1000).toLocaleString("fr-FR"))}</span><span class="incident-detail">${i.en_cours?"En cours":`${Math.max(1,Math.round((i.duree_sec||0) / 60))}m`}${i.motif?` · ${esc(i.motif)}`:""}${i.acquitte?` · ✓ Ack ${esc(i.ack_par)}`:""}</span></li>`).join("");
} catch (_){ul.innerHTML=`<li class="incident-empty">Erreur chargement.</li>`;}
}
function ouvrirDetail(id){
sondeActiveID=id;
elBackdrop.classList.remove("hidden");
elBackdrop.setAttribute("aria-hidden","false");
rafraichirDetail(id,periodeActive,false);
chargerIncidentsSonde7j(id);
}
function fermerDetail(){
sondeActiveID=null;
dernierDetail=null;
elBackdrop.classList.add("hidden");
elBackdrop.setAttribute("aria-hidden","true");
}
elGroupes.addEventListener("click",(e)=>{
const row=e.target.closest(".sonde-row");
if (row&&row.dataset.sondeId) ouvrirDetail(row.dataset.sondeId);
});
elGroupes.addEventListener("keydown",(e)=>{
if (e.key==="Enter"||e.key===" "){
const row=e.target.closest(".sonde-row");
if (row&&row.dataset.sondeId){
e.preventDefault();
ouvrirDetail(row.dataset.sondeId);
}
}
});
elDrawerClose.addEventListener("click",fermerDetail);
elBackdrop.addEventListener("click",(e)=>{
if (e.target===elBackdrop) fermerDetail();
});
document.addEventListener("keydown",(e)=>{
if (e.key==="Escape"&&sondeActiveID) fermerDetail();
});
periodBtns.forEach((btn)=>{
btn.addEventListener("click",()=>{
periodeActive=Number(btn.dataset.heures)||24;
periodBtns.forEach((b)=> b.classList.toggle("active",b===btn));
if (sondeActiveID) rafraichirDetail(sondeActiveID,periodeActive,false);
});
});
// Tableau de bord privé (acces_prive par défaut depuis la 1.1.1) : les appels
// anonymes reçoivent 401. On l'affiche clairement au lieu d'une boucle de
// reconnexion SSE et d'un état "Non configuré" trompeur.
const elDashPrive=document.getElementById("dash-prive");
let sseSource=null;
function afficherAccesPrive(){
if (sseSource){sseSource.close();sseSource=null;}
elSseBadge.textContent="Accès privé";
elSseBadge.classList.add("offline");
if (elDashPrive){
elDashPrive.innerHTML="<strong>Tableau de bord privé :</strong> connectez-vous à l’<a href=\"/admin\">administration</a> pour consulter les sondes, ou passez la configuration en <code>acces_prive: false</code> pour un affichage public.";
elDashPrive.classList.remove("hidden");
}
}
function connecterSSE(){
const es=new EventSource("/api/flux");
sseSource=es;
es.onopen=()=>{
elSseBadge.textContent="Temps réel";
elSseBadge.classList.remove("offline");
if (elDashPrive) elDashPrive.classList.add("hidden");
};
es.onmessage=(ev)=>{
try{renderEtat(JSON.parse(ev.data));} catch (_){}
};
es.onerror=()=>{
// Un 401 sur /api/flux est définitif (accès privé) : on sonde /api/etat
// pour distinguer d'une simple coupure réseau, et on stoppe la reconnexion.
fetch("/api/etat",{cache:"no-store"}).then((r)=>{
if (r.status===401){afficherAccesPrive();return;}
elSseBadge.textContent="Reconnexion…";
elSseBadge.classList.add("offline");
}).catch(()=>{
elSseBadge.textContent="Reconnexion…";
elSseBadge.classList.add("offline");
});
};
}
fetch("/api/etat",{cache:"no-store"})
.then((r)=>{
if (r.status===401){afficherAccesPrive();return null;}
return r.ok? r.json(): null;
})
.then((etat)=>{ if (etat) renderEtat(etat); })
.catch(()=>{});
connecterSSE();
})();
(function loupeA11yDrawerInit(){
const drawer=document.getElementById("detail-drawer");
if (!drawer) return;
let prevFocus=null;
let wasOpen=false;
const sel='button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';
const isOpen=()=>
drawer.classList.contains("open")||
drawer.classList.contains("ouvert")||
drawer.getAttribute("aria-hidden")==="false";
const syncA11y=()=>{
const open=isOpen();
if (open&&!wasOpen){
prevFocus=document.activeElement;
const first=drawer.querySelector(sel);
if (first) setTimeout(()=> first.focus(),20);
} else if (!open&&wasOpen){
if (prevFocus&&typeof prevFocus.focus==="function") prevFocus.focus();
prevFocus=null;
}
wasOpen=open;
const svg=drawer.querySelector("svg");
if (svg&&!svg.hasAttribute("tabindex")){
svg.setAttribute("tabindex","0");
svg.setAttribute("role","img");
svg.setAttribute("aria-label","Graphique d'historique de latence (utilisez le tableau des indicateurs ci-dessus pour les valeurs exactes)");
}
};
new MutationObserver(syncA11y).observe(drawer,{attributes:true,childList:true,subtree:true});
drawer.addEventListener("keydown",(e)=>{
if (e.key!=="Tab"||!isOpen()) return;
const items=Array.from(drawer.querySelectorAll(sel)).filter((el)=> el.offsetParent!==null);
if (!items.length) return;
const first=items[0],last=items[items.length - 1];
if (e.shiftKey&&document.activeElement===first){
e.preventDefault();
last.focus();
} else if (!e.shiftKey&&document.activeElement===last){
e.preventDefault();
first.focus();
}
});
})();
const ib=document.getElementById("inc-box"),il=document.getElementById("inc-list");async function chargerInc(){if(!ib||!il||!ib.open)return;il.textContent="Chargement…";try{const resp=await fetch("/api/incidents?limite=20");if(resp.status===401){il.textContent="Connexion admin requise.";return;}const r=await resp.json(),l=r.incidents||[],pa=!!r.peut_ack;il.textContent=l.length?"":"Aucun incident.";l.forEach(i=>{const d=document.createElement("div");d.className="hint-text";d.style.cssText="display:flex;align-items:center;justify-content:space-between;gap:8px;padding:3px 0";const s=document.createElement("span");s.textContent=`${i.sonde_nom} (${i.groupe}) — ${i.statut}${i.en_cours?" (en cours)":` (${Math.round((i.duree_sec||0)/60)}m)`} · ${new Date(i.debut_unix*1000).toLocaleString("fr-FR")}${i.motif?` · ${i.motif}`:""}${i.acquitte?` · ✓ Ack ${i.ack_par}${i.ack_note?` (${i.ack_note})`:""}`:""}`;d.appendChild(s);if(pa){const b=document.createElement("button");b.type="button";b.className="btn-small";b.textContent=i.acquitte?"Retirer ack":"Ack";b.onclick=async()=>{if(i.acquitte){await fetch(`/api/incidents/${i.id}/ack`,{method:"DELETE"});}else{const n=prompt("Note d'acquittement (optionnel) :","");if(n===null)return;await fetch(`/api/incidents/${i.id}/ack`,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({note:n})});}chargerInc();};d.appendChild(b);}il.appendChild(d);});}catch{il.textContent="Erreur chargement.";}}if(ib&&il)ib.addEventListener("toggle",chargerInc);
["tous-q","tous-no-ok","tous-tri"].forEach((id)=>{const e=document.getElementById(id);if(e)e.addEventListener(id==="tous-q"?"input":"change",()=>{if(dernierEtat)renderEtat(dernierEtat);});});
