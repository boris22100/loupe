# Journal des modifications (Changelog)

Toutes les évolutions notables de **Loupe** sont documentées dans ce fichier.
Le format s'appuie sur [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/) et la gestion des versions suit [SemVer](https://semver.org/lang/fr/).

## [1.1.1] - 2026-12-18

### Corrections
- **Tableau de bord privé : fin de la boucle « Reconnexion… »** : depuis l'accès privé par défaut (1.1.0), un visiteur anonyme voyait le bandeau « Reconnexion… » (SSE en boucle sur `/api/flux` en 401) et un état « Non configuré » trompeur (`/api/etat` en 401 rendu comme un état vide). Le tableau de bord affiche désormais un bandeau clair « Tableau de bord privé » avec un lien vers `/admin`, l'EventSource s'arrête en cas de 401 (la reconnexion ne reste active que pour les coupures réseau), et le journal des incidents indique « Connexion admin requise. ».
- **CI : actions migrées vers Node 24** : les 11 actions GitHub sont mises à jour vers des versions dont le runtime est `node24` (fin des avertissements de dépréciation Node 20) : `checkout` v7.0.1, `setup-go` v7.1.0, `upload-artifact` v7.0.2, `download-artifact` v8.0.2, `setup-qemu` v4.4.0, `setup-buildx` v4.4.1, `login` v4.8.0, `metadata` v6.2.0, `build-push` v7.4.0, `sbom-action` v0.24.4, `cosign-installer` v4.1.4 — toutes épinglées par SHA vérifié.

## [1.1.0] - 2026-12-14

### ⚠️ Rupture (breaking change)
- **Tableau de bord et API privés par défaut** : `general.acces_prive` vaut désormais `true` par défaut. `/`, `/api/etat`, `/api/sonde/*`, `/api/flux` exigent une session admin tant qu'aucun opt-out explicite (`acces_prive: false`) n'est présent dans `loupe.yml`. Le démarrage est refusé (`log.Fatal`) si le mode privé est actif sans `LOUPE_ADMIN_PASS`. Pour retrouver l'ancien comportement (tableau de bord public), ajouter explicitement `acces_prive: false`.

### Sécurité & Durcissement
- **Toolchain & dépendances** : passage à Go 1.27.5 (`GO-2026-7037` à `7052`) et `golang.org/x/net v0.64.0`.
- **Protection CSRF effective sur toutes les mutations authentifiées par cookie (L1)** : chaque route mutative (`/api/auth/login`, `/api/auth/logout`, `/api/admin/config`, `/api/admin/config/yaml`, `/api/admin/tester`, `/api/admin/maintenance`, `/api/admin/pangolin/parse`, `/api/incidents/*/ack`) applique une triple barrière `exigerMutationLegitime` : refus `403` si `Sec-Fetch-Site` est `cross-site`, vérification que `Origin` correspond à l'hôte servi (en-tête `X-Forwarded-Host` honoré uniquement avec `LOUPE_TRUST_PROXY`), et exigence `Content-Type: application/json` sur les endpoints JSON mutatifs. Cookie de session passé en `SameSite=Strict`.
- **Expansion `${VAR}` restreinte (L1)** : les variables d'environnement sensibles (`LOUPE_ADMIN_PASS`, `LOUPE_ADMIN_USER`, `LOUPE_TRUST_PROXY`, `LOUPE_STATUT_HOST`, `AGENT_SECRET`, `AGENT_ID`) ne sont plus résolues dans le YAML : elles restent littérales sous forme `${...}` et ne peuvent plus fuiter via la configuration ou `/api/statut`.
- **Accès privé par défaut (L3)** : `AccesPrive` devient `*bool` (défaut `true`), refus de démarrage si activé sans mot de passe admin, et messages d'erreur génériques (`log.Printf` côté serveur, jamais `err.Error()` renvoyé au client).
- **Anti-brute-force & rate-limit agents (L5/L6)** : le contrôle de signature précède tout blocage — une requête authentifiée valide n'est **jamais** rejetée en `429`, même si son IP source a été bloquée par des échecs anonymes ; le comptage d'échecs se fait par `X-Agent-Id` authentifié (repli `ip:` derrière proxy non fiable) ; contrôle et comptage partagent la même section critique (plus de course entre `EstBloque` et `VerifierIdentifiants`) ; les entrées bloquées ne sont jamais évincées ; IP extraite de la droite de `X-Forwarded-For` hors proxys de confiance.
- **Chaîne logicielle CI (L7)** : épinglage des 11 actions GitHub par SHA (vérifié par `git/refs/tags`) et `permissions: contents: read` à la racine du workflow.

