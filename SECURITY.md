# Politique de sécurité — Loupe

## Versions maintenues

| Version | Prise en charge des correctifs de sécurité |
| :--- | :--- |
| `0.8.x` | Oui (branche active) |
| `< 0.8.0` | Non |

## Signaler une vulnérabilité

Ne publie pas de faille de sécurité dans une Issue publique. Utilise l'onglet **Security → Advisories → Report a vulnerability** du dépôt GitHub. Un accusé de réception et un correctif prioritaire sont publiés dès reproduction.

## Architecture et durcissement intégrés

* **Image Docker minimale (`FROM scratch`)** : binaire Go statique (`CGO_ENABLED=0`) accompagné uniquement de `/etc/ssl/certs/ca-certificates.crt`. Aucun shell, aucun gestionnaire de paquets, aucune bibliothèque OS tierce.
* **Exécution non privilégiée** : le conteneur tourne sous l'UID/GID `1000:1000`. Les volumes hôtes des agents (`/proc`, `/sys`, `/`) sont montés exclusivement en lecture seule (`:ro`).
* **CI bloquante** : chaque push sur `main` et chaque tag `v*.*.*` exécute `go vet`, `staticcheck`, `go test -race` (avec seuil minimal de couverture), `govulncheck` et un scan `aquasec/trivy` bloquant sur `HIGH`/`CRITICAL`.
* **En-têtes HTTP stricts** : `Content-Security-Policy` (zéro script/style externe), `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
* **Administration protégée (`/admin`)** : désactivée par défaut si `LOUPE_ADMIN_PASS` est vide, sessions `HttpOnly`, protection anti-brute-force, préservation des secrets `${VAR}` lors des sauvegardes et export `GET /api/admin/backup` authentifié avec `Cache-Control: no-store`.
* **Isolation de la page publique (`LOUPE_STATUT_HOST`)** : sur le domaine dédié, Loupe sert uniquement `/statut` et renvoie strictement `404` sur `/admin`, `/api/etat`, `/api/flux`, `/api/agent/push` et tous les scripts internes, avec protection contre l'usurpation `X-Forwarded-Host`.
* **Agents Push signés (HMAC-SHA256)** : aucun port entrant requis sur les nœuds surveillés. Chaque agent signe `POST /api/agent/push` via `X-Agent-Id`, `X-Agent-Timestamp` et `X-Agent-Signature` (HMAC-SHA256 comparé en temps constant avec `hmac.Equal`, fenêtre anti-rejeu ±5 min). L'authentification `Bearer` reste tolérée pour la rétrocompatibilité des agents `0.7.x`.

### Modèle de menace des agents Push

Chaque requête `POST /api/agent/push` signée en HMAC-SHA256 inclut un horodatage Unix (`X-Agent-Timestamp`) vérifié dans une fenêtre anti-rejeu de **±5 minutes**. Cette tolérance absorbe une éventuelle dérive d'horloge entre le serveur et les nœuds distants ; un rejeu reste théoriquement possible à l'intérieur de cette fenêtre si le trafic était intercepté.

L'impact d'un rejeu dans la fenêtre est toutefois limité : le push d'un agent est **idempotent** (il met simplement à jour le dernier instantané de métriques en mémoire pour cet `agent_id`, sans aucune action destructive ni modification de configuration), et le chiffrement TLS du reverse proxy protège les en-têtes et le corps contre l'interception passive.

Le mode d'authentification `Bearer` reste toléré uniquement pour assurer la rétrocompatibilité des agents `0.7.x`. Contrairement à HMAC-SHA256, un jeton `Bearer` seul authentifie le secret partagé mais **ne garantit ni l'intégrité du corps de la requête ni la protection anti-rejeu** : il est recommandé de migrer tous les agents vers `>= 0.8.0`. En complément, `/api/agent/push` applique une protection anti-brute-force par IP (blocage temporaire `429 Too Many Requests` après 10 échecs d'authentification consécutifs).

