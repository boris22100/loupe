<p align="center">
  <img src="frontend/favicon.svg" width="84" alt="Logo Loupe">
</p>

# Loupe

Tableau de bord d'observabilité léger, auto-hébergé et en français. Compilé en un unique binaire statique Go (interface embarquée, SQLite en mode WAL, flux temps réel SSE), sans base externe ni dépendance lourde.

## Fonctionnalités

* **12 types de sondes natives** : **Pangolin** (double vérification externe + cible interne), HTTP/HTTPS (avec contrôle TLS), TCP, Ping ICMP sans privilèges `root`, certificat TLS seul, DNS, API AdGuard Home, Docker global et par conteneur, métriques système hôte (CPU, RAM, disque, uptime), températures matérielles (CPU, NVMe) et **Agent Push** multi-nœuds.
* **Import Blueprint Pangolin** : extraction directe depuis `blueprints.yaml` dans `/admin`, filtrage par site Pangolin, gestion du SSO, tolérance TLS auto-signé en interne et dédoublonnage automatique.
* **Temps réel, historique & incidents** : diffusion via Server-Sent Events (`/api/flux`), stockage SQLite WAL avec rétention configurable (`general.retention_jours`, 30 j par défaut, 1..365 j), haute résolution sur 7 j puis agrégation horaire automatique (`min`/`moy`/`max`), tiroir détaillé au clic et panneau dépliable **Journal des incidents** (`GET /api/incidents`).
* **Onglets de groupes** : navigation par onglets accessible (ARIA + clavier) avec badges d'état et vue globale **Tous**.
* **Administration sécurisée (`/admin`)** : authentification par session `HttpOnly` anti-brute-force, ajout/édition, test immédiat avant sauvegarde, import en masse, réglage de la rétention (`1..365` j), export/import YAML et bouton **Sauvegarde** `.tar.gz` (`GET /api/admin/backup` : `loupe.yml` + snapshot SQLite via `VACUUM INTO`).
* **Rechargement à chaud** : toute modification de `config/loupe.yml` est appliquée automatiquement sous 3 secondes (empreinte SHA-256 ou `SIGHUP`) sans redémarrer le conteneur.
* **Thèmes & Alertes** : thèmes **BoWiz** (défaut), **Sombre** et **Clair** ; webhooks natifs Mattermost, Discord, ntfy et JSON générique avec confirmation sur *N* échecs et notification de rétablissement.

---

## Démarrage rapide (Docker Compose)

1. **Préparer les fichiers et permissions (`UID 1000`) :**

```bash
cp .env.example .env
cp config/loupe.example.yml config/loupe.yml
mkdir -p data
sudo chown -R 1000:1000 data config
```

2. **Adapter le GID Docker** (si tu utilises les sondes `docker` ou `docker_conteneur`) : récupère `getent group docker | cut -d: -f3` et renseigne-le dans `group_add:`.

3. **Lancer le conteneur :**

```bash
docker compose pull && docker compose up -d
```

Exemple minimal de `docker-compose.yml` (`linux/amd64`, `linux/arm64`) :

```yaml
services:
  loupe:
    image: ghcr.io/boris22100/loupe:latest
    container_name: loupe
    restart: unless-stopped
    env_file:
      - .env
    ports:
      - "127.0.0.1:8070:8080"
    extra_hosts:
      - "host.docker.internal:host-gateway"
    group_add:
      - "999" # Remplacer par le GID réel du groupe docker sur l'hôte
    volumes:
      - ./config:/app/config          # Passer en :ro si /admin est désactivé
      - ./data:/app/data
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - /proc:/host/proc:ro           # Requis pour la sonde systeme
      - /:/host/rootfs:ro             # Requis pour la sonde systeme
      - /sys:/host/sys:ro             # Requis pour la sonde temperature
```

---

## Intégration Pangolin (`blueprints.yaml`)

Loupe peut importer tes ressources **Pangolin** pour contrôler simultanément leur disponibilité publique (`https://domaine` + TLS) et la santé de leur cible interne.

1. **Exporter le blueprint :** `docker exec pangolin pangctl export-blueprints > blueprints.yaml`
2. **Importer dans `/admin` → Import Blueprint Pangolin** : charger ou coller le YAML, filtrer par site si besoin, puis **Importer la sélection** et **Enregistrer et appliquer**.
3. **Comportement** : tolère les redirections `302`/`401`/`403` si `sso_actif: true`, accepte les certificats auto-signés en interne (`cible_interne`) avec en-tête `Host`, et dédoublonne automatiquement lors des réimports.