### Fiabilité & Documentation
- **Alertes (L8)** : vérification des codes HTTP 2xx, reprises bornées par canal et déclenchement par seuil `>=` avec garde `!enAlerte`.
- **Plafonds serveur (commune 5)** : `http.MaxBytesReader` sur toutes les routes lisant un corps (JSON 2 Mio, YAML 2 Mio, blueprint 4 Mio, test 64 Kio) avec réponse `413` explicite, et `ReadTimeout: 30s` sur le serveur HTTP.
- **Documentation** : avertissement sur l'exposition du socket Docker et recommandation d'un proxy de socket filtrant (L4) ; nouveau comportement par défaut documenté dans `README.md` et `SECURITY.md`.

## [1.0.0] - 2026-12-07

Première version stable de **Loupe** — contrat externe gelé en SemVer `1.x` (voir [COMPATIBILITY.md](COMPATIBILITY.md)).

### Points clés de la `1.0.0`
- **Surveillance complète & autonome** : sondes `pangolin` (externe TLS/SSO + interne), `http`/`https`, `tcp`, `ping` ICMP non privilégié, `tls`, `dns`, `adguard`, `docker`, `docker_conteneur`, `systeme`, `temperature`, `smtp`/`smtps`/`imap`/`imaps` (`STARTTLS`) et `agent`.
- **Agents Push durcis (HMAC-SHA256 uniquement)** : zéro port entrant, anti-rejeu `±5 min`, anti-brute-force par IP, tampon FIFO local (`AGENT_BUFFER_MAX`) et surveillance de processus Linux (`AGENT_PROCESSUS`).
- **Exploitation & résilience** : stockage SQLite avec migrations atomiques (`schema_version`), vue *Tous* filtrable, tiroir d'historique 7 jours, acquittement d'incidents (`Ack`), fenêtres de maintenance, page publique isolée (`/statut` / `LOUPE_STATUT_HOST`) et sauvegarde/restauration à chaud (`GET /api/admin/backup`).
- **Sobriété & accessibilité** : interface sans dépendance ni CDN (< 150 Ko brut / < 50 Ko gzip), 3 thèmes WCAG 2.1 AA (`BoWiz`, `Sombre`, `Clair`).
- **Sécurité & chaîne logicielle** : image `FROM scratch` non privilégiée (`1000:1000`), `go vet`, `staticcheck`, `go test -race` (couverture > 64 % + seeds de fuzzing), `govulncheck`, scan `Trivy` bloquant, SBOM SPDX (`Syft`), signature et attestation `Cosign` keyless sur GHCR et `checksums.txt`.

## [0.9.5] - 2026-12-07

### Contrat & Documentation pré-1.0
- **Gel du contrat externe (`COMPATIBILITY.md`)** : formalisation des garanties SemVer `1.x` (`loupe.yml`, `.env`, routes `/api/*`, protocole Agent Push HMAC-SHA256, archive `.tar.gz` de sauvegarde) et politique de dépréciation.
- **Procédure de restauration & Périmètre 1.0 (`README.md`)** : guide complet de restauration à froid (`loupe.yml`, `loupe.db`, purge `-wal`/`-shm`, `chown 1000:1000`, contrôle `schema_version`) et clarification des choix assumés de la `1.0`.
- **Suivi d'audit manuel d'accessibilité (`ACCESSIBILITY.md`)** : parcours clavier, lecteur d'écran et `prefers-reduced-motion` sur `/`, `/statut` et `/admin`.

### Sécurité & Qualité
- **Fuzzing Go natif (`func Fuzz*`)** : 4 cibles validées sur 91,4 M d'exécutions (0 crash) couvrant `config` YAML, `probe` blueprint Pangolin, `agent` JSON (32 Ko max) + HMAC et `storage` parseur de dates SQLite, avec 40 seeds de non-régression en `testdata/fuzz/`.
- **Supply-chain CI (`Syft` + `Cosign`)** : génération d'un SBOM SPDX (`loupe-image.spdx.json`) attaché aux GitHub Releases, signature keyless OIDC et attestation Cosign sur le digest GHCR ; commandes de vérification ajoutées dans `SECURITY.md`.

