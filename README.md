# Loupe

Tableau de bord d'observabilité léger, auto-hébergé et en français. Compilé en un unique binaire statique Go (interface embarquée, SQLite en mode WAL, flux temps réel SSE), sans base externe ni dépendance lourde.

## Fonctionnalités

* **10 types de sondes natives** : HTTP/HTTPS (avec contrôle TLS), TCP, Ping ICMP sans privilèges `root`, certificat TLS seul, DNS, API AdGuard Home, Docker global et par conteneur, métriques système hôte (CPU, RAM, disque, uptime) et températures matérielles (CPU, NVMe).
* **Temps réel & historique** : diffusion via Server-Sent Events (`/api/flux`), stockage SQLite WAL avec rétention glissante de 7 jours, tiroir détaillé au clic sur chaque sonde (disponibilité, latence moyenne/P95/min/max, graphique SVG interactif 6 h / 24 h / 7 j et journal des transitions).
* **Onglets de groupes** : navigation par onglets façon navigateur avec badges d'état (vert, orange, rouge, gris si vide) et vue globale **Tous**.
* **Administration sécurisée (`/admin`)** : authentification par session `HttpOnly` avec protection anti-brute-force, ajout/édition manuelle, test immédiat d'une sonde avant sauvegarde, import en masse (copier-coller ou `.txt`/`.csv` avec détection automatique) et export/import YAML complet.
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

## Variables d'environnement (`.env`)

### Variables du moteur et de l'administration

| Variable | Défaut | Obligatoire | Rôle |
| :--- | :--- | :--- | :--- |
| `LOUPE_ADMIN_USER` | `admin` | Non | Identifiant de connexion à `/admin`. |
| `LOUPE_ADMIN_PASS` | *(vide)* | Pour `/admin` | Mot de passe de `/admin`. Si vide, l'interface d'administration reste désactivée. |
| `LOUPE_CONFIG` | `config/loupe.yml` | Non | Chemin du fichier YAML de configuration dans le conteneur. |
| `LOUPE_DB` | `data/loupe.db` | Non | Chemin de la base SQLite. |
| `LOUPE_ADDR` | `:8080` | Non | Adresse et port d'écoute HTTP du conteneur. |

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
| `http` | `url`, `code_attendu` (`200`), `verifier_tls` (`bool`) | Dégradé si le certificat TLS expire dans ≤ 14 j. |
| `tcp` | `cible` (`hote:port`) | Vérifie l'ouverture de la socket TCP. |
| `ping` | `cible` (IP ou hôte) | ICMP non privilégié (`udp4`), sans `root` ni `CAP_NET_RAW`. |
| `tls` | `cible` (`hote:port`), `nom_serveur` (SNI), `jours_alerte` (`14`), `jours_critique` (`3`) | Contrôle la validité du certificat sur tout port TLS (443, 465, 853, 993…). |
| `dns` | `serveur` (IP ou `IP:port`), `domaine` | Résolution DNS directe contre le résolveur ciblé. |
| `adguard` | `url`, `utilisateur`, `mot_de_passe` | Interroge `/control/stats` (requêtes, latence moyenne, % bloqués). |
| `docker` | `socket`, `ignorer` (liste de noms) | Compte les conteneurs `running` vs total (dégradé si écart). |
| `docker_conteneur` | `conteneur`, `socket` | État, `HEALTHCHECK`, uptime réel et nombre de redémarrages d'un conteneur précis. |
| `systeme` | `seuil_cpu` (`90`), `seuil_ram` (`90`), `seuil_disque` (`85`), `chemin_disque`, `chemin_proc` | Dégradé au-dessus des seuils, erreur à ≥ 95 % disque. |
| `temperature` | `seuil_cpu` (`80`), `seuil_nvme` (`65`), `chemin_sys` | Lit `/sys/class/hwmon` (`coretemp`, `k10temp`, `nvme`…). Erreur à `+10 °C` au-dessus du seuil. |

---

## Administration (`/admin`) & import en masse

* **Sécurité :** sessions valides 24 h en cookie `HttpOnly` / `SameSite=Lax` (`Secure` automatique derrière HTTPS) et blocage temporaire de 5 minutes après 5 échecs consécutifs par IP.
* **Import en masse :** accepte un copier-coller ou un fichier `.txt`/`.csv` (une entrée par ligne, lignes `#` ignorées) avec détection automatique :
  * `https://site.example.org` → sonde `http` (avec contrôle TLS)
  * `192.168.1.1` → sonde `ping`
  * `mail.example.org:993` → sonde `tls` sur ports chiffrés (`443`, `465`, `636`, `853`, `993`, `995`, `8443`), sinon `tcp`
  * `Nom affiché | cible` (ou séparateur `;` / `,`) → attribue un libellé personnalisé.
* **Rechargement manuel en CLI :** `docker kill -s HUP loupe` force une relecture immédiate de `config/loupe.yml`.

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