---

## Variables d'environnement (`.env`)

| Variable | Défaut | Obligatoire | Rôle |
| :--- | :--- | :--- | :--- |
| `LOUPE_ADMIN_USER` | `admin` | Non | Identifiant de connexion à `/admin`. |
| `LOUPE_ADMIN_PASS` | *(vide)* | Pour `/admin` | Mot de passe de `/admin`. Si vide, `/admin` reste désactivé. |
| `LOUPE_CONFIG` | `config/loupe.yml` | Non | Chemin du fichier YAML de configuration dans le conteneur. |
| `LOUPE_DB` | `data/loupe.db` | Non | Chemin de la base SQLite. |
| `LOUPE_ADDR` | `:8080` | Non | Adresse et port d'écoute HTTP du conteneur. |
| `LOUPE_STATUT_HOST` | *(vide)* | Non | Domaine(s) dédié(s) (séparés par virgule) servant `/statut` sur `/` et renvoyant `404` sur `/admin` et les API internes. |
| `LOUPE_TRUST_PROXY` | *(vide)* | Non | Activer uniquement derrière un reverse proxy de confiance : les en-têtes `X-Forwarded-For` (dernier IP de droite hors proxy) et `X-Forwarded-Host` sont alors honorés. |

### Accès privé par défaut ( rupture depuis la 1.1.0 )

Depuis la **1.1.0**, le tableau de bord `/` et les API de lecture (`/api/etat`, `/api/sonde/*`, `/api/flux`) sont **protégés par authentification admin par défaut** (`general.acces_prive: true` implicite). Pour exposer un tableau de bord public sans authentification (ancien comportement), ajoutez explicitement dans `config/loupe.yml` :

```yaml
general:
  acces_prive: false
```

Le démarrage est refusé si le mode privé est actif sans `LOUPE_ADMIN_PASS` : un mot de passe admin (12 caractères minimum) est donc requis par défaut.

Toute variable `${MA_VARIABLE}` dans `config/loupe.yml` (ex. `${LOUPE_WEBHOOK_URL}`, `${ADGUARD_USER}`, `${ADGUARD_PASS}`) est résolue au chargement et préservée sous forme `${...}` lors des sauvegardes `/admin`. Les variables sensibles `LOUPE_ADMIN_PASS`, `LOUPE_ADMIN_USER`, `LOUPE_TRUST_PROXY`, `LOUPE_STATUT_HOST`, `AGENT_SECRET` et `AGENT_ID` ne sont **jamais** résolues dans le YAML (elles restent littérales) afin d'éviter toute fuite de secret via la configuration. Modifier `.env` nécessite un `docker compose up -d --force-recreate`.

---

## Types de sondes disponibles

| Type | Paramètres principaux | Seuils / Comportement |
| :--- | :--- | :--- |
| `pangolin` | `url`, `cible_interne`, `verifier_tls`, `sso_actif`, `site_pangolin` | Vérifie en parallèle l'URL externe (TLS + SSO) et la cible interne (HTTP/HTTPS auto-signé ou TCP). |
| `http` | `url`, `code_attendu` (`200`), `verifier_tls` (`bool`) | Dégradé si le certificat TLS expire dans ≤ 14 j. |
| `tcp` | `cible` (`hote:port`) | Vérifie l'ouverture de la socket TCP. |
| `ping` | `cible` (IP ou hôte) | ICMP non privilégié (`udp4`), sans `root` ni `CAP_NET_RAW`. |
| `tls` | `cible` (`hote:port`), `nom_serveur` (SNI), `jours_alerte` (`14`), `jours_critique` (`3`) | Contrôle la validité du certificat sur tout port TLS (443, 465, 853, 993…). |
| `smtp`, `smtps`, `imap`, `imaps` | `cible` (`hote:port`), `starttls` (`bool`) | Vérifie la bannière (`220` / `* OK`), négocie `STARTTLS` (auto sur port `587`) et contrôle l'expiration du certificat TLS. |
| `dns` | `serveur` (IP ou `IP:port`), `domaine` | Résolution DNS directe contre le résolveur ciblé. |
| `adguard` | `url`, `utilisateur`, `mot_de_passe` | Interroge `/control/stats` (requêtes, latence moyenne, % bloqués). |
| `docker` | `socket`, `ignorer` (liste de noms) | Compte les conteneurs `running` vs total (dégradé si écart). |
| `docker_conteneur` | `conteneur`, `socket` | État, `HEALTHCHECK`, uptime réel et nombre de redémarrages d'un conteneur précis. |
| `systeme` | `seuil_cpu` (`90`), `seuil_ram` (`90`), `seuil_disque` (`85`), `chemin_disque`, `chemin_proc` | Dégradé au-dessus des seuils, erreur à ≥ 95 % disque. |
| `agent` | `agent_id`, `agent_secret`, `delai_expiration` (`90` s), seuils CPU/RAM/Disque/Temp | Reçoit en Push HTTPS (`POST /api/agent/push`, signé HMAC-SHA256) les métriques système, températures, Docker et processus (`/proc/<pid>/comm`) d'un nœud distant. |
| `temperature` | `seuil_cpu` (`80`), `seuil_nvme` (`65`), `chemin_sys` | Lit `/sys/class/hwmon` (`coretemp`, `k10temp`, `nvme`…). Erreur à `+10 °C` au-dessus du seuil. |

