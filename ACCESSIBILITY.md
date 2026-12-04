# Accessibilité et Éco-conception — Loupe

Loupe vise la conformité **WCAG 2.1 niveau AA** ainsi qu'une empreinte numérique minimale (**Green IT**), vérifiées automatiquement à chaque build par la suite de tests Go (`frontend/quality_test.go`).

## Engagements d'accessibilité (WCAG 2.1 AA)

* **Contrastes vérifiés automatiquement** : les 3 thèmes intégrés (`BoWiz`, `Sombre`, `Clair`) sont testés programmatiquement (`TestAccessibiliteContrasteWCAG`) pour garantir un ratio de contraste conforme sur les textes, badges et boutons.
* **Navigation au clavier & focus** : piégeage du focus (`Tab` / `Shift+Tab`) dans le tiroir de détail et restitution du focus à la fermeture, *roving tabindex* sur les onglets, support `@media (prefers-reduced-motion: reduce)` et `color-scheme`.
* **Navigation au clavier** : lien d'évitement (*Aller au contenu principal*), ordre de tabulation logique, fermeture des modales et tiroirs au clavier, états `:focus-visible` explicites.
* **Sémantique HTML & lecteurs d'écran** : structure par repères (`<header>`, `<main>`, `<footer>`, `<section>`), attributs `aria-live="polite"` sur le bandeau d'état global et les alertes de maintenance, icônes décoratives masquées (`aria-hidden="true"`).
* **Indépendance vis-à-vis de la couleur** : chaque état (`Opérationnel`, `Dégradé`, `Incident`, `Maintenance`) est systématiquement accompagné d'un libellé textuel explicite en plus de l'indicateur visuel.

## Sobriété numérique (Green IT)

* **Budget strict `< 150 Ko`** : le poids total non compressé de l'ensemble du frontend embarqué (HTML, CSS, JS, SVG) est contrôlé par `TestGreenITBudgetPoidsEtZeroCDN`.
* **Zéro requête tierce** : aucun CDN, aucune police distante, aucun script de suivi ou d'analyse externe.
* **Mises à jour en temps réel économes** : utilisation de *Server-Sent Events* (SSE) légers au lieu d'un polling HTTP agressif.

## Signaler un problème d'accessibilité

Si tu rencontres un obstacle de navigation clavier, de lecture d'écran ou de contraste, ouvre une Issue en précisant la page concernée (`/`, `/statut` ou `/admin`), le thème actif et ton navigateur.
