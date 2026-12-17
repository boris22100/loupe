# Politique de sécurité — Loupe

## Versions maintenues

| Version | Prise en charge des correctifs de sécurité |
| :--- | :--- |
| `1.x` | Oui (branche stable active) |
| `< 1.0.0` | Non |

## Signaler une vulnérabilité

Ne publie pas de faille de sécurité dans une Issue publique. Utilise l'onglet **Security → Advisories → Report a vulnerability** du dépôt GitHub. Un accusé de réception et un correctif prioritaire sont publiés dès reproduction.

## Architecture et durcissement intégrés

- **Image Docker minimale (`FROM scratch`)** : binaire Go statique (`CGO_ENABLED=0`) accompagné uniquement de `/etc/ssl/certs/ca-certificates.crt`. Aucun shell, aucun gestionnaire de paquets, aucune bibliothèque OS tierce.
- **Exécution non privilégiée** : le conteneur tourne sous l'UID/GID `1000:1000`. Les volumes hôtes des agents (`/proc`, `/sys`, `/`) sont montés exclusivement en lecture seule (`:ro`).
- **CI bloquante** : chaque push sur `main` et chaque tag `v*.*.*` exécute `go vet`, `staticcheck`, `go test -race` (seuil minimal de couverture `55 %`), `govulncheck`, `sha256sum` (`checksums.txt` sur les releases) et un scan `aquasec/trivy` bloquant sur `HIGH`/`CRITICAL`.
- **En-têtes HTTP stricts** : `Content-Security-Policy` (zéro script/style externe), `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
- **Tableau de bord et API privés par défaut (1.1.0)** : `general.acces_prive` vaut `true` par défaut ; `/`, `/api/etat`, `/api/sonde/*` et `/api/flux` exigent une session admin sauf opt-out explicite (`acces_prive: false`). Le démarrage est refusé en mode privé sans `LOUPE_ADMIN_PASS`.
- **Protection CSRF sur toutes les mutations (1.1.0)** : routes mutatives protégées par `Sec-Fetch-Site` (refus `403` si `cross-site`), vérification `Origin` face à l'hôte servi (`X-Forwarded-Host` honoré uniquement avec `LOUPE_TRUST_PROXY`) et exigence `Content-Type: application/json` sur les endpoints JSON mutatifs. Cookie de session en `SameSite=Strict`.
- **Expansion `${VAR}` restreinte (1.1.0)** : `LOUPE_ADMIN_PASS`, `LOUPE_ADMIN_USER`, `LOUPE_TRUST_PROXY`, `LOUPE_STATUT_HOST`, `AGENT_SECRET` et `AGENT_ID` ne sont jamais résolus dans le YAML ; ils restent littéraux pour empêcher toute fuite de secret via la configuration ou `/api/statut`.
- **Administration protégée (`/admin`)** : désactivée par défaut si `LOUPE_ADMIN_PASS` est vide, sessions `HttpOnly`, protection anti-brute-force (contrôle et comptage dans la même section critique, IP extraite de la droite de `X-Forwarded-For` hors proxys de confiance, entrées bloquées jamais évincées), préservation des secrets `${VAR}` lors des sauvegardes, acquittement d'incidents authentifié (`POST`/`DELETE /api/incidents/{id}/ack`) et export `GET /api/admin/backup` avec `Cache-Control: no-store`.
- **Plafonds HTTP (1.1.0)** : `ReadTimeout: 30s` sur le serveur et `http.MaxBytesReader` sur toutes les routes lisant un corps (réponse `413` au-delà du plafond).
- **Migrations SQLite atomiques (`schema_version`)** : refus explicite de démarrage en cas de downgrade vers un binaire antérieur à la version du schéma en base.
- **Isolation de la page publique (`LOUPE_STATUT_HOST`)** : sur le domaine dédié, Loupe sert uniquement `/statut` et renvoie strictement `404` sur `/admin`, `/api/etat`, `/api/flux`, `/api/agent/push` et tous les scripts internes, avec protection contre l'usurpation `X-Forwarded-Host`.
- **Agents Push signés (HMAC-SHA256 uniquement)** : aucun port entrant requis sur les nœuds surveillés. Chaque agent signe `POST /api/agent/push` via `X-Agent-Id`, `X-Agent-Timestamp` et `X-Agent-Signature` (HMAC-SHA256 comparé en temps constant avec `hmac.Equal`, fenêtre anti-rejeu ±5 min). Le mode `Bearer` (`0.7.x`) est définitivement supprimé.

### Modèle de menace des agents Push

Chaque requête `POST /api/agent/push` signée en HMAC-SHA256 inclut un horodatage Unix (`X-Agent-Timestamp`) vérifié dans une fenêtre anti-rejeu de **±5 minutes**. En cas de coupure réseau, le tampon local (`AGENT_BUFFER_MAX`) rejoue les rapports en recalculant une signature HMAC fraîche à l'envoi afin de préserver cette fenêtre.

L'impact d'un rejeu dans la fenêtre reste limité : le push d'un agent est idempotent et le chiffrement TLS du reverse proxy protège les en-têtes et le corps contre l'interception passive. En complément, `/api/agent/push` applique une protection anti-brute-force : le contrôle de signature **précède** tout blocage — une requête authentifiée valide n'est jamais rejetée en `429`, même si l'adresse IP source a été bloquée par des échecs anonymes — et les échecs sont comptés par `X-Agent-Id` authentifié (`429 Too Many Requests` après 10 échecs consécutifs).

### Chaîne logicielle : SBOM SPDX & signature Cosign

Chaque image publiée sur GHCR est accompagnée :
- d'un **SBOM SPDX** généré par `syft` (`loupe-image.spdx.json`, attaché à la GitHub Release et attesté sur le registre),
- d'une **signature Cosign keyless** (Sigstore / OIDC GitHub Actions) liée au digest OCI.

```bash
# Vérifier la signature de l'image GHCR
cosign verify \
  --certificate-identity-regexp '^https://github\.com/boris22100/loupe/.github/workflows/docker-publish\.yml@' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  ghcr.io/boris22100/loupe:latest

# Vérifier l'attestation SBOM SPDX
cosign verify-attestation --type spdxjson \
  --certificate-identity-regexp '^https://github\.com/boris22100/loupe/.github/workflows/docker-publish\.yml@' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  ghcr.io/boris22100/loupe:latest
```

> **Sécurité socket Docker** : monter `/var/run/docker.sock` (même en `:ro` ou avec `group_add`) donne un accès équivalent à `root` sur le démon hôte. Privilégiez un proxy de socket filtrant en lecture seule sur `/containers/json` ou un démon Docker rootless.