---

## Exposition derrière un reverse proxy (SSE)

Les flux temps réel (`/api/flux` et `/api/statut/flux`) reposent sur **Server-Sent Events** : désactive la mise en tampon et la compression sur ces routes.

### Traefik (`dynamic_config.yml`)

```yaml
http:
  services:
    loupe-svc:
      loadBalancer:
        responseForwarding:
          flushInterval: "-1"
        servers:
          - url: "http://loupe:8080"
```

### Nginx

```nginx
location ~ ^/api/(statut/)?flux$ {
    proxy_pass http://127.0.0.1:8070;
    proxy_http_version 1.1;
    proxy_set_header Connection "";
    proxy_set_header Host $host;
    proxy_buffering off;
    proxy_cache off;
    proxy_read_timeout 3600s;
}
```

---

## Surveillance multi-nœuds (Mode Agent Push)

Loupe embarque un mode agent (`--agent` ou `LOUPE_MODE=agent`) sur le même binaire et la même image Docker. L'agent n'établit que des connexions sortantes vers `POST /api/agent/push` (aucun port entrant à ouvrir).

1. Dans `/admin`, ajoute une sonde **Agent distant (Push)**, génère son `AGENT_SECRET` et clique sur **Enregistrer et appliquer**.
2. Clique sur **Déployer** pour copier le bloc **Docker Compose**, **Service `systemd`** (`amd64` / `arm64`) ou **Docker Run** pré-rempli.
3. Si Loupe est protégé par le SSO Pangolin, ajoute une règle `allow` sur `/api/agent/push` (chaque agent signe ses requêtes en **HMAC-SHA256** avec fenêtre anti-rejeu ±5 min ; authentification HMAC-SHA256 obligatoire).
4. **Résilience & processus :** en cas de coupure réseau, l'agent tamponne les rapports en FIFO (`AGENT_BUFFER_MAX`, défaut `60`) et les rejoue avec une signature HMAC fraîche à la reconnexion. Définis `AGENT_PROCESSUS=stalwart-mail,nginx` pour alerter en erreur si un processus Linux attendu disparaît.

### Mise à jour des agents

* **Docker Compose :** `docker compose pull && docker compose up -d && docker image prune -f`
* **Linux `systemd` (`amd64` / `arm64`) :**
  ```bash
  ARCH=$(case "$(uname -m)" in x86_64) echo amd64;; aarch64|arm64) echo arm64;; *) exit 1;; esac) &&   curl -fsSL "https://github.com/boris22100/loupe/releases/latest/download/loupe-linux-${ARCH}" -o /tmp/loupe-new &&   chmod +x /tmp/loupe-new && sudo mv /tmp/loupe-new /usr/local/bin/loupe && sudo systemctl restart loupe-agent
  ```

---

## Page de statut publique (`/statut`) & Maintenance

