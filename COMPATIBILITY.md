# Contrat de compatibilité — Loupe (`1.x`)

À compter de la `v1.0.0`, Loupe suit strictement le **Semantic Versioning (SemVer)**. Toute évolution incompatible sur les interfaces listées ci-dessous impose une version majeure (`2.0.0`) et est annoncée au moins **une version mineure à l'avance** dans `CHANGELOG.md`.

*(La suppression du fallback `Bearer` des agents `0.7.x` en `v0.9.4` constitue le dernier changement cassant avant le gel `1.0`.)*

## 1. Configuration (`config/loupe.yml`)

- Sections racines stables : `general`, `groupes`, `sondes`, `alertes`, `maintenance`, `statut_public`.
- Types de sondes stables : `http`, `https`, `tcp`, `ping`, `icmp`, `tls`, `dns`, `adguard`, `docker`, `docker_conteneur`, `conteneur`, `systeme`, `hote`, `temperature`, `temperatures`, `materiel`, `pangolin`, `agent`, `smtp`, `smtps`, `imap`, `imaps`.
- Substitution `${VARIABLE}` préservée lors des sauvegardes depuis `/admin`.
- Les clés inconnues ajoutées par l'utilisateur ne sont pas garanties conservées après une édition via `/admin` ; les clés documentées restent rétrocompatibles en `1.x`.

## 2. Variables d'environnement (`.env`)

### Mode serveur
| Variable | Rôle |
| :--- | :--- |
| `LOUPE_MODE` | `serveur` (défaut) ou `agent` |
| `LOUPE_CONFIG` | Chemin du fichier YAML (`config/loupe.yml`) |
| `LOUPE_DB` | Chemin de la base SQLite (`data/loupe.db`) |
| `LOUPE_ADDR` | Adresse d'écoute HTTP (`:8080`) |
| `LOUPE_ADMIN_USER` / `LOUPE_ADMIN_PASS` | Identifiants `/admin` (désactivé si mot de passe vide) |
| `LOUPE_STATUT_HOST` | Domaine(s) dédiés servant exclusivement `/statut` |
| `LOUPE_TRUST_PROXY` | Active la lecture de `X-Forwarded-*` derrière un proxy de confiance |

### Mode agent (`--agent` ou `LOUPE_MODE=agent`)
| Variable | Rôle |
| :--- | :--- |
| `LOUPE_ENDPOINT` | URL racine du serveur Loupe |
| `AGENT_ID` / `AGENT_SECRET` | Identifiant unique et secret HMAC partagé |
| `AGENT_INTERVAL` | Intervalle de push (défaut `30s`, minimum `10s`) |
| `AGENT_HOSTNAME` | Nom d'hôte remonté (optionnel) |
| `AGENT_PROC` / `AGENT_SYS` / `AGENT_ROOTFS` / `AGENT_DOCKER_SOCK` | Chemins hôtes montés en `:ro` |
| `AGENT_PROCESSUS` | Liste de processus `/proc/<pid>/comm` séparés par virgules |
| `AGENT_BUFFER_MAX` | Taille FIFO du tampon local en cas de coupure (défaut `60`) |

## 3. Contrats HTTP (`/api/*` & `/sante`)

En `1.x`, les routes existantes conservent leur méthode, leur code de statut nominal et leurs clés JSON documentées (de nouvelles clés optionnelles peuvent être ajoutées sans casser les clients existants).

- **Lecture & temps réel** : `GET /sante` (`200 ok`), `GET /api/etat`, `GET /api/sonde`, `GET /api/flux` (SSE), `GET /api/incidents`, `GET /api/statut`, `GET /api/statut/flux` (SSE).
- **Authentification** : `GET /api/auth/moi`, `POST /api/auth/login`, `POST /api/auth/logout`.
- **Administration (session `HttpOnly`)** : `GET /api/admin/agents`, `GET`/`PUT /api/admin/config`, `GET`/`PUT /api/admin/config/yaml`, `POST /api/admin/maintenance`, `POST /api/admin/tester`, `POST /api/admin/pangolin/parse`, `POST`/`DELETE /api/incidents/{id}/ack`, `GET /api/admin/backup`.

## 4. Protocole Agent Push (`POST /api/agent/push`)

- En-têtes obligatoires :
  - `X-Agent-Id` : identifiant configuré côté serveur
  - `X-Agent-Timestamp` : horodatage Unix en secondes (fenêtre anti-rejeu `±5 min`)
  - `X-Agent-Signature` : `hex(HMAC-SHA256(AGENT_SECRET, "<tsUnix>.<body>"))`
- Corps JSON : sérialisation de `RapportAgent` (taille plafonnée à `32 Ko`).

## 5. Archive de sauvegarde (`GET /api/admin/backup`)

- Format : `tar.gz` contenant à la racine `loupe.yml` et un snapshot cohérent `loupe.db`.
- Base SQLite versionnée via `schema_version` : montée de version atomique garantie en `1.x`, refus explicite de démarrage en cas de downgrade vers un binaire antérieur au schéma présent sur disque.
