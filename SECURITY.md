# Politique de sécurité — Loupe

## Versions maintenues

| Version | Prise en charge des correctifs de sécurité |
| :--- | :--- |
| `0.6.x` | Oui (branche active) |
| `< 0.6.0` | Non |

## Signaler une vulnérabilité

Ne publie pas de faille de sécurité dans une Issue publique. Utilise l'onglet **Security → Advisories → Report a vulnerability** du dépôt GitHub. Un accusé de réception et un correctif prioritaire sont publiés dès reproduction.

## Architecture et durcissement intégrés

* **Image Docker minimale (`FROM scratch`)** : binaire Go statique (`CGO_ENABLED=0`) accompagné uniquement de `/etc/ssl/certs/ca-certificates.crt`. Aucun shell, aucun gestionnaire de paquets, aucune bibliothèque OS tierce.
* **Exécution non privilégiée** : le conteneur tourne sous l'UID/GID `1000:1000`. Les volumes hôtes des agents (`/proc`, `/sys`, `/`) sont montés exclusivement en lecture seule (`:ro`).
* **Scan Trivy bloquant en CI** : chaque push sur `main` et chaque tag `v*.*.*` subit un scan `aquasec/trivy` bloquant la publication GHCR en cas de vulnérabilité `HIGH` ou `CRITICAL` corrigée.
* **En-têtes HTTP stricts** : `Content-Security-Policy` (zéro script/style externe), `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
* **Administration protégée (`/admin`)** : désactivée par défaut si `LOUPE_ADMIN_PASS` est vide, protection anti-brute-force sur la connexion, préservation des secrets `${VAR}` lors des sauvegardes.
* **Isolation de la page publique (`LOUPE_STATUT_HOST`)** : sur le domaine dédié, Loupe sert uniquement `/statut` et renvoie strictement `404` sur `/admin`, `/api/etat`, `/api/flux`, `/api/agent/push` et tous les scripts internes, avec protection contre l'usurpation `X-Forwarded-Host`.
* **Agents Push authentifiés** : aucun port entrant requis sur les nœuds surveillés. Chaque agent s'authentifie sur `POST /api/agent/push` via `X-Agent-Id` et `Authorization: Bearer <AGENT_SECRET>` comparés en temps constant (`SHA-256` + `subtle.ConstantTimeCompare`).