* **Page publique (`/statut`) :** lecture seule, sans lien vers `/admin`, filtrant automatiquement les cibles internes (`cible_interne`, IP privées, sondes système/température/Docker).
* **Domaine dédié (`LOUPE_STATUT_HOST`) :** pointe `statut.example.org` vers `loupe:8080` (sans SSO) ; Loupe sert la page publique sur `/` et bloque `/admin` ainsi que les API internes en `404`.
* **Fenêtres de maintenance :** activables en un clic dans `/admin` ou planifiées (`maintenance.fenetres`). Les relevés continuent, les alertes sont mises en silence.

---

## Exploitation, Incidents & Sauvegarde

- **Vue *Tous* filtrable & tiroir 7 jours :** recherche instantanée par nom/détail/groupe, case **Masquer les OK**, tri **Anomalies en tête** et historique des incidents sur 7 jours dans le tiroir détaillé de chaque sonde (`GET /api/incidents?sonde_id=...&jours=7`).
- **Acquittement d'incidents :** les administrateurs connectés peuvent acquitter/désacquitter un incident avec une note optionnelle directement depuis le journal (`POST` / `DELETE /api/incidents/{id}/ack`).
- **Migrations SQLite atomiques (`schema_version`) :** montée de version automatique et sans perte au démarrage, avec refus explicite de démarrage en cas de downgrade vers un binaire plus ancien.
- **Sauvegarde à chaud :** `GET /api/admin/backup` (authentifié admin) génère une archive `.tar.gz` contenant la configuration YAML et un snapshot cohérent de la base SQLite.

### Restauration depuis une archive `loupe-backup-*.tar.gz`

1. **Arrêter l'instance** avant toute écriture sur la base SQLite :
   ```bash
   docker compose down
   ```
2. **Extraire l'archive** dans un dossier temporaire et vérifier son contenu (`loupe.yml` + `loupe.db`) :
   ```bash
   mkdir -p /tmp/loupe-restore && tar -xzf loupe-backup-*.tar.gz -C /tmp/loupe-restore
   ```
3. **Remplacer les fichiers et purger les journaux WAL résiduels** (indispensable pour éviter une corruption SQLite) :
   ```bash
   cp /tmp/loupe-restore/loupe.yml config/loupe.yml
   rm -f data/loupe.db-wal data/loupe.db-shm
   cp /tmp/loupe-restore/loupe.db data/loupe.db
   ```
4. **Rétablir les droits UID/GID `1000:1000`** (conteneur non privilégié) :
   ```bash
   sudo chown 1000:1000 config/loupe.yml data/loupe.db
   chmod 600 config/loupe.yml data/loupe.db
   ```
5. **Redémarrer et contrôler les logs** (`schema_version` vérifiée automatiquement, refus de démarrage si le binaire est plus ancien que la base) :
   ```bash
   docker compose up -d && docker compose logs -n 30 loupe
   curl -fsS http://127.0.0.1:8080/sante
   ```

---

## Périmètre 1.0 (choix assumés)

Loupe assume une conception minimaliste et focalisée sur l'auto-hébergement :
- **Langue unique** : interface, messages et documentation en français.
- **3 thèmes intégrés** (`BoWiz`, `Sombre`, `Clair`) vérifiés WCAG 2.1 AA, sans moteur de thèmes externes.
- **SQLite embarqué uniquement** : pas d'export Prometheus (`/metrics`) ni de base TSDB externe ; rétention glissante configurable.
- **Administration mono-utilisateur** (`LOUPE_ADMIN_USER` / `LOUPE_ADMIN_PASS`) : la gestion multi-utilisateurs ou OIDC/SSO est déléguée au reverse proxy amont (Pangolin, Traefik, Authelia…).
- **Sobriété stricte** : budget frontend `< 150 Ko` brut (`< 50 Ko` gzip) et zéro ressource externe.

---

## Tests & Documentation

```bash
go test -race -v -count=1 ./...
```

* **Politique de sécurité** : [SECURITY.md](SECURITY.md)
* **Accessibilité WCAG 2.1 AA & Green IT** : [ACCESSIBILITY.md](ACCESSIBILITY.md)
* **Historique des versions** : [CHANGELOG.md](CHANGELOG.md)
* **Wiki & guides pas à pas** : [Wiki du projet](https://github.com/boris22100/loupe/wiki)

> **Sécurité socket Docker** : monter `/var/run/docker.sock` (même en `:ro` ou avec `group_add`) donne un accès équivalent à `root` sur le démon hôte. Privilégiez un proxy de socket filtrant en lecture seule sur `/containers/json` ou un démon Docker rootless.
