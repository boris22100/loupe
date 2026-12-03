let dernierEtat = null;

function formaterDuree(secondes) {
  const s = Math.max(0, Math.floor(secondes));
  if (s < 60) return `${s} s`; const m = Math.floor(s / 60); if (m < 60) return `${m} min`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h} h${m % 60} min`;
  const j = Math.floor(h / 24);
  return `${j} j${h % 24} h`;
}

function echapper(str) {
  const d = document.createElement("div");
  d.textContent = str ?? "";
  return d.innerHTML;
}

function rendreBarres(historique) {
  const max = 16;
  const list = Array.isArray(historique) ? historique.slice(-max) : [];
  const vides = Math.max(0, max - list.length);
  let html = "";
  for (let i = 0; i < vides; i++) html += `<span class="bar"></span>`;
  for (const st of list) {
    const cls = st === "ok" ? "bar-ok" : st === "degrade" ? "bar-degrade" : "bar-erreur";
    html += `<span class="bar ${cls}"></span>`; } return html; }  function mettreAJourCompteurs() { if (!dernierEtat) return; const maintenant = Math.floor(Date.now() / 1000); const delta = Math.max(0, maintenant - dernierEtat.dernier_balayage_unix); document.getElementById("pill-verif").textContent = `Vérifié il y a ${delta} s`;

  const uptime = formaterDuree(maintenant - dernierEtat.demarrage_unix);
  document.getElementById("pied").textContent =
    `En veille depuis ${uptime} · dernier balayage en ${dernierEtat.duree_balayage_ms} ms · Loupe v0.2.1`;
}

function rendre(etat) {
  dernierEtat = etat;
  document.title = `${etat.nom} — Observabilité`; document.getElementById("app-nom").textContent = etat.nom; document.getElementById("app-sous-titre").textContent = `${etat.sous_titre} · Toutes les ${etat.intervalle_sec} s`;

  const bandeau = document.getElementById("bandeau");
  const titre = document.getElementById("bandeau-titre");
  const detail = document.getElementById("bandeau-detail");

  bandeau.className = `banner banner-${etat.statut_global}`;
  if (etat.statut_global === "ok") {
    titre.textContent = "Tout est net, rien à signaler.";
    detail.innerHTML = `<span class="dot dot-ok"></span> ${etat.total_ok} sondes opérationnelles`;
  } else if (etat.statut_global === "degrade") {
    const pluriel = etat.total_degrade > 1 ? "points" : "point";
    titre.textContent = `${etat.total_degrade}${pluriel} à inspecter.`;
    detail.innerHTML = `<span class="dot dot-degrade"></span> ${etat.total_ok} ok · ${etat.total_degrade} dégradé(s)`;
  } else {
    const pluriel = etat.total_erreur > 1 ? "services hors ligne" : "service hors ligne";
    titre.textContent = `${etat.total_erreur}${pluriel}.`;
    detail.innerHTML = `<span class="dot dot-erreur"></span> ${etat.total_ok} ok · ${etat.total_erreur} en erreur`;
  }

  const grille = document.getElementById("grille");
  grille.innerHTML = (etat.groupes || []).map((g) => {
    const badge = g.ok === g.total ? `${g.ok} ok` : `${g.ok}/${g.total} ok`;
    const lignes = (g.sondes || []).map((s) => `
      <div class="row">
        <div class="row-left">
          <div class="row-title">
            <span class="dot dot-${echapper(s.statut)}"></span>
            <span>${echapper(s.nom)}</span>
          </div>
          <div class="row-detail">${echapper(s.detail)}</div>
        </div>
        <div class="row-right">
          <div class="metric">${echapper(s.valeur)}</div>
          <div class="bars">${rendreBarres(s.historique)}</div>
        </div>
      </div>
    `).join("");

    return `
      <article class="card">
        <div class="card-header">
          <span>${echapper(g.nom)}</span>
          <span>${badge}</span>
        </div>
        <div>${lignes}</div>
      </article>
    `;
  }).join("");

  mettreAJourCompteurs();
}

function connecterFlux() {
  const source = new EventSource("/api/flux");
  source.onmessage = (event) => {
    try {
      rendre(JSON.parse(event.data));
    } catch (e) {
      console.error("Erreur JSON SSE :", e);
    }
  };
  source.onerror = () => {
    document.getElementById("pill-verif").textContent = "Reconnexion...";
  };
}

connecterFlux();
setInterval(mettreAJourCompteurs, 1000);
