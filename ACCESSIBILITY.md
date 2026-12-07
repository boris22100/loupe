# Accessibilité et Éco-conception — Loupe

Loupe vise la conformité **WCAG 2.1 niveau AA** ainsi qu'une empreinte numérique minimale (**Green IT**), vérifiées automatiquement à chaque build par `frontend/quality_test.go`.

## Engagements d'accessibilité (WCAG 2.1 AA)

- **Contrastes vérifiés automatiquement** : les 3 thèmes intégrés (`BoWiz`, `Sombre`, `Clair`) sont testés programmatiquement (`TestAccessibiliteContrasteWCAG`) pour garantir un ratio de contraste conforme sur les textes, badges et boutons.
- **Navigation au clavier & focus** : lien d'évitement (*Aller au contenu principal*), ordre de tabulation logique, états `:focus-visible` explicites, *roving tabindex* sur les onglets (`Flèches`, `Début`, `Fin`), piégeage du focus (`Tab` / `Shift+Tab`) dans le tiroir de détail (incluant l'historique des incidents 7 jours) et restitution du focus à la fermeture.
- **Filtres & journal d'incidents accessibles** : champ de recherche de la vue *Tous* muni d'un `aria-label` explicite, cases à cocher nativement labellisées (**Masquer les OK**, **Anomalies en tête**), panneau dépliable `<details>` pour le journal des incidents et actions d'acquittement utilisables au clavier.
- **Sémantique HTML & ARIA** : repères (`<header>`, `<main>`, `<footer>`, `<section>`), onglets conformes (`role="tablist"`, `role="tab"`, `role="tabpanel"`, `aria-selected`, `aria-controls`, `aria-labelledby`), `aria-live="polite"` sur le bandeau d'état global et les alertes de maintenance, icônes décoratives masquées (`aria-hidden="true"`).
- **Préférences utilisateur & indépendance couleur** : support `@media (prefers-reduced-motion: reduce)` et `color-scheme` ; chaque état (`Opérationnel`, `Dégradé`, `Incident`, `Maintenance`) est systématiquement accompagné d'un libellé textuel explicite.

## Sobriété numérique (Green IT)

- **Budget strict `< 150 Ko` brut (`< 50 Ko` gzip)** : le poids total de l'ensemble du frontend embarqué (HTML, CSS, JS, SVG) est contrôlé par `TestGreenITBudgetPoidsEtZeroCDN`.
- **Zéro requête tierce** : aucun CDN, aucune police distante, aucun script de suivi ou d'analyse externe.
- **Temps réel économe** : *Server-Sent Events* (SSE) légers au lieu d'un polling HTTP agressif.

## Audit manuel (clavier, lecteur d'écran & réduction de mouvement)

En complément des contrôles automatisés de `frontend/quality_test.go`, une passe manuelle complète est suivie sur la branche `1.x` (clavier seul + NVDA / VoiceOver) :

| Parcours vérifié | Critères | Statut |
| :--- | :--- | :--- |
| `/` — Navigation clavier, lien d'évitement, onglets (`Flèches`/`Début`/`Fin`), filtres vue *Tous*, tiroir 7 j (`Tab`/`Échap`) | Focus piégé et restitué, boutons **Ack** annoncés | Planifié (audit terrain) |
| `/statut` — Repères ARIA, bandeau `aria-live="polite"`, changement de thème | États annoncés par texte, aucune info portée uniquement par la couleur | Planifié (audit terrain) |
| `/admin` — Login → création/édition sonde (`smtp`/`STARTTLS`) → sauvegarde → modale **Déployer** → export `.tar.gz` | Zéro piège clavier, retours d'état vocalisés | Planifié (audit terrain) |
| Préférence OS `prefers-reduced-motion: reduce` | Transitions et animations désactivées | Planifié (audit terrain) |

## Signaler un problème d'accessibilité

Si tu rencontres un obstacle de navigation clavier, de lecture d'écran ou de contraste, ouvre une Issue en précisant la page concernée (`/`, `/statut` ou `/admin`), le thème actif et ton navigateur.
