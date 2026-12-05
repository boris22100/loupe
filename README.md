<p align="center">
  <img src="frontend/logo.svg" width="84" alt="Logo Loupe">
</p>

# Loupe

Tableau de bord d'observabilité léger, auto-hébergé et en français. Compilé en un unique binaire statique Go (interface embarquée, SQLite en mode WAL, flux temps réel SSE), sans base externe ni dépendance lourde.

## Fonctionnalités

* **11 types de sondes natives** : **Pangolin** (double vérification externe + cible interne), HTTP/HTTPS (avec contrôle TLS), TCP, Ping ICMP sans privilèges `root`, certificat TLS seul, DNS, API AdGuard Home, Docker global et par conteneur, métriques système hôte (CPU, RAM, disque, uptime) et températures matérielles (CPU, NVMe).
* **Import Blueprint Pangolin** : extraction directe depuis `blueprints.yaml` dans `/admin`, filtrage par site Pangolin, gestion du SSO, tolérance TLS auto-signé en interne et dédoublonnage automatique.
* **Temps réel & historique** : diffusion via Server-Sent Events (`/api/flux`), stockage SQLite WAL avec rétention glissante de 7 jours, tiroir détaillé au clic sur chaque sonde (disponibilité, latence moyenne/P95/min/max, graphique SVG interactif 6 h / 24 h / 7 j et journal des transitions).
* **Onglets de groupes** : navigation par onglets façon navigateur avec badges d'état (vert, orange, rouge, gris si vide) et vue globale **Tous**.
* **Administration sécurisée (`/admin`)** : authentification par session `HttpOnly` avec protection anti-brute-force, ajout/édition manuelle, test immédiat d'une sonde avant sauvegarde, import en masse (`.txt`/`.csv` ou copier-coller) et export/import YAML complet.
* **Rechargement à chaud** : toute modification de `config/loupe.yml` est appliquée automatiquement sous 3 secondes (empreinte SHA-256 ou signal `SIGHUP`) sans redémarrer le conteneur.
* **Thèmes** : **BoWiz** (par défaut), **Sombre** et **Clair**.
* **Alertes** : webhooks natifs Mattermost, Discord, ntfy et webhook JSON générique, avec confirmation sur *N* échecs consécutifs et notification de rétablissement.

---

## Démarrage rapide (Docker Compose)

1. **Préparer les fichiers de configuration :**

```bash
cp .env.example .env
cp config/loupe.example.yml config/loupe.yml
mkdir -p data
```

2. **Ajuster les permissions pour l'utilisateur du conteneur (`UID 1000`) :**

```bash
sudo chown -R 1000:1000 data config
```

3. **Adapter le GID Docker (si tu utilises les sondes `docker` ou `docker_conteneur`) :**

Récupère le GID du groupe `docker` sur l'hôte :

```bash
getent group docker | cut -d: -f3
```

Renseigne cette valeur dans `group_add:` de `docker-compose.yml`.

4. **Lancer le conteneur :**

```bash
docker compose pull && docker compose up -d
```

Exemple minimal de `docker-compose.yml` avec l'image GHCR multi-architecture (`linux/amd64`, `linux/arm64`) :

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

Loupe peut importer l'ensemble de tes ressources exposées par **Pangolin** afin de contrôler simultanément leur disponibilité publique (`https://domaine` + certificat TLS) et la santé de leur cible interne (conteneur Docker sur `proxy-net` ou IP:port LAN).

1. **Extraire le blueprint sur le serveur hébergeant Pangolin :**

```bash
docker exec pangolin pangctl export-blueprints > blueprints.yaml
```

*(Adapte `pangolin` si ton conteneur porte un autre nom.)*