## [0.9.4] - 2026-12-07

### Sécurité & Contrat pré-1.0
- **Suppression définitive du fallback `Bearer` (`0.7.x`)** : `POST /api/agent/push` exige désormais exclusivement une signature HMAC-SHA256 valide (`X-Agent-Id`, `X-Agent-Timestamp`, `X-Agent-Signature`).
- **Contrat API v1 verrouillé** : ajout de `TestContratAPIv1` (`/sante`, `/api/etat`, `/api/statut`, `/api/incidents`) et `TestIntegrationBackupEtRestauration` (export `.tar.gz`, extraction à froid, réouverture SQLite/YAML et vérification de l'intégrité des incidents acquittés).

### Optimisé (Green IT)
- **Dédoublonnage de `logo.svg`** (servi depuis `favicon.svg` embarqué) et compaction des assets JS/HTML (`frontend/`) : poids ramené à **142,8 Ko** brut (`36,5 Ko` gzip).

### Qualité, CI & Documentation
- **Couverture `internal/probe` portée à 71,7 %** (globale **64,2 %**) : tests locaux sans dépendance externe pour `pangolin`, `docker`, `docker_conteneur`, `systeme`, `temperature` et `dns`.
- **CI GitHub Actions** : relèvement du seuil minimal de couverture de `25 %` à `55 %` (en complément de `staticcheck`, `govulncheck`, `Trivy` et `checksums.txt`).
- **Documentation** : alignement de `SECURITY.md`, `ACCESSIBILITY.md` et `README.md` sur l'ensemble des nouveautés `0.9.x`.

## [0.9.3] - 2026-12-07

### Ajouté
- **Interface `/admin` complète pour `v0.9.2`** : sélection des sondes `smtp`, `smtps`, `imap`, `imaps` avec option `STARTTLS`, et variables `AGENT_PROCESSUS` / `AGENT_BUFFER_MAX` pré-commentées dans les snippets Docker Compose et `systemd`.
- **Documentation & tests pré-1.0** : mise à jour de `README.md` et `.env.example` (sondes mail, résilience agent, acquittement, sauvegardes, migrations SQLite) et renforcement des tests sur `internal/probe` et `internal/config`.

## [0.9.2] - 2026-12-07

### Ajouté
- **Tampon local borné dans l'agent (`TamponRapports`)** : conservation FIFO des rapports en cas de coupure réseau (`AGENT_BUFFER_MAX`, 60 par défaut) avec rejeu ordonné et signature HMAC fraîche à la reconnexion.
- **Vérification des processus Linux (`/proc/<pid>/comm`)** : variable `AGENT_PROCESSUS` (liste séparée par des virgules), remontée dans `RapportAgent.Processus` et alerte `erreur` côté sonde `agent` si un processus attendu est absent.
- **Sondes `smtp`, `smtps`, `imap` et `imaps`** : vérification des bannières (`220` / `* OK`), négociation `STARTTLS` (`starttls: true` ou port `587`), contrôle d'expiration du certificat TLS et latence en millisecondes (100 % bibliothèque standard).

## [0.9.1] - 2026-12-07

### Ajouté
- **Filtres & tri sur la vue *Tous*** : recherche instantanée par nom/détail/groupe, case **Masquer les OK** et tri **Anomalies en tête** (`erreur` → `degrade` → `vide` → `ok`).
- **Incidents 7 jours dans le tiroir détaillé** : support des paramètres `?sonde_id=...&jours=7` sur `GET /api/incidents` (`ListerIncidentsSonde`) et section dédiée dans le tiroir avec statut d'acquittement.

## [0.9.0] - 2026-12-07

### Ajouté
- **Migrations SQLite versionnées (`schema_version`)** : gestion atomique des migrations dans `internal/storage/migrations.go` avec upgrade sans perte depuis `0.8.x` (`v0 → v1 → v2`) et blocage explicite en cas de downgrade.
- **Acquittement d'incidents** : colonnes `ack_par`, `ack_unix`, `ack_note` sur `incidents`, endpoints authentifiés `POST`/`DELETE /api/incidents/{id}/ack` et bouton **Ack** / **Retirer ack** dans le journal des incidents (visible uniquement pour les administrateurs connectés).

### Optimisé
- **Green IT** : passe d'allègement des fichiers JS/HTML (`frontend/`) pour conserver une marge confortable sous le plafond de 150 Ko non compressés.

### Tests
- Ajout de `internal/storage/migrations_test.go` (upgrade `0.8.x`, idempotence, refus de downgrade) et `TestIntegrationIncidentAck` dans `internal/server/integration_v08_test.go`.

## [0.8.8] - 2026-12-06

### Amélioré
- **Lisibilité du débit réseau (`systeme` et `agent`)** : formatage aéré avec unité mutualisée (`↓ 697 · ↑ 54 Ko/s`), compaction de la ligne `systeme` et suppression de la troncature CSS (`...`) sur `.sonde-detail` pour afficher toutes les métriques sans masquage.

## [0.8.7] - 2026-12-06

### Ajouté
- **Débit réseau hôte (`systeme` et `agent`)** : mesure du trafic Rx/Tx (`Réseau ↓… ↑…`) depuis `/proc/1/net/dev` (en filtrant `lo`, `br-*`, `docker*`, `veth*`, `wg*`, etc.), remonté automatiquement dans la sonde `systeme` et dans `RapportAgent` (`net_rx_bps`, `net_tx_bps`).

### Tests
- Ajout de `TestReseauNetDevFixtures` dans `internal/probe/probe_extra2_test.go`.

## [0.8.6] - 2026-12-06

### Corrigé
- **Fuite de descripteurs de fichiers (`too many open files`)** : activation de `DisableKeepAlives: true` sur `dockerClient` et sur un transport HTTP partagé pour les sondes (`http`, `adguard`, `pangolin`), et ajout de `IdleTimeout: 60s` sur le serveur HTTP (`cmd/loupe/main.go`).

### Tests
- Ajout de `TestTransportsSansKeepAlive` dans `internal/probe/probe_extra2_test.go`.

## [0.8.5] - 2026-12-06

### Sécurité
- **Anti-brute-force sur `POST /api/agent/push`** : limitation dédiée par IP (blocage temporaire de 5 min avec `429 Too Many Requests` et `Retry-After` après 10 échecs d'authentification consécutifs), isolée du limiteur `/admin`.
- **`SECURITY.md`** : documentation de la protection anti-brute-force sur l'endpoint agent.

### Tests
- Ajout de `TestIntegrationAgentPushBruteForceIP` dans `internal/server/integration_v08_test.go`.

## [0.8.4] - 2026-12-06

### Tests
- **Intégration bout-en-bout (`internal/server`)** : test E2E complet (`BalayerMaintenant` -> `/api/etat` -> `/api/sonde` -> `/api/incidents` -> téléchargement `/api/admin/backup`, extraction `.tar.gz` et réouverture réelle du SQLite).
- **Couverture renforcée** :
  - `internal/alert` (~92 %) : tests webhooks `httptest` (Discord, Mattermost, ntfy, JSON) et cycle alerte/rétablissement.
  - `internal/config` (~70 %) : validation, préservation `${VAR}`, round-trip YAML et bornes de rétention.
  - `internal/agent` (~56 %) : tests du collecteur (`/proc`, `/sys/class/hwmon`, rootfs) sur fixtures locales.
  - `internal/probe` (~31 %) : tests TLS (`httptest.NewTLSServer`), HTTPS auto-signé et fixtures système `/proc`.

### Documentation
- **`SECURITY.md`** : ajout du modèle de menace des agents Push (fenêtre anti-rejeu HMAC ±5 min, idempotence du push, limites du fallback `Bearer`).

## [0.8.3] - 2026-12-06

### Corrigé
- **Interface `/admin`** : déclaration explicite de `agentsMeta` dans `admin.js` pour restaurer l'affichage des badges de version sur les lignes d'agents.

### Tests
- **Intégration HTTP (`httptest`)** : couverture des endpoints `GET /api/incidents`, `GET /api/admin/backup` (auth `401`, login, vérification de l'archive `.tar.gz`) et `POST /api/agent/push` (HMAC-SHA256 valide/altéré/expiré + fallback Bearer).
- **Couverture `internal/probe` & `internal/agent`** : ajout de tests unitaires (TCP, HTTP 503, AdGuard, Agent/expiration, Blueprint Pangolin, registre et températures `hwmon`).

## [0.8.2] - 2026-12-06

### Corrigé
- **Sauvegarde à chaud (`GET /api/admin/backup`)** : repli automatique du répertoire temporaire sur le dossier de la base SQLite (`data/`) lorsque `/tmp` est absent dans l'image `FROM scratch`.

## [0.8.1] - 2026-12-06

### Ajouté
- **Interface `/admin`** : bouton **Sauvegarde** (`GET /api/admin/backup`) dans la barre d'actions et champ **Rétention (j)** (`general.retention_jours`, `1..365`).
- **Tableau de bord (`/`)** : panneau natif dépliable **Journal des incidents** chargeant `/api/incidents` à la demande (sans impact sur le budget Green IT).

## [0.8.0] - 2026-12-06

### Ajouté
- **Rétention configurable et agrégation horaire SQLite** : nouveau paramètre `general.retention_jours` (défaut `30`, borné `1..365`), conservation haute résolution sur 7 jours puis agrégation horaire automatique (`min`/`moy`/`max` et pire statut) dans `releves_horaires`.
- **Authentification agent HMAC-SHA256 anti-rejeu** : signature des pushs via `X-Agent-Timestamp` et `X-Agent-Signature` (fenêtre ±5 min), rétrocompatible `Bearer` pour les agents `0.7.x`.
- **Sauvegarde à chaud (`GET /api/admin/backup`)** : export authentifié en `.tar.gz` contenant `loupe.yml` et un snapshot SQLite cohérent généré via `VACUUM INTO`.
- **Journal des incidents (`GET /api/incidents`)** : suivi automatique des transitions `ok` ↔ `degrade`/`erreur` dans SQLite (ouverture, escalade, résolution et durée).

### Amélioré
- **Versioning centralisé** : injection dynamique de `version.Version` côté Go dans le HTML servi, avec contrôle qualité anti-version en dur.
- **Accessibilité ARIA** : ajout de `aria-controls`, `aria-labelledby`, `role="tab"`/`role="tabpanel"` et navigation clavier sur les onglets, tout en respectant le budget Green IT.
- **CI/CD** : activation de `go test -race` et d'un seuil minimal bloquant de couverture de code dans GitHub Actions.

## [0.7.4] - 2026-12-04

### Administration & Agents
* **Suivi de version des agents dans `/admin`** : ajout de `GET /api/admin/agents` exposant `version_serveur` et les métadonnées remontées par chaque agent (`version`, `hostname`, `os`, `arch`, `RecuLe`).
* **Badge version & alerte mise à jour** : affichage de la version remontée sur chaque sonde `agent` dans `/admin` avec signalement visuel si l'agent est en retard par rapport au serveur.

## [0.7.3] - 2026-12-04

### Sécurité & Configuration
* **Mode dashboard privé (S4)** : nouvelle option `general.acces_prive: true` protégeant `/api/etat`, `/api/sonde` et `/api/flux` derrière la session admin (sans impacter `/statut`).
* **Échappement `$$` (S5)** : `etendreEnvSecurise()` préserve les `$` littéraux dans les secrets échappés en `$$`.

### Qualité & CI
* **Conformité `staticcheck`** : conservation du contrôle sur `budgetMaxBytes` en complément du budget `gzip` et nettoyage de la variable `port` inutilisée dans `internal/probe/probe.go`.
* **Tests unitaires (C4)** : ajout de tests sur `internal/alert`, `internal/probe` et `internal/config`.
* **Analyse statique CI (C5)** : ajout de `go vet ./...` et `staticcheck ./...` dans GitHub Actions.

## [0.7.2] - 2026-12-04

### Accessibilité (WCAG 2.1 AA)
* **Tiroir de détail (`role="dialog"`)** : focus automatique à l'ouverture, piégeage `Tab` / `Shift+Tab` et restitution du focus à la fermeture.
* **Onglets ARIA** : `aria-label` sur le `tablist` et *roving tabindex* (`0` / `-1`).
* **Graphique & survol** : graphe de latence focusable au clavier (`role="img"` + `aria-label`), suppression des `title` redondants au survol seul.
* **Préférences système** : ajout de `@media (prefers-reduced-motion: reduce)` et `color-scheme` par thème.

### Green IT & Documentation
* Contrôle du budget frontend compressé `gzip` (`< 50 Ko`) dans `frontend/quality_test.go`.
* Documentation des commandes de mise à jour des agents (Docker Compose, NAS UGREEN, `systemd`) dans `README.md`.

## [0.7.1] - 2026-12-04

### Performance & Green IT
* **Compression `gzip` & Cache HTTP** : ajout d'un middleware `gzip` (hors SSE `/api/flux`, `-75 %` de bande passante) et `Cache-Control: public, max-age=86400` sur les assets statiques (`no-store` sur HTML).
* **Budget Green IT gzip** : suivi du poids compressé (`< 50 Ko`) dans `frontend/quality_test.go`.
* **Requête SQLite directe (C2)** : suppression de l'introspection `sqlite_master` / `PRAGMA table_info` dans `RelevesDepuis()`.

### Qualité
* **Version centralisée (C1)** : package `internal/version` injectable via `-ldflags -X`.
* **Sémaphore de balayage (C3)** : limitation à 32 sondes concurrentes dans `Moteur.balayer()`.
* **Purge alertes (C6)** : nettoyage des compteurs d'échecs des sondes supprimées via `PurgerSondes()`.

## [0.7.0] - 2026-12-04

### Sécurité
* **Isolation `LOUPE_STATUT_HOST` (S1)** : `X-Forwarded-Host` n'est plus honoré par défaut ; ajout de `LOUPE_TRUST_PROXY=1` (opt-in) pour les déploiements derrière reverse proxy.
* **Anti-brute-force & mémoire (S2)** : `ipClient()` n'honore `X-Forwarded-For` / `X-Real-IP` qu'avec `LOUPE_TRUST_PROXY=1` ; purge et plafond à `10 000` entrées sur `tentatives` et `sessions`.
* **Permissions configuration (S3)** : `ecrireAtomique()` écrit désormais en `0600` et échoue explicitement au lieu d'un fallback non atomique silencieux.
* **Stdlib Go 1.27.4 & CI `govulncheck` (S6)** : correction de `GO-2026-6859` et `GO-2026-6809`, ajout de `govulncheck ./...` bloquant dans GitHub Actions.
* **Erreurs `/api/sonde`** : masquage des erreurs SQL brutes dans les réponses HTTP 500.

## [0.6.4] - 2026-12-04

### Sécurité
* Passage de l'image Docker finale sur `FROM scratch` (binaire statique + `ca-certificates.crt` uniquement) : suppression complète des paquets Alpine (`busybox`, `busybox-binsh`, `ssl_client`, `zlib`) et résolution des CVE-2026-140044 et CVE-2026-4738.

## [0.6.3] - 2026-12-04

### Corrigé
* Indentation explicite et nettoyage du commentaire en fin de ligne dans le générateur Docker Compose de `/admin`.

## [0.6.2] - 2026-12-04

### Ajouté
* Raccourci **+ Nouvel agent**, auto-remplissage de `AGENT_ID` et bouton **Enregistrer & Déployer** en un clic dans `/admin`.

## [0.6.1] - 2026-12-04

### Corrigé
* Affichage des champs de configuration des sondes `agent` et génération automatique du secret dans `/admin`.

## [0.6.0] - 2026-12-04

### Ajouté
* **Mode Agent Push (`--agent` / `LOUPE_MODE=agent`)** : collecte CPU, RAM, disque, uptime, températures CPU/NVMe (avec repli `thermal_zone0` pour Raspberry Pi) et état Docker optionnel, poussés vers `POST /api/agent/push` sans ouvrir de port entrant.
* **Sonde `agent`** : vérification du battement de cœur (`delai_expiration`) et des seuils CPU %, RAM %, Disque %, Température CPU °C et NVMe °C, authentifiée par jeton Bearer en temps constant (`SHA-256`).
* **Générateur de déploiement dans `/admin`** : génération aléatoire du secret et modale **Déployer** avec onglets **Docker Compose**, **Service `systemd`** (`amd64`/`arm64`) et **Docker Run**.
* **Binaires statiques en GitHub Release** : publication automatique de `loupe-linux-amd64`, `loupe-linux-arm64` et `checksums.txt` sur chaque tag `v*.*.*`.
* **Tests unitaires agent** (`TestAgentPushAuthIsolationEtSeuils`) couvrant l'authentification, le blocage `404` sur `LOUPE_STATUT_HOST`, les seuils et l'expiration.

## [0.5.1] - 2026-12-04

### Ajouté
* **Domaine dédié page publique (`LOUPE_STATUT_HOST`)** : sert directement la page `/statut` à la racine `/` pour le(s) domaine(s) configuré(s) et renvoie strictement `404` sur `/admin`, `/api/etat`, `/api/flux`, `/api/sonde` et les scripts internes, avec protection anti-contournement `X-Forwarded-Host`.
* **Personnalisation complète de `/statut`** : activation/désactivation dans `/admin` de chaque bloc affiché (bandeau global, maintenance, sections par groupe ou liste plate, disponibilité %, barres d'historique, latence ms, sélecteur de thème et compteurs).
* **Bascule rapide Public / Privé** : bouton en un clic par sonde et **Tout sur /statut / Masquer /statut** par groupe dans `/admin`.
* **Test unitaire d'isolation domaine dédié** (`TestHoteStatutDedieIsolation`).

## [0.5.0] - 2026-12-04

### Ajouté
* **Page de statut publique (`/statut`)** : vue lecture seule partageable (`/statut`, `/api/statut`, `/api/statut/flux` en SSE), sans lien `/admin` ni fuite d'adresses internes, avec filtrage automatique (seules les sondes web publiques sont exposées par défaut) et contrôle individuel (`publique: true/false`) dans `/admin`.
* **Fenêtres de maintenance** : mise en silence automatique des alertes sur des créneaux planifiés (`jours`, `debut`, `fin` avec gestion du passage à minuit et ciblage optionnel par groupe) ainsi qu'un bouton rapide **Mode Maintenance** (manuel ou minuté) dans `/admin` avec bandeau dédié sur `/` et `/statut`.
* **Durcissement HTTP & fuseaux embarqués** : en-têtes `Content-Security-Policy`, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Permissions-Policy`, et inclusion de `time/tzdata` dans le binaire statique.
* **Tests unitaires automatisés (`go test ./...`)** :
  * **Sécurité** : vérification des en-têtes HTTP, blocage `401` hors session, protection anti-brute-force (`429`), cookies `HttpOnly`/`SameSite=Lax`, préservation des variables `${...}` et absence de fuite interne sur `/api/statut`.
  * **Green IT** : contrôle du budget poids de tous les assets embarqués (`< 150 Ko`), plafond `5 Ko` par SVG et zéro requête vers des CDN ou trackers tiers.
  * **Accessibilité (RGAA / WCAG 2.1 AA)** : vérification des landmarks (`header`, `main`, `footer`), `lang="fr"`, lien d'évitement (`skip-link`), attributs ARIA sur boutons/SVG et calcul du ratio de contraste (`>= 4,5:1`) sur les trois thèmes (`BoWiz`, `Sombre`, `Clair`).
* **CI/CD** : exécution obligatoire de la suite de tests Go sur `main` et avant chaque publication d'image multi-architecture sur GHCR.
* **Changelog** : création de `CHANGELOG.md` retraçant l'ensemble des versions.

### Modifié
* Ajustement des contrastes de texte secondaire et d'accent sur les thèmes `BoWiz`, `Sombre` et `Clair` pour garantir la conformité WCAG 2.1 AA.

## [0.4.1] - 2026-12-04

### Ajouté
* Logo vectoriel **Loupe** (`frontend/logo.svg`) et favicon (`frontend/favicon.svg`) aux couleurs **BoWiz** (`#0d2f43` / `#35c47c`), avec déclinaison adaptative selon le thème actif dans les en-têtes et le `README.md`.

### Modifié
* Recalibrage complet de la palette du thème **BoWiz** sur les teintes bleu pétrole et vert émeraude.

## [0.4.0] - 2026-12-04

### Ajouté
* **Sonde native `pangolin`** : vérification en parallèle de l'URL publique (HTTPS, expiration TLS, tolérance des redirections SSO `302`/`401`/`403`) et de la cible interne (HTTP/HTTPS avec certificats auto-signés tolérés ou TCP).
* **Importeur `blueprints.yaml`** dans `/admin` (`POST /api/admin/pangolin/parse`) : chargement fichier ou copier-coller, filtrage par site Pangolin, sélection des ressources et dédoublonnage automatique.
* Documentation de la commande d'extraction Pangolin dans `README.md`.

## [0.3.3] - 2026-12-04

### Corrigé
* Suppression de l'ascenseur vertical parasite à droite de la barre d'onglets (déplacement de la marge négative sur `.browser-tabs` avec `overflow-y: hidden`).

### Documentation
* Mise à jour complète de `README.md`, `.env.example` et `config/loupe.example.yml`.

## [0.3.2] - 2026-12-04

### Ajouté
* **Onglets de groupes façon navigateur** sur `/` avec badges d'état colorés (vert, orange, rouge, gris si vide) et onglet global **Tous**.
* **Test immédiat d'une sonde** (`POST /api/admin/tester`) depuis la liste et la modale d'édition avant sauvegarde.
* **Export / Import YAML complet** (`GET` / `POST /api/admin/config/yaml`) avec validation avant écriture atomique.

## [0.3.1] - 2026-12-04

### Ajouté
* **Page d'administration sécurisée (`/admin`)** : authentification par session `HttpOnly` (`LOUPE_ADMIN_USER` / `LOUPE_ADMIN_PASS`), protection anti-brute-force (5 tentatives / 5 min) et préservation des variables `${...}` issues de `.env`.
* **Éditeur complet & import en masse** : ajout manuel des sondes et import par fichier `.txt`/`.csv` ou copier-coller avec détection automatique (URL, IP, `hôte:port`, domaine).
* **Système de thèmes** : **BoWiz** (actif par défaut), **Sombre** et **Clair**.

## [0.3.0] - 2026-12-04

### Ajouté
* **Vue détaillée au clic sur une sonde** (`GET /api/sonde?id=...&heures=24`) : tiroir latéral affichant la disponibilité, les latences (moyenne, P95, min, max), le journal des transitions et un graphique SVG interactif natif (fenêtres 6 h, 24 h et 7 j).

## [0.2.3] - 2026-12-04

### Ajouté
* **Sonde `temperature`** : lecture directe des températures matérielles CPU (`coretemp`, `k10temp`, `zenpower`, `cpu_thermal`) et disques NVMe via `/sys/class/hwmon` (montage `/sys:/host/sys:ro`, sans privilèges `root`).

## [0.2.2] - 2026-12-04

### Ajouté
* **Sonde `systeme`** : collecte des métriques hôte (CPU, RAM, espace disque et uptime) via `/proc` et `Statfs` (`/proc:/host/proc:ro` et `/:/host/rootfs:ro`) avec seuils configurables.

## [0.2.1] - 2026-12-04

### Ajouté
* **Sonde `ping`** : ICMP non privilégié (`udp4`) sans `root` ni `CAP_NET_RAW`.
* **Sonde `tls`** : vérification dédiée de validité de certificat sur n'importe quel port TLS (443, 465, 853, 993…).
* **Sonde `docker_conteneur`** : suivi individuel d'un conteneur (état, `HEALTHCHECK`, uptime réel, compteur de redémarrages) et liste d'exclusion `ignorer:` sur la sonde `docker` globale.

## [0.2.0] - 2026-12-04

### Ajouté
* **Rechargement à chaud** de `config/loupe.yml` par détection d'empreinte SHA-256 (toutes les 3 s) et signal `SIGHUP`, avec tolérance aux erreurs YAML.
* Passage au montage du répertoire `./config:/app/config` dans `docker-compose.yml` pour éviter les blocages d'*inode* à l'édition.

## [0.1.0] - 2026-12-03

### Ajouté
* Socle initial de **Loupe** : binaire statique Go (`CGO_ENABLED=0`), stockage SQLite en mode WAL (rétention 7 jours), diffusion temps réel Server-Sent Events (`/api/flux`) et interface web embarquée en français.
* Sondes initiales : `http` (avec contrôle TLS), `tcp`, `dns`, `adguard` et `docker`.
* Alertes par webhooks (Mattermost, Discord, ntfy, webhook JSON générique) avec confirmation sur échecs consécutifs.
* Workflow GitHub Actions de compilation et publication multi-architecture (`linux/amd64`, `linux/arm64`) sur GHCR (`v0.1.1` / `v0.1.2`).
