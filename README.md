# Loupe

Tableau de bord d'observabilité léger, auto-hébergé et **100 % en français**.

Loupe surveille vos serveurs, services web, DNS et équipements réseau sur une vue unique et lisible en un coup d'œil — sans la lourdeur d'une stack de métriques complète.

## Ce que fait Loupe

- **Statut global immédiat** : bandeau de météo d'infrastructure (« Tout est net, rien à signaler. »).
- **Sondes universelles** : HTTP(S) + expiration TLS, TCP, Ping/ICMP, DNS.
- **Connecteurs enrichis** : affichage de métriques utiles directement dans les cartes (Docker, Proxmox VE, AdGuard Home / Pi-hole, UniFi…).
- **Historique léger** : barres de disponibilité récentes et calcul d'uptime stockés en SQLite (WAL).
- **Alertes anti-bruit** : déclenchement après plusieurs échecs consécutifs vers Webhook, Mattermost, Discord, ntfy ou Gotify.

## Démarrage rapide

```bash
cp .env.example .env
cp config/loupe.example.yml config/loupe.yml
docker compose up -d
```

L'interface est ensuite accessible sur `http://127.0.0.1:8080`.

## Feuille de route (V1)

- [ ] Moteur de sondes concurrent (HTTP, TCP, DNS, Ping)
- [ ] Stockage SQLite (WAL) et diffusion temps réel via SSE
- [ ] Interface web sombre haute lisibilité
- [ ] Connecteurs natifs (Docker, AdGuard Home, Proxmox)
- [ ] Système d'alertes avec seuil de confirmation et reprise