2. **Importer dans Loupe (`/admin`) :**
   * Ouvre **Administration → Import Blueprint Pangolin (`blueprints.yaml`)**.
   * Charge le fichier `blueprints.yaml` (ou colle son contenu puis clique sur **Analyser le YAML**).
   * Filtre si besoin par **site Pangolin** (utile si ton blueprint couvre plusieurs serveurs : conserve la vérification interne pour les ressources locales sur le même réseau Docker que Loupe, et décoche *Vérifier aussi l'adresse interne* pour les ressources hébergées sur un autre site).
   * Clique sur **Importer la sélection**, puis sur **Enregistrer et appliquer**.

3. **Comportement de la sonde `pangolin` :**
   * **SSO actif (`sso_actif: true`) :** une redirection `302` vers le portail d'authentification (ou `401`/`403` sur une règle IP) valide la disponibilité externe tout en vérifiant le certificat TLS du domaine ; la cible interne confirme l'état réel du service derrière le SSO.
   * **HTTPS interne auto-signé :** accepté automatiquement côté cible interne (`cible_interne`), avec transmission de l'en-tête `Host` du domaine public.
   * **Réimport sans doublon :** l'option *Ignorer les doublons existants* permet de réimporter un `blueprints.yaml` plus récent en n'ajoutant que les nouvelles ressources.

---

## Variables d'environnement (`.env`)

### Variables du moteur et de l'administration

| Variable | Défaut | Obligatoire | Rôle |
| :--- | :--- | :--- | :--- |
| `LOUPE_ADMIN_USER` | `admin` | Non | Identifiant de connexion à `/admin`. |
| `LOUPE_ADMIN_PASS` | *(vide)* | Pour `/admin` | Mot de passe de `/admin`. Si vide, l'interface d'administration reste désactivée. |
| `LOUPE_CONFIG` | `config/loupe.yml` | Non | Chemin du fichier YAML de configuration dans le conteneur. |
| `LOUPE_DB` | `data/loupe.db` | Non | Chemin de la base SQLite. |
| `LOUPE_ADDR` | `:8080` | Non | Adresse et port d'écoute HTTP du conteneur. |
| `LOUPE_STATUT_HOST` | *(vide)* | Non | Domaine(s) dédié(s) (séparés par virgule) servant `/statut` directement sur `/` et renvoyant `404` sur `/admin` et toutes les API internes. |

### Secrets injectés dans `config/loupe.yml`

Toute variable `${MA_VARIABLE}` présente dans `config/loupe.yml` est résolue au chargement à partir de `.env`, tout en restant masquée sous forme `${...}` lors des sauvegardes et exports depuis `/admin`.

| Variable exemple | Usage typique dans `config/loupe.yml` |
| :--- | :--- |
| `LOUPE_WEBHOOK_URL` | URL de webhook Mattermost, Discord, ntfy ou générique (`alertes.canaux[].url`). |
| `ADGUARD_USER` | Utilisateur de l'API AdGuard Home (`utilisateur`). |
| `ADGUARD_PASS` | Mot de passe de l'API AdGuard Home (`mot_de_passe`). |

> **Note :** modifier `.env` nécessite un `docker compose up -d --force-recreate` pour injecter les nouvelles variables dans le conteneur.

---

## Types de sondes disponibles

| Type | Paramètres principaux | Seuils / Comportement |
| :--- | :--- | :--- |
| `pangolin` | `url`, `cible_interne`, `verifier_tls`, `sso_actif`, `site_pangolin` | Vérifie en parallèle l'URL externe (TLS + SSO) et la cible interne (HTTP/HTTPS auto-signé ou TCP). |
| `http` | `url`, `code_attendu` (`200`), `verifier_tls` (`bool`) | Dégradé si le certificat TLS expire dans ≤ 14 j. |
| `tcp` | `cible` (`hote:port`) | Vérifie l'ouverture de la socket TCP. |
| `ping` | `cible` (IP ou hôte) | ICMP non privilégié (`udp4`), sans `root` ni `CAP_NET_RAW`. |
| `tls` | `cible` (`hote:port`), `nom_serveur` (SNI), `jours_alerte` (`14`), `jours_critique` (`3`) | Contrôle la validité du certificat sur tout port TLS (443, 465, 853, 993…). |
| `dns` | `serveur` (IP ou `IP:port`), `domaine` | Résolution DNS directe contre le résolveur ciblé. |
| `adguard` | `url`, `utilisateur`, `mot_de_passe` | Interroge `/control/stats` (requêtes, latence moyenne, % bloqués). |
| `docker` | `socket`, `ignorer` (liste de noms) | Compte les conteneurs `running` vs total (dégradé si écart). |
| `docker_conteneur` | `conteneur`, `socket` | État, `HEALTHCHECK`, uptime réel et nombre de redémarrages d'un conteneur précis. |
| `systeme` | `seuil_cpu` (`90`), `seuil_ram` (`90`), `seuil_disque` (`85`), `chemin_disque`, `chemin_proc` | Dégradé au-dessus des seuils, erreur à ≥ 95 % disque. |
| `agent` | `agent_id`, `agent_secret`, `delai_expiration` (`90` s), seuils CPU/RAM/Disque/Temp | Reçoit en Push HTTPS (`POST /api/agent/push`) les métriques système, températures et Docker d'un nœud distant. |
| `temperature` | `seuil_cpu` (`80`), `seuil_nvme` (`65`), `chemin_sys` | Lit `/sys/class/hwmon` (`coretemp`, `k10temp`, `nvme`…). Erreur à `+10 °C` au-dessus du seuil. |

---

## Exposition derrière un reverse proxy (SSE)

Le flux temps réel repose sur `GET /api/flux` (Server-Sent Events) : il doit traverser le proxy sans mise en tampon.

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

*(Éviter d'appliquer un middleware de compression sur `/api/flux`.)*

### Nginx

```nginx
location /api/flux {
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

Loupe embarque un mode agent (`--agent` ou `LOUPE_MODE=agent`) sur le même binaire et la même image Docker. L'agent établit uniquement des connexions sortantes vers `POST /api/agent/push` (aucun port entrant à ouvrir sur le nœud surveillé).

1. Dans `/admin`, ajoute une sonde de type **Agent distant (Push)**, génère son `AGENT_SECRET` et clique sur **Enregistrer et appliquer**.
2. Clique sur **Déployer** sur la ligne de la sonde pour copier le bloc **Docker Compose**, **Service `systemd`** (`amd64` / `arm64`) ou **Docker Run** pré-rempli.
3. Si Loupe est protégé par le SSO Pangolin, ajoute une règle `allow` sur le chemin `/api/agent/push` (chaque agent s'authentifie par son jeton Bearer dédié).

---

## Page de statut publique (`/statut`) & Maintenance

* **Page publique en lecture seule (`/statut`) :** n'affiche aucun lien vers `/admin` et filtre automatiquement toutes les cibles internes (`cible_interne`, IP privées, sondes système/température/Docker). Seules les sondes web publiques sont exposées par défaut, avec possibilité de forcer l'affichage ou le masquage sonde par sonde dans `/admin`.
* **Domaine public dédié (`LOUPE_STATUT_HOST`) :** définis `LOUPE_STATUT_HOST=statut.example.org` dans `.env` et pointe ce domaine vers `loupe:8080` dans Pangolin (sans SSO) : Loupe sert automatiquement la page publique sur `/` et bloque côté serveur `/admin`, `/api/etat`, `/api/flux` et `/api/sonde` en `404`.
* **Exposition sélective derrière Pangolin :** sur un domaine public dédié (ex. `statut.example.org`), autorise uniquement les chemins `/statut`, `/api/statut`, `/api/statut/flux`, `/style.css`, `/statut.js`, `/favicon.svg` et `/logo.svg` tout en laissant `/` et `/admin` protégés par SSO.
* **Fenêtres de maintenance :** activables en un clic dans `/admin` (manuel ou minuté) ou planifiées de façon récurrente (`maintenance.fenetres` dans `config/loupe.yml`). Pendant une maintenance, les sondes continuent d'être relevées mais les alertes sont automatiquement mises en silence.

---

## Tests unitaires (Sécurité, Green IT & Accessibilité)

```bash
go test -v -count=1 ./...
```

La suite vérifie automatiquement :
* **Sécurité** : en-têtes HTTP (`CSP`, `X-Frame-Options`, `nosniff`), protection `401` sur `/api/admin/*`, blocage anti-brute-force (`429`), préservation des secrets `${...}` et isolation complète de `/api/statut`.
* **Green IT** : budget poids de l'ensemble de l'interface embarquée (`< 150 Ko` non compressés) et absence totale de requêtes vers des CDN ou trackers tiers.
* **Accessibilité (WCAG 2.1 AA)** : structure sémantique française, lien d'évitement, attributs ARIA et ratio de contraste `>= 4,5:1` sur les thèmes **BoWiz**, **Sombre** et **Clair**.

Voir l'historique complet dans [CHANGELOG.md](CHANGELOG.md).

---

## Sécurité, Accessibilité & Documentation

* **Image `FROM scratch` & CI Trivy** : l'image Docker finale ne contient que le binaire Go statique et les certificats racines (`0` paquet OS). Un scan **Trivy** bloquant (`HIGH`/`CRITICAL`) s'exécute automatiquement dans GitHub Actions avant chaque publication sur GHCR.
* **Politique de sécurité** : [SECURITY.md](SECURITY.md)
* **Accessibilité WCAG 2.1 AA & Green IT** : [ACCESSIBILITY.md](ACCESSIBILITY.md)
* **Tutoriel complet & guides pas à pas** : [Wiki du projet](https://github.com/boris22100/loupe/wiki)
* **Historique des versions** : [CHANGELOG.md](CHANGELOG.md)

### Mise à jour des agents

* **Docker Compose (Linux / VPS)** :
  ```bash
  docker compose pull && docker compose up -d && docker image prune -f
  ```
* **NAS UGREEN (UGOS Pro)** : depuis **Docker → Projet / Conteneur**, mettre à jour l'image `ghcr.io/boris22100/loupe:latest` puis redémarrer le conteneur.
* **Linux `systemd` (`amd64` / `arm64`)** :
  ```bash
  ARCH=$(case "$(uname -m)" in x86_64) echo amd64;; aarch64|arm64) echo arm64;; *) exit 1;; esac) && \
  curl -fsSL "https://github.com/boris22100/loupe/releases/latest/download/loupe-linux-${ARCH}" -o /tmp/loupe-new && \
  chmod +x /tmp/loupe-new && sudo mv /tmp/loupe-new /usr/local/bin/loupe && sudo systemctl restart loupe-agent
  ```

### Accès privé & échappement des secrets

* **`general.acces_prive: true`** : exige une session `/admin` authentifiée sur `/api/etat`, `/api/sonde` et `/api/flux` tout en laissant `/statut` et `/api/statut` accessibles selon la configuration publique.
* **Échappement `$$`** : doubler le signe dollar (`$$`) dans la configuration pour conserver un `$` littéral sans expansion d'environnement.

## Limites système et Docker Compose (`ulimits`)

Sous forte charge ou avec de nombreuses sondes/connexions actives, le conteneur peut atteindre la limite par défaut de descripteurs de fichiers (`too many open files`). Ajoute `ulimits.nofile` sur le service `loupe` dans `docker-compose.yml` :

```yaml
services:
  loupe:
    ulimits:
      nofile:
        soft: 65536
        hard: 65536
```
