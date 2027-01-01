<div align="center" style="width: 100%;">
 <img alt="tcping" src="../Artwork/tcping_avatar_v3.jpeg" style="width:70%;">
</div>

# TCPING

![Download](https://img.shields.io/github/downloads/pouriyajamshidi/tcping/total.svg?label=DOWNLOADS&logo=github)
![Docker Pulls](https://img.shields.io/docker/pulls/pouriyajamshidi/tcping)
![CodeFactor](https://www.codefactor.io/repository/github/pouriyajamshidi/tcping/badge)
![Go](https://github.com/pouriyajamshidi/tcping/actions/workflows/codeql-analysis.yml/badge.svg)
![Tests](https://github.com/pouriyajamshidi/tcping/actions/workflows/test.yml/badge.svg)
![Release](https://github.com/pouriyajamshidi/tcping/actions/workflows/release.yml/badge.svg)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/pouriyajamshidi/tcping)
![Latest release](https://img.shields.io/github/v/release/pouriyajamshidi/tcping)
[![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

Un programme ping multiplateforme qui utilise `TCP`, `UDP` ou `HTTP(S)` à la place d'`ICMP`, inspiré de l'utilitaire ping de Linux.

Si tcping vous fait gagner du temps, pensez à [sponsoriser le projet](https://github.com/sponsors/pouriyajamshidi).

> [!TIP]
> Ce document est aussi disponible en [English](../../README.md), [中文](README.cn.md), [日本語](README.ja.md), [한국어](README.ko.md), [فارسی](README.fa.md), [Deutsch](README.de.md), [Nederlands](README.nl.md) et [Español](README.es.md).

- Fonctionne comme `ping` quand `ICMP` est bloqué, en sondant par `TCP`, `HTTP(S)` ou `UDP`.
- Indique la perte de paquets, les statistiques de latence (min, moyenne, max, écart type) ainsi que la plus longue durée de disponibilité et d'indisponibilité.
- Affiche les statistiques à tout moment en appuyant sur la touche `Entrée`, sans arrêter le programme.
- Produit une sortie **en couleur**, **brute**, **JSON**, **CSV** ou **sqlite3**, ou envoie des métriques vers **OTLP** (Prometheus, Grafana Alloy, OpenTelemetry Collector) et **InfluxDB**.
- Examine les codes d'état `HTTP(S)`, la version de TLS et la suite de chiffrement, l'expiration du certificat ainsi que les temps de connexion, de TLS et d'arrivée du premier octet.
- Résout à nouveau les noms d'hôte après des échecs (`-r`) ou à chaque sonde (`--resolve-every-probe`) et indique la durée des résolutions. Pratique pour tester la répartition de charge DNS et le GSLB.
- Permet de choisir l'interface source, le délai d'attente, l'intervalle, le serveur DNS, le proxy, et `IPv4` ou `IPv6`.
- Fournit un rapport détaillé de tous les événements _réussis_ et _échoués_ pendant son exécution.
- Auto-complétion pour les options et les interfaces disponibles.

---

## Table des matières

- [Démos](#démos)
- [Téléchargement et installation](#téléchargement-et-installation)
- [Utilisation](#utilisation)
- [Options](#options)
- [Contribuer](#contribuer)
- [Aider le projet](#aider-le-projet)
- [Licence](#licence)

---

## Démos

### Utilisation de base

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>Cliquez pour voir plus de démos</b></summary>

### Sondes horodatées en IPv4 (`-D -4`)

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### Sortie brute, statistiques seulement quand on appuie sur Entrée (`--no-color --no-stats`)

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### Nouvelle tentative de résolution du nom d'hôte (`-r`)

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### Sortie JSON (`-j --pretty`)

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### Diffuser le JSON vers un collecteur (`--json-url --json-server`)

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### Durée de la résolution du nom d'hôte (`--resolve-every-probe`)

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### Interface source (`-I`)

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### Sondes HTTP(S)

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### Détails des sondes HTTP(S) (`-v`)

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### Ignorer la vérification du certificat (`--insecure`)

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### Sondes à travers un proxy (`--proxy`)

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### Sondes UDP vers un serveur UDP (`--udp-server`)

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### Uniquement les sondes échouées (`--failures-only`)

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## Téléchargement et installation

| Plateforme     | Installation                                                                                                 |
| -------------- | ------------------------------------------------------------------------------------------------------------ |
| Windows        | `winget install pj.tcping`                                                                                   |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                                    |
| Linux          | [Dépôts de paquets](#dépôts-de-paquets-linux), installation en une ligne ou fichiers de paquets ci-dessous   |
| BSD            | Binaire précompilé depuis la [page des versions](https://github.com/pouriyajamshidi/tcping/releases/latest/) |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                                          |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                                      |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                                     |

Des binaires statiques pour toutes les plateformes et architectures se trouvent sur la [page des versions](https://github.com/pouriyajamshidi/tcping/releases/latest/).

> [!NOTE]
> Sous Windows, `--sqlite` n'est pas pris en charge, et Windows Defender peut signaler un faux positif (courant avec les binaires Go, voir la [FAQ de Go](https://go.dev/doc/faq#virus)).

### Dépôts de paquets Linux

Une fois le dépôt ajouté, votre gestionnaire de paquets s'occupe des installations et des mises à jour.

**Debian / Ubuntu :**

```bash
sudo install -d /etc/apt/keyrings &&
  sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.gpg -o /etc/apt/keyrings/pouriyajamshidi.gpg &&
  echo "deb [signed-by=/etc/apt/keyrings/pouriyajamshidi.gpg] https://packages.thegraynode.io/deb ./" | sudo tee /etc/apt/sources.list.d/pouriyajamshidi.list &&
  sudo apt update &&
  sudo apt install tcping
```

**Fedora / RHEL / CentOS :**

```bash
sudo curl -fsSL https://packages.thegraynode.io/rpm/pouriyajamshidi.repo -o /etc/yum.repos.d/pouriyajamshidi.repo &&
  sudo dnf install tcping
```

**Alpine :**

```bash
sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.rsa.pub -o /etc/apk/keys/pouriyajamshidi.rsa.pub &&
  echo "https://packages.thegraynode.io/apk" | sudo tee -a /etc/apk/repositories &&
  sudo apk update &&
  sudo apk add tcping
```

**Arch / Manjaro (AUR) :**

```bash
yay -S pj.tcping
```

> [!NOTE]
> Le paquet AUR n'est pas encore publié, car les inscriptions à l'AUR sont fermées pour le moment. En attendant, utilisez le fichier de paquet `.pkg.tar.zst` ou l'installation en une ligne.

<details>
<summary><b>Linux : installation en une ligne</b></summary>

```bash
cd /tmp &&
  ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/') &&
  curl -fLO "https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-linux-$ARCH.tar.gz" &&
  tar -xf "tcping-linux-$ARCH.tar.gz" &&
  sudo install tcping /usr/local/bin/ &&
  tcping --version
```

</details>

<details>
<summary><b>Linux : fichiers de paquets (.deb, .rpm, .pkg.tar.zst, .apk)</b></summary>

Téléchargez le paquet de votre distribution depuis la [page des versions](https://github.com/pouriyajamshidi/tcping/releases/latest/) (remplacez `amd64` par `arm64` sur ARM) :

| Distribution         | Paquet                     | Installation                                        |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian, Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora, RHEL, CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch, Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

Les quatre installent `tcping` et ses complétions du shell. Utilisez `yum` si `dnf` n'est pas installé.

</details>

<details>
<summary><b>Installation manuelle, Nix, Docker, x-cmd et compilation depuis les sources</b></summary>

**Windows (manuel) :** extrayez le fichier zip de la [page des versions](https://github.com/pouriyajamshidi/tcping/releases/latest/) et placez `tcping.exe` dans un dossier de votre `PATH` (par exemple `C:\Windows\System32`).

**BSD / Linux (manuel) :**

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix :**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # exécuter sans installer
nix profile install github:pouriyajamshidi/tcping         # installer avec les complétions
```

**Docker :**

```bash
docker pull pouriyajamshidi/tcping:latest
# ou depuis le registre de conteneurs GitHub
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd :**

```bash
x tcping example.com 80   # exécuter directement sans installer
```

**Compiler depuis les sources :**

```bash
make build   # place le binaire dans build/
```

</details>

<details>
<summary><b>Complétions du shell (bash, zsh, fish, PowerShell)</b></summary>

Homebrew, Nix et les paquets Linux installent les complétions pour vous. Sinon, générez-les avec `--completions <shell>` et redémarrez votre shell :

- **bash :**
  ```bash
  tcping --completions bash | sudo tee /usr/share/bash-completion/completions/tcping >/dev/null
  ```
- **zsh :**
  ```bash
  tcping --completions zsh | sudo tee /usr/share/zsh/site-functions/_tcping >/dev/null
  ```
- **fish :**
  ```bash
  mkdir -p ~/.config/fish/completions &&
    tcping --completions fish > ~/.config/fish/completions/tcping.fish
  ```
- **PowerShell** (les options à un seul tiret demandent PowerShell 7) :
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## Utilisation

Donnez à **tcping** une cible et un port pour commencer à sonder :

```bash
tcping www.example.com 443
tcping www.example.com:443          # hôte:port fonctionne aussi
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # mettre les crochets IPv6 entre guillemets pour le shell
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # TCP explicite
```

Options courantes :

```bash
tcping www.example.com 443 -c 5            # s'arrêter après 5 sondes
tcping www.example.com 443 -i 2 -t 5       # intervalle de 2 s, délai d'attente de 5 s
tcping www.example.com 443 -I eth2         # sonder depuis une interface donnée
tcping www.example.com 443 -4              # imposer IPv4 (ou -6 pour IPv6)
tcping www.example.com 443 -D              # ajouter un horodatage
tcping www.example.com 443 -r 5            # résoudre à nouveau le DNS après 5 échecs
```

Formats de sortie :

```bash
tcping www.example.com 443 -j              # JSON (ajoutez --pretty pour l'embellir)
tcping www.example.com 443 --no-color      # texte brut
tcping www.example.com 443 --csv out.csv   # fichier CSV
tcping www.example.com 443 --sqlite out.db # base de données sqlite3
```

Avec Docker :

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> Appuyez sur la touche `Entrée` pendant que tcping tourne pour afficher les statistiques actuelles sans l'arrêter.

Comme `ping`, **tcping** se termine avec `0` si au moins une sonde a réussi et avec `1` si aucune n'a réussi, vous pouvez donc l'utiliser dans des scripts : `tcping -c 1 www.example.com 443 && echo up`.

### HTTP(S)

Donnez une URL pour sonder en HTTP(S). Par défaut, tcping ne lit que les en-têtes de la réponse, pas le corps, et utilise le port `80` ou `443`, sauf si vous en indiquez un autre :

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # détails et temps HTTP/TLS
tcping https://self-signed.example.com --insecure   # ignorer la vérification du certificat
tcping https://www.example.com --full-page -v       # mesurer le téléchargement de la page entière
```

### Proxys

Utilisez `--proxy` pour envoyer les sondes TCP et HTTP(S) à travers un proxy `http://`, `https://`, `socks5://` ou `socks5h://`. Les variables d'environnement de proxy (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`) sont ignorées.

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

Vous pouvez aussi ouvrir rapidement un proxy SOCKS5 par SSH avec `ssh -D 1080 bastion.example.com`.

Le proxy résout lui-même le nom d'hôte de la cible, donc `-r` et `--resolve-every-probe` ne peuvent pas être utilisés avec `--proxy`, tandis que `-4`, `-6`, `--dns-server` et `--insecure` s'appliquent à la connexion au proxy. Les sondes UDP n'utilisent pas de proxy.

### UDP

Comme UDP n'a pas de négociation, une sonde ne réussit que si l'autre côté répond. Lancez `--udp-server` sur la machine cible pour renvoyer les sondes :

```bash
# sur la machine cible
tcping --udp-server 0.0.0.0 9999

# sur la machine qui sonde
tcping udp://target.example.com 9999 -v
```

Avec `-v`, chaque réponse affiche le numéro de sa sonde, ce qui permet de repérer les paquets perdus. Les ports refusés signalent `port unreachable` sous Linux, macOS et BSD (sous Windows, Go masque cette erreur, donc les sondes refusées expirent à la place).

### Diffuser le JSON vers un serveur

Donnez `--json-url` pour envoyer en `POST` chaque événement JSON vers un point de terminaison HTTP au moment où il se produit (pas besoin d'ajouter `-j`). Lancez `--json-server` sur la machine qui collecte si vous voulez un récepteur intégré qui affiche les événements sur `stdout` :

```bash
# sur la machine qui collecte
tcping --json-server 0.0.0.0 8000 > events.jsonl

# sur la machine qui sonde
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

Si le collecteur est arrêté ou renvoie un 5xx/429, tcping continue de sonder et garde par défaut jusqu'à `10 000` événements non envoyés en mémoire tampon (modifiable avec `--max-unsent`).

### Métriques (OTLP et InfluxDB)

Envoyez les sondes et des statistiques périodiques sous forme de métriques vers Prometheus, Grafana Alloy, OpenTelemetry Collector ou InfluxDB :

```bash
# OTLP vers Prometheus (lancé avec --web.enable-otlp-receiver)
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP vers Alloy / OpenTelemetry Collector (avec un en-tête d'authentification facultatif)
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 ou v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

Chaque machine s'identifie avec l'étiquette `source` (par défaut son nom d'hôte, ou définissez `--source-label`). Voir [docs/observability](../observability/README.md) pour tous les noms de métriques, les requêtes et des environnements Grafana prêts à l'emploi.

---

## Options

Les options peuvent être placées avant ou après la cible, avec un ou deux tirets (`-c 5` et `--c 5` sont identiques). Lancez `tcping -h` pour le texte d'aide complet.

### Sondes

| Option          | Par défaut       | Description                                                             |
| --------------- | ---------------- | ----------------------------------------------------------------------- |
| `-c <n>`        | illimité         | S'arrêter après `<n>` sondes                                            |
| `-i <seconds>`  | `1`              | Intervalle entre les sondes (décimales autorisées, par ex. `0.5`)       |
| `-t <seconds>`  | `1` (`3` HTTP/S) | Délai d'attente par sonde (`0` pour infini)                             |
| `-4`            |                  | Imposer IPv4                                                            |
| `-6`            |                  | Imposer IPv6                                                            |
| `-I <name\|IP>` |                  | Nom ou adresse IP de l'interface source pour les sondes et le DNS       |
| `--proxy <URL>` |                  | URL du proxy pour TCP et HTTP(S) (`http`, `https`, `socks5`, `socks5h`) |

> [!TIP]
> Sans `-4` ni `-6`, tcping choisit automatiquement une famille d'adresses joignable. Avec `-I`, la famille d'adresses de l'interface l'emporte.

### Résolution de noms

| Option                    | Par défaut | Description                                                        |
| ------------------------- | ---------- | ------------------------------------------------------------------ |
| `-r <n>`                  | jamais     | Résoudre à nouveau le nom d'hôte après `<n>` échecs consécutifs    |
| `--resolve-every-probe`   |            | Résoudre le nom d'hôte avant chaque sonde (a priorité sur `-r`)    |
| `--dns-server <IP>`       | du système | Serveur DNS personnalisé (`IP`, `IP:port` ou `[IPv6]:port`)        |
| `--dns-timeout <seconds>` | `2`        | Délai d'attente de la résolution DNS (`0` pour infini)             |

### HTTP(S)

| Option         | Par défaut | Description                                                                               |
| -------------- | ---------- | ----------------------------------------------------------------------------------------- |
| `--insecure`   |            | Ignorer la vérification du certificat TLS pour les cibles et proxys `https://`            |
| `--full-page`  |            | Télécharger tout le corps de la réponse HTTP(S) (les fichiers liés ne sont pas récupérés) |

### Sortie du terminal

| Option                  | Par défaut | Description                                                                    |
| ----------------------- | ---------- | ------------------------------------------------------------------------------ |
| `-v`                    |            | Afficher plus de détails pour HTTP(S) (TLS, temps) et UDP (numéro de la sonde) |
| `-D`                    |            | Afficher un horodatage pour chaque sonde                                       |
| `--show-source-address` |            | Afficher l'IP source et le port utilisés pour chaque sonde                     |
| `--failures-only`       |            | N'afficher que les sondes échouées (les réussies sont toujours comptées)       |
| `--no-stats`            |            | Ne pas afficher les statistiques en quittant (`Entrée` les affiche toujours)   |
| `--no-color`            |            | Désactiver la sortie en couleur                                                |

### Sortie fichier et JSON

| Option               | Par défaut | Description                                                                        |
| -------------------- | ---------- | ---------------------------------------------------------------------------------- |
| `-j`                 |            | Sortie au format JSON                                                              |
| `--pretty`           |            | Embellir le JSON (demande `-j` ou `--json-url`)                                    |
| `--json-url <URL>`   |            | Envoyer chaque événement JSON en `POST` à un serveur HTTP                          |
| `--csv <file>`       |            | Enregistrer les sondes en CSV (les statistiques prennent le suffixe `_stats`)      |
| `--csv-no-timestamp` |            | Omettre le suffixe de date/heure du nom de fichier de `--csv`                      |
| `--sqlite <file>`    |            | Enregistrer la sortie dans une base de données sqlite3 (indisponible sous Windows) |

### Métriques

| Option                       | Par défaut | Description                                                                                       |
| ---------------------------- | ---------- | ------------------------------------------------------------------------------------------------- |
| `--otlp <URL>`               |            | Envoyer des métriques vers un point de terminaison OTLP HTTP                                      |
| `--otlp-header <header>`     |            | En-tête OTLP supplémentaire, sous la forme `"Name: value"` (ou définir `OTLP_HEADER`)             |
| `--influxdb <URL>`           |            | Écrire les métriques vers un serveur InfluxDB v2 ou v3                                            |
| `--influxdb-org <org>`       |            | Organisation InfluxDB (obligatoire avec `--influxdb`)                                             |
| `--influxdb-bucket <bucket>` |            | Bucket InfluxDB (obligatoire avec `--influxdb`)                                                   |
| `--influxdb-token <token>`   |            | Jeton d'API InfluxDB (obligatoire avec `--influxdb` ; ou définir `INFLUXDB_TOKEN`)                |
| `--stats-interval <seconds>` | `10`       | Fréquence d'envoi des statistiques vers OTLP ou InfluxDB                                          |
| `--send-interval <seconds>`  | `5`        | Attente maximale avant l'envoi des métriques vers OTLP ou InfluxDB, un lot plein part plus tôt    |
| `--max-unsent <n>`           | `10000`    | Nombre maximal de résultats gardés quand le serveur distant est arrêté (`--json-url`/OTLP/Influx) |
| `--source-label <name>`      | nom d'hôte | Nom de la machine joint aux événements JSON et aux métriques envoyées                             |

> [!NOTE]
> - Les statistiques sont envoyées avec une sonde, donc un `-i` long les retarde.
> - `--max-unsent` occupe jusqu'à environ 5 Mo de mémoire pour `10 000` résultats. Augmentez cette valeur pour couvrir des pannes plus longues, sinon les résultats les plus anciens peuvent être perdus.

### Écoute

| Option          | Par défaut | Description                                                          |
| --------------- | ---------- | -------------------------------------------------------------------- |
| `--udp-server`  |            | Écouter et renvoyer les datagrammes UDP (ne sonde pas)               |
| `--json-server` |            | Écouter et afficher les événements `--json-url` reçus (ne sonde pas) |

### Général

| Option                  | Par défaut | Description                                                    |
| ----------------------- | ---------- | -------------------------------------------------------------- |
| `-h`                    |            | Afficher l'aide et quitter                                     |
| `--version`             |            | Afficher la version et quitter                                 |
| `-u`                    |            | Vérifier les mises à jour et quitter                           |
| `--completions <shell>` |            | Afficher les complétions (`bash`, `zsh`, `fish`, `powershell`) |

---

## Contribuer

Les pull requests et les rapports de bogues sont les bienvenus ! Tickets ouverts : ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg).

Voir [CONTRIBUTING.md](../../CONTRIBUTING.md) pour savoir comment lancer les vérifications, tester avec une perte de paquets ou une latence simulée et ouvrir une pull request.

## Aider le projet

Si tcping vous est utile, pensez à le partager ou à soutenir le projet :

- Offrez-moi un café : [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub Sponsors : [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### Sponsors

Vous utilisez tcping au travail ? [Sponsorisez au niveau entreprise](https://github.com/sponsors/pouriyajamshidi) pour afficher le logo de votre entreprise ici.

## Licence

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
