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
