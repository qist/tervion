<!-- source: AGENT-UPGRADE.md | locale: fr | updated: 2026-12-14 -->
# Guide de mise à niveau TERVION Agent

> Langues : [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · Français · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Ce guide est destiné aux opérateurs qui mettent à niveau l'Agent via le panneau. Il se concentre sur les plates-formes autres que linux/amd64 et linux/arm64, et sur la construction de l'Agent vous-même. Les versions officielles ne contiennent que les binaires linux/amd64 et linux/arm64 ; les autres plates-formes doivent être construites et distribuées par vous.

## Chemin le plus court (plateforme auto-construite et non officielle)

```bash
# 1) Build (choose a version; it must match the version in the request below)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# 2) Host on the panel host or a GitHub Release, then compute the checksum
sha256sum tervion-agent-linux-arm

# 3) Push through the panel API (see 3.5 for how to get TOKEN)
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'
```

Voir la section 3 pour les contraintes détaillées (liste autorisée des hôtes, confirmation de version, restauration).

---

## 1. Vérifiez la plateforme et les méthodes disponibles

Le Agent signale `GOOS` / `GOARCH` dans son battement de cœur, et le panneau sélectionne le package de mise à niveau en fonction de ces valeurs. Sur le nœud, exécutez :

```bash
uname -s -m
```

Le panneau enregistre la plate-forme qu'il utilise réellement lors de la diffusion d'une mise à jour :

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Plateforme | Élément de version officielle | Binaire local au panneau | URL personnalisée | Remplacement manuel |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| Autres linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (point de terminaison de téléchargement restreint) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd et autres Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Pourquoi la distribution locale au panneau est limitée : le point de terminaison du panneau `/api/v1/agent/download` n'accepte que `os=linux` avec `arch=amd64|arm64` et ne sert que les fichiers ELF. Même si `tervion-agent-linux-arm` est placé dans le répertoire, le point de terminaison renvoie `400 unsupported os/arch`. Pour les autres plates-formes, utilisez le flux URL personnalisé dans la section 3 ou le remplacement manuel dans la section 5.
>
> Le Agent ne peut actuellement pas non plus être compilé de manière croisée pour le Windows (certains codes spécifiques à la plate-forme ne sont pas adaptés), donc le Windows est marqué comme non pris en charge.

---

## 2. Méthode 1 : mise à niveau à partir de l'interface utilisateur du panneau (officiel linux/amd64, linux/arm64)

### 2.1 Conditions préalables

- Le nœud est en ligne dans le panneau.
- Soit :
 - le panneau dispose d'un binaire Agent local pour la plate-forme du nœud (voir section 4) ; ou
 - le panneau peut atteindre les versions GitHub (ou vous avez configuré un canal de travail sous Paramètres système → Accélération GitHub).

### 2.2 Étapes

1. Ouvrez Node Management, puis les détails du nœud cible.
2. Dans la carte de mise à jour Agent, vérifiez la version actuelle de Agent.
3. Choisissez une source :
 - Mise à jour depuis le panneau : utilise le binaire local du panneau (la version locale du panneau est affichée à côté).
 - Mise à jour depuis GitHub : choisissez une version (le panneau résout l'actif `tervion-agent-{os}-{arch}` pour la plate-forme du nœud).
4. Cliquez sur mettre à jour. Le Agent télécharge le package, vérifie SHA-256, sauvegarde le binaire actuel sous le nom `<binary>.bak` et se redémarre.
5. Attendez que l'Agent se reconnecte. Les cœurs/proxys déjà exécutés sur le nœud ne sont pas recyclés (l'unité systemd utilise `KillMode=process`).
6. La version actuelle de Agent passe à la version cible une fois la mise à jour terminée.

### 2.3 Mise à niveau par lots

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github` : chaque nœud résout l'actif officiel pour son propre système d'exploitation/arch.
- `source=panel` : utilise les binaires locaux du panneau.
- Ne transmettez pas `download_url` au point de terminaison du lot : un URL est utilisé pour chaque nœud et s'adapte uniquement aux clusters où tous les nœuds partagent la même plate-forme.

---

## 3. Méthode 2 : construisez vous-même l'Agent et poussez-le à travers le panneau (recommandé pour les autres plateformes)

Le `update-agent` API du panneau accepte un `download_url` + `checksum` explicite, de sorte que toute plate-forme que vous pouvez créer et héberger peut être mise à niveau via le panneau.

### 3.1 Construire

Exemple pour linux/arm (armv7) :

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` correspond à la version Agent dans le Makefile du référentiel.
- Pour linux/arm64, utilisez `GOARCH=arm64` ; pour linux/386, utilisez `GOARCH=386`, et ainsi de suite.
- macOS : `GOOS=darwin GOARCH=arm64` (les builds Agent, mais les fonctionnalités uniquement Linux telles que le pare-feu, la limitation de débit et la gestion du cœur ne sont pas disponibles ; son exécution n'est pas officiellement validée).
- Vous devez contrôler la chaîne de version : sans `-X ...Version=`, le binaire rapporte la version embarquée dans le référentiel (voir `internal/constants/version`). Ajoutez un suffixe pour les builds personnalisées afin d'éviter toute collision avec la version actuelle du nœud.

### 3.2 La version doit correspondre à la demande du panel

Le panneau utilise le `version` dans la demande comme version cible, puis confirme le succès par la version signalée par le nouveà l'Agent après la reconnexion. Par conséquent :

- La requête `version` doit être égale à la valeur `version=` dans le journal de démarrage du nouveau binaire :

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Si la version cible est égale à la version actuelle du nœud, le panneau refuse le push : `server N already on version ...`.
- Pour les versions personnalisées, utilisez `-ldflags "-X ...Version=v1.1.2+custom.1"` et envoyez `v1.1.2+custom.1` dans la demande. Cela force à la fois la poussée et permet au panneau de la confirmer.

### 3.3 Héberger le binaire (le nœud doit pouvoir le télécharger, depuis un hôte autorisé)

Le Agent télécharge uniquement les mises à jour depuis :

- Les hôtes propres du panneau : `panel.host`, `panel.public_host`, `panel.grpc_host` (voir `/opt/tervion-agent/config.yaml` sur le nœud).
- Adresses de bouclage (tests locaux).
- Hôtes GitHub (HTTPS requis) : `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Tout autre hébergeur tiers est rejeté :

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> N'utilisez pas une accélération GitHub URL (telle que `https://gh-proxy.com/https://github.com/...`) directement comme `download_url` : son hôte n'est pas dans la liste autorisée. Utilisez le `https://github.com/...` URL d'origine ; l'Agent le réécrit selon ses propres paramètres d'accélération du GitHub.

Deux options d'hébergement courantes :

A. Version GitHub (recommandée pour les nœuds pouvant atteindre GitHub)

Créez une version dans n'importe quel référentiel public, téléchargez le binaire et un fichier `.sha256` correspondant, et utilisez le téléchargement d'actifs URL (pas la page de version URL) :

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. Même hôte que le panneau

Servez le fichier à partir du même hôte que `panel.host` / `public_host` / `grpc_host` dans la configuration Agent. Pour un test rapide :

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Téléchargez URL : `http://<panel-host>:18080/tervion-agent-linux-arm`.
Le nom d'hôte doit correspondre exactement à la configuration de l'Agent (une IP et un nom de domaine ne sont pas interchangeables). Assurez-vous que le pare-feu du nœud autorise le port.

### 3.4 Calculer la somme de contrôle

Le Agent refuse les mises à jour sans SHA-256. Calculez-le (sur macOS, utilisez `shasum -a 256`) :

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Passer `checksum` dans la requête est l’option la plus simple. En cas d'omission, l'Agent récupère le `<download_url>.sha256` (une chaîne nue de 64 hexadécimaux ou une ligne de style `sha256sum` fonctionnent toutes les deux).

### 3.5 Appeler le panneau API

```bash
TOKEN=$(curl -sS -X POST 'https://<panel-host>/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<password>"}' | jq -r '.data.access_token')

curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "version": "v1.1.2+custom.1",
    "download_url": "https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm",
    "checksum": "<64-hex sha256>",
    "source": "custom"
  }'
```

Remarques :

- Lorsque `download_url` est défini, `version` est requis ; `source` n’est qu’une étiquette et n’affecte pas la sélection des actifs.
- Chaque plateforme possède un URL différent. Poussez un nœud à la fois ; n'utilisez pas le point de terminaison batch pour les packages spécifiques à la plate-forme.
- Si le nœud a configuré `update.public_key`, le panneau signe automatiquement la somme de contrôle. Les commandes gRPC créées à la main sont rejetées car la signature ne peut pas être falsifiée.

### 3.6 Surveiller les progrès

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

États de la tâche : `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` est confirmé par la version signalée par Agent après la reconnexion.
- Les tâches côté panneau expirent après 40 minutes et autorisent jusqu'à 3 tentatives (initiale + 2 tentatives).
- La version actuelle de Agent dans l'interface utilisateur est mise à jour après le battement de cœur ; vous pouvez également interroger la liste des nœuds :

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Méthode 3 : répertoire binaire local du panneau (linux/amd64, linux/arm64 uniquement)

Convient aux environnements intranet/hors ligne. Annuaire :

```text
<panel data dir>/binaries/active/tervion-agent/
```

Avec l'installation par défaut, le répertoire de données est `<install dir>/data`, il s'agit donc généralement de :

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Exemple de contenu :

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Règles :

- Les noms de fichiers doivent être `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` est la valeur de `go env GOARCH` ; `arm` ne fait pas de distinction entre armv6/v7).
- `VERSION` contient la version cible et doit correspondre à la version du rapport des binaires. Il n'existe qu'un seul fichier `VERSION` pour toutes les plateformes du répertoire.
- Le répertoire est réanalysé à chaque poussée, donc aucun redémarrage du panneau n'est nécessaire après l'ajout ou le remplacement de binaires.
- Le panneau calcule automatiquement SHA-256 ; vous n'êtes pas obligé de le fournir.
- Le fait que l'interface utilisateur affiche Mise à jour à partir du panneau dépend du fait que la propre plate-forme du panneau (linux/amd64) dispose ou non d'un binaire local. Pour les nœuds sur d'autres architectures, le bouton peut apparaître mais le téléchargement échouera ; utilisez plutôt la section 3.
- Avec `source=panel`, la version cible provient du fichier `VERSION` ; le `version` dans la demande ne le remplace pas.

Exemple de déploiement (conserver le mode fichier `0755`) :

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Les installations mises à niveau à partir d'anciennes versions peuvent toujours utiliser le répertoire et les noms de fichiers `corefusion-agent`. Le scanner du panneau est compatible avec le répertoire existant, mais le `/api/v1/agent/download` ne sert que les fichiers du `tervion-agent`. Si une mise à niveau locale du panneau renvoie 404, copiez le binaire dans le répertoire `tervion-agent` et mettez à jour `VERSION`.

---

## 5. Méthode 4 : remplacement manuel (n’importe quelle plateforme, hors ligne, panneau indisponible)

Le remplacement manuel contourne la poussée du panneau. Il convient aux travaux ponctuels ou aux systèmes non Linux. Sauvegardez d'abord le binaire actuel.

### 5.1 Linux (systemd, nouvelle installation)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Les installations plus anciennes peuvent utiliser `/opt/corefusion-agent`, `corefusion-agent.service` et le binaire `corefusion-agent` ; vérifiez `systemctl cat corefusion-agent` pour les chemins réels.

### 5.2 Conteneurs

Le Agent n'a généralement pas de systemd à l'intérieur d'un conteneur :

1. Localisez le chemin binaire Agent monté dans le conteneur.
2. Arrêtez le conteneur.
3. Remplacez le binaire et conservez un `.bak`.
4. Démarrez le conteneur et vérifiez `version=` dans les journaux.

### 5.3 macOS / FreeBSD

Arrêtez, remplacez et démarrez le processus à l'aide du gestionnaire de processus actuel (launchd, rc.d, superviseur,…). Le Agent s'appuie sur ces plates-formes, mais les fonctionnalités du panneau telles que les cœurs de nœuds, le pare-feu, la limitation de débit et les vérifications dépendent des outils Linux, et son exécution n'est pas officiellement validée.

### 5.4 Confirmer après remplacement

Une fois l'Agent reconnecté, la version actuelle de l'Agent du panneau est mise à jour. Le remplacement manuel ne crée pas de tâche de mise à jour côté panneau ; c'est prévu.

---

## 6. Restauration

- Mises à jour poussées par le panneau : le panneau crée un `<binary>.bak` et écrit un marqueur `.update-pending` avant de le remplacer. Si le nouveau binaire démarre avec une version qui ne correspond pas au marqueur, l'Agent tente de revenir en arrière à partir du `.bak` ; si le nouveau binaire ne peut pas démarrer du tout, restaurez manuellement `.bak` comme décrit dans la section 5.
- Remplacement manuel : conservez votre propre `.bak.<timestamp>` ; arrêtez le service, restaurez-le et redémarrez.
- Le bouton Rollback de l'interface utilisateur du panneau s'applique au binaire du panneau, et non à l'Agent.

---

## 7. Dépannage

| Symptôme/erreur | Parce que | Action |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Utilisation de la source locale du panneau pour un nœud autre que linux/amd64 ou linux/arm64 | Utilisez un URL personnalisé (section 3) ou un remplacement manuel (section 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | Aucun fichier pour cette plateforme dans le répertoire panel-local | Ajoutez un binaire correctement nommé ou utilisez un URL personnalisé |
| `release vX has no asset tervion-agent-linux-arm` | La version officielle n'a aucun élément pour cette plateforme | Construisez-le vous-même et utilisez `download_url` |
| `refuse agent update from untrusted host` | L'hôte de téléchargement ne figure pas dans la liste autorisée du panneau-hôte/GitHub | Utilisez l'hôte du panneau ou une version GitHub URL |
| `refuse agent update ... over http (https required)` | Les hôtes GitHub doivent utiliser HTTPS | Utilisez un HTTPS URL |
| `checksum unavailable, refusing update` | Aucun `checksum` n'est fourni et le `<url>.sha256` est inaccessible | Passez le `checksum` ou hébergez un `.sha256` correspondant |
| `version mismatch: expected X, got Y` | La requête `version` diffère de la version des rapports binaires | Alignez-les avec `-ldflags -X ...Version=` ou corrigez la demande |
| `server N already on version X` | La version cible est égale à la version actuelle du nœud | Ajoutez un suffixe personnalisé ou confirmez que la mise à niveau est vraiment nécessaire |
| `update signature rejected` | Le nœud a `update.public_key`, mais la signature de commande n'est pas valide | Poussez à travers le panneau API ; ne fabriquez pas de commandes à la main |
| `server N is offline, cannot push update` | Le nœud n'est pas en ligne | Restaurez d'abord la connexion Agent |
| `server N already has an update in progress` | Une autre mise à jour est en cours pour ce nœud | Attendez qu'il se termine ou expire (40 minutes côté panneau) |
| Agent ne se reconnecte jamais après le redémarrage | Le binaire ne peut pas démarrer, mauvaise configuration, problème de port/certificat | Vérifiez `journalctl -u tervion-agent` ; restaurer `.bak` et démarrer |

---

## 8. Référence rapide

```bash
# Node platform
uname -s -m

# Build linux/armv7 (adjust the version as needed)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# Checksum
sha256sum tervion-agent-linux-arm

# Panel push
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'

# Watch tasks
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN"

# Verify on the node
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```
