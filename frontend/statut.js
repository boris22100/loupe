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

  const elTitre = document.getElementById("pub-titre");
  const elSousTitre = document.getElementById("pub-sous-titre");
  const elSse = document.getElementById("pub-sse");
  const elMaj = document.getElementById("pub-maj");
  const elHero = document.getElementById("pub-hero");
  const elHeroDot = document.getElementById("pub-hero-dot");
  const elHeroTitle = document.getElementById("pub-hero-title");
  const elHeroSub = document.getElementById("pub-hero-sub");
  const elMaint = document.getElementById("pub-maint");
  const elGroupes = document.getElementById("pub-groupes");
  const elCounts = document.getElementById("pub-counts");

  let themeServeurApplique = false;

  function esc(str) {
    return String(str ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function fmtHeure(unixSec, avecDate = false) {
    const d = new Date(unixSec * 1000);
    if (avecDate) {
      return d.toLocaleString("fr-FR", { day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit" });
    }
    return d.toLocaleTimeString("fr-FR", { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  }

  function libelleStatut(st) {
    if (st === "erreur") return "Incident";
    if (st === "degrade") return "Dégradé";
    if (st === "maintenance") return "Maintenance";
    return "Opérationnel";
  }

  function dotClass(st) {
    if (st === "erreur") return "dot dot-erreur";
    if (st === "degrade" || st === "maintenance") return "dot dot-degrade";
    if (st === "vide") return "dot dot-vide";
    return "dot dot-ok";
  }

  function render(data) {
    if (!themeServeurApplique && data.theme) {
      appliquerTheme(themeInitial(data.theme), false);
      themeServeurApplique = true;
    }

    elTitre.textContent = data.titre || "Statut des services";
    elSousTitre.textContent = data.sous_titre || "Disponibilité en temps réel";
    document.title = `${data.titre || "Statut des services"} — Loupe`;

    if (data.dernier_balayage_unix) {
      elMaj.textContent = `Maj ${fmtHeure(data.dernier_balayage_unix)}`;
    }

    const total = (data.total_ok || 0) + (data.total_degrade || 0) + (data.total_erreur || 0);
    elCounts.textContent = `${data.total_ok || 0}/${total} opérationnel${(data.total_ok || 0) > 1 ? "s" : ""}`;

    const st = data.statut_global || "vide";
    elHero.className = `status-hero status-${st}`;
    elHeroDot.className = dotClass(st);
    if (st === "ok") {
      elHeroTitle.textContent = "Tous les services sont opérationnels";
      elHeroSub.textContent = "Aucun incident en cours.";
    } else if (st === "maintenance") {
      elHeroTitle.textContent = "Maintenance planifiée en cours";
      elHeroSub.textContent = "Certaines perturbations temporaires peuvent survenir.";
    } else if (st === "degrade") {
      elHeroTitle.textContent = "Performance dégradée sur un ou plusieurs services";
      elHeroSub.textContent = `${data.total_degrade || 0} service(s) dégradé(s).`;
    } else if (st === "erreur") {
      elHeroTitle.textContent = "Incident détecté sur un ou plusieurs services";
      elHeroSub.textContent = `${data.total_erreur || 0} service(s) indisponible(s).`;
    } else {
      elHeroTitle.textContent = "Aucun service public configuré";
      elHeroSub.textContent = "Aucun service n'est actuellement publié sur cette page.";
    }

    if (data.maintenance && data.maintenance.active) {
      const fin = data.maintenance.fin_unix ? ` · Fin prévue : ${fmtHeure(data.maintenance.fin_unix, true)}` : "";
      elMaint.innerHTML = `<strong>Maintenance en cours :</strong> ${esc(data.maintenance.motif || "Intervention technique")}${esc(fin)}`;
      elMaint.classList.remove("hidden");
    } else {
      elMaint.classList.add("hidden");
    }

    const groupes = data.groupes || [];
    if (groupes.length === 0) {
      elGroupes.innerHTML = '<div class="pub-card"><div class="panel-empty">Aucun service public à afficher.</div></div>';
      return;
    }

    elGroupes.innerHTML = groupes
      .map((g) => {
        const rows = (g.sondes || [])
          .map((s) => {
            const hist = s.historique || [];
            const pad = Math.max(0, 16 - hist.length);
            const bars =
              Array(pad).fill('<span class="spark-bar"></span>').join("") +
              hist
                .slice(-16)
                .map((h) => `<span class="spark-bar ${esc(h)}"></span>`)
                .join("");

            const latTxt = s.latence_ms !== undefined && s.latence_ms !== null ? `${s.latence_ms} ms` : "";
            const dispoTxt = `${Number(s.disponibilite_pct ?? 100).toFixed(1).replace(".", ",")} %`;

            return `
              <div class="pub-row">
                <div class="pub-ident">
                  <span class="${dotClass(s.statut)}" aria-hidden="true"></span>
                  <span class="sonde-nom">${esc(s.nom)}</span>
                </div>
                <div class="pub-metrics">
                  ${latTxt ? `<span class="pub-lat">${esc(latTxt)}</span>` : ""}
                  <span class="pub-dispo" title="Disponibilité récente">${esc(dispoTxt)}</span>
                  <div class="spark" aria-hidden="true">${bars}</div>
                  <span class="tab-badge ${s.statut === "maintenance" ? "degrade" : esc(s.statut)}">${esc(libelleStatut(s.statut))}</span>
                </div>
              </div>
            `;
          })
          .join("");

        return `
          <section class="pub-card">
            <div class="groupe-section-bar">
              <span class="groupe-nom">${esc(g.nom)}</span>
              <span class="tab-badge ${g.statut === "maintenance" ? "degrade" : esc(g.statut)}">${g.ok}/${g.total}</span>
            </div>
            <div>${rows}</div>
          </section>
        `;
      })
      .join("");
  }

  function connecterSSE() {
    const es = new EventSource("/api/statut/flux");
    es.onopen = () => {
      elSse.textContent = "En direct";
      elSse.classList.remove("offline");
    };
    es.onmessage = (ev) => {
      try { render(JSON.parse(ev.data)); } catch (_) {}
    };
    es.onerror = () => {
      elSse.textContent = "Reconnexion…";
      elSse.classList.add("offline");
    };
  }

  fetch("/api/statut", { cache: "no-store" })
    .then((r) => r.json())
    .then(render)
    .catch(() => {});

  connecterSSE();
})();
