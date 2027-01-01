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

Een platformonafhankelijk ping-programma dat `TCP`, `UDP` of `HTTP(S)` gebruikt in plaats van `ICMP`, geïnspireerd door het ping-hulpprogramma van Linux.

Als tcping u tijd bespaart, overweeg dan om [het project te sponsoren](https://github.com/sponsors/pouriyajamshidi).

> [!TIP]
> Dit document is ook beschikbaar in het [English](../../README.md), [中文](README.cn.md), [日本語](README.ja.md), [한국어](README.ko.md), [فارسی](README.fa.md), [Deutsch](README.de.md), [Français](README.fr.md) en [Español](README.es.md).

- Werkt als `ping` wanneer `ICMP` geblokkeerd is en test via `TCP`, `HTTP(S)` of `UDP`.
- Meldt het pakketverlies, de latentiestatistieken (minimum, gemiddelde, maximum, standaardafwijking) en de langste uptime en downtime.
- Toont de statistieken op elk moment als u op `Enter` drukt, zonder het programma te stoppen.
- Geeft uitvoer in **kleur**, **platte tekst**, **JSON**, **CSV** of **sqlite3**, of stuurt metrics naar **OTLP** (Prometheus, Grafana Alloy, OpenTelemetry Collector) en **InfluxDB**.
- Toont van `HTTP(S)` de statuscode, de TLS-versie en cipher, de vervaldatum van het certificaat en de tijden voor verbinden, TLS en eerste byte.
- Zoekt hostnamen opnieuw op na mislukkingen (`-r`) of bij elke probe (`--resolve-every-probe`) en toont hoe lang het opzoeken duurde. Handig om DNS-loadbalancing en GSLB te testen.
- Laat u de bronnetwerkinterface, de timeout, het interval, de DNS-server, de proxy en `IPv4` of `IPv6` kiezen.
- Biedt gedetailleerde rapportage van alle _geslaagde_ en _mislukte_ gebeurtenissen tijdens het uitvoeren.
- Automatische aanvulling voor beschikbare flags en netwerkinterfaces.

---

## Inhoudsopgave

- [Demo's](#demos)
- [Downloaden en installeren](#downloaden-en-installeren)
- [Gebruik](#gebruik)
- [Flags](#flags)
- [Bijdragen](#bijdragen)
- [Het project helpen](#het-project-helpen)
- [Licentie](#licentie)

---

## Demos

### Basisgebruik

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>Klik voor meer demo's</b></summary>

### Probes met tijdstempel via IPv4 (`-D -4`)

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### Platte uitvoer, statistieken alleen bij Enter (`--no-color --no-stats`)

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### Hostnaam opnieuw opzoeken (`-r`)

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### JSON-uitvoer (`-j --pretty`)

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### JSON naar een collector streamen (`--json-url --json-server`)

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### Tijd voor het opzoeken van de hostnaam (`--resolve-every-probe`)

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### Bronnetwerkinterface (`-I`)

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### HTTP(S)-probes

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### Details van HTTP(S)-probes (`-v`)

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### Certificaatcontrole overslaan (`--insecure`)

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### Probes via een proxy (`--proxy`)

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### UDP-probes tegen een UDP-server (`--udp-server`)

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### Alleen de mislukte probes (`--failures-only`)

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## Downloaden en installeren

| Platform       | Installeren                                                                                               |
| -------------- | --------------------------------------------------------------------------------------------------------- |
| Windows        | `winget install pj.tcping`                                                                                |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                                 |
| Linux          | [Pakketbronnen](#linux-pakketbronnen), installatie in één regel of de pakketbestanden hieronder           |
| BSD            | Vooraf gebouwd bestand van de [releasepagina](https://github.com/pouriyajamshidi/tcping/releases/latest/) |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                                       |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                                   |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                                  |

Statische uitvoerbare bestanden voor alle platforms en architecturen staan op de [releasepagina](https://github.com/pouriyajamshidi/tcping/releases/latest/).

> [!NOTE]
> Op Windows wordt `--sqlite` niet ondersteund en kan Windows Defender vals alarm geven (komt vaak voor bij Go-programma's; zie de [Go-FAQ](https://go.dev/doc/faq#virus)).

### Linux-pakketbronnen

Als u de pakketbron toevoegt, regelt uw pakketbeheerder de installatie en updates.

**Debian / Ubuntu:**

```bash
sudo install -d /etc/apt/keyrings &&
  sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.gpg -o /etc/apt/keyrings/pouriyajamshidi.gpg &&
  echo "deb [signed-by=/etc/apt/keyrings/pouriyajamshidi.gpg] https://packages.thegraynode.io/deb ./" | sudo tee /etc/apt/sources.list.d/pouriyajamshidi.list &&
  sudo apt update &&
  sudo apt install tcping
```

**Fedora / RHEL / CentOS:**

```bash
sudo curl -fsSL https://packages.thegraynode.io/rpm/pouriyajamshidi.repo -o /etc/yum.repos.d/pouriyajamshidi.repo &&
  sudo dnf install tcping
```

**Alpine:**

```bash
sudo curl -fsSL https://packages.thegraynode.io/keys/pouriyajamshidi.rsa.pub -o /etc/apk/keys/pouriyajamshidi.rsa.pub &&
  echo "https://packages.thegraynode.io/apk" | sudo tee -a /etc/apk/repositories &&
  sudo apk update &&
  sudo apk add tcping
```

**Arch / Manjaro (AUR):**

```bash
yay -S pj.tcping
```

> [!NOTE]
> Het AUR-pakket is nog niet gepubliceerd, omdat registratie bij de AUR op dit moment gesloten is. Gebruik tot die tijd het pakketbestand `.pkg.tar.zst` of de installatie in één regel.

<details>
<summary><b>Linux: installatie in één regel</b></summary>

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
<summary><b>Linux: pakketbestanden (.deb, .rpm, .pkg.tar.zst, .apk)</b></summary>

Download het pakket voor uw distributie van de [releasepagina](https://github.com/pouriyajamshidi/tcping/releases/latest/) (vervang `amd64` door `arm64` op ARM):

| Distributie          | Pakket                     | Installeren                                         |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian, Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora, RHEL, CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch, Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

Alle vier installeren zowel `tcping` als de shell-aanvulling. Gebruik `yum` als `dnf` niet is geïnstalleerd.

</details>

<details>
<summary><b>Handmatige installatie, Nix, Docker, x-cmd en bouwen vanaf de broncode</b></summary>

**Windows (handmatig):** Pak het zipbestand van de [releasepagina](https://github.com/pouriyajamshidi/tcping/releases/latest/) uit en zet `tcping.exe` in een map in uw `PATH` (bijvoorbeeld `C:\Windows\System32`).

**BSD / Linux (handmatig):**

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix:**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # draaien zonder te installeren
nix profile install github:pouriyajamshidi/tcping         # installeren met aanvulling
```

**Docker:**

```bash
docker pull pouriyajamshidi/tcping:latest
# of via het GitHub-containerregister
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd:**

```bash
x tcping example.com 80   # direct draaien zonder te installeren
```

**Bouwen vanaf de broncode:**

```bash
make build   # zet het uitvoerbare bestand in build/
```

</details>

<details>
<summary><b>Shell-aanvulling (bash, zsh, fish, PowerShell)</b></summary>

Homebrew, Nix en de Linux-pakketten installeren de aanvulling voor u. Anders genereert u die met `--completions <shell>` en herstart u uw shell:

- **bash:**
  ```bash
  tcping --completions bash | sudo tee /usr/share/bash-completion/completions/tcping >/dev/null
  ```
- **zsh:**
  ```bash
  tcping --completions zsh | sudo tee /usr/share/zsh/site-functions/_tcping >/dev/null
  ```
- **fish:**
  ```bash
  mkdir -p ~/.config/fish/completions &&
    tcping --completions fish > ~/.config/fish/completions/tcping.fish
  ```
- **PowerShell** (flags met één streepje hebben PowerShell 7 nodig):
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## Gebruik

Geef **tcping** een doel en een poort om te beginnen met testen:

```bash
tcping www.example.com 443
tcping www.example.com:443          # host:poort werkt ook
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # zet IPv6-haken tussen aanhalingstekens voor uw shell
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # TCP expliciet opgegeven
```

Veelgebruikte opties:

```bash
tcping www.example.com 443 -c 5            # stoppen na 5 probes
tcping www.example.com 443 -i 2 -t 5       # interval van 2 s, timeout van 5 s
tcping www.example.com 443 -I eth2         # testen vanaf een bepaalde interface
tcping www.example.com 443 -4              # IPv4 afdwingen (of -6 voor IPv6)
tcping www.example.com 443 -D              # tijdstempels toevoegen
tcping www.example.com 443 -r 5            # DNS na 5 mislukkingen opnieuw opzoeken
```

Uitvoerformaten:

```bash
tcping www.example.com 443 -j              # JSON (voeg --pretty toe voor nettere opmaak)
tcping www.example.com 443 --no-color      # platte tekst
tcping www.example.com 443 --csv out.csv   # CSV-bestand
tcping www.example.com 443 --sqlite out.db # sqlite3-database
```

Met Docker:

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> Druk op `Enter` terwijl tcping draait om de huidige statistieken te tonen zonder te stoppen.

Net als `ping` sluit **tcping** af met `0` als minstens één probe is geslaagd en met `1` als er geen enkele is geslaagd, zodat u het in scripts kunt gebruiken: `tcping -c 1 www.example.com 443 && echo up`.

### HTTP(S)

Geef een URL op om via HTTP(S) te testen. Standaard leest tcping alleen de headers van het antwoord, niet de body, en gebruikt het poort `80` of `443`, tenzij u een andere opgeeft:

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # HTTP-/TLS-details en tijden
tcping https://self-signed.example.com --insecure   # certificaatcontrole overslaan
tcping https://www.example.com --full-page -v       # de download van de hele pagina meten
```

### Proxy's

Gebruik `--proxy` om TCP- en HTTP(S)-probes via een `http://`-, `https://`-, `socks5://`- of `socks5h://`-proxy te sturen. De omgevingsvariabelen voor proxy's (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`) worden genegeerd.

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

U kunt ook snel een SOCKS5-proxy via SSH openen met `ssh -D 1080 bastion.example.com`.

De proxy zoekt de hostnaam van het doel zelf op, dus `-r` en `--resolve-every-probe` kunnen niet samen met `--proxy` worden gebruikt, terwijl `-4`, `-6`, `--dns-server` en `--insecure` voor de verbinding met de proxy gelden. UDP-probes gebruiken geen proxy's.

### UDP

Omdat UDP geen handshake heeft, slaagt een probe alleen als de andere kant antwoordt. Draai `--udp-server` op de doelcomputer om de probes terug te sturen:

```bash
# op de doelcomputer
tcping --udp-server 0.0.0.0 9999

# op de computer die test
tcping udp://target.example.com 9999 -v
```

Met `-v` toont elk antwoord het nummer van zijn probe, zodat u verloren pakketten kunt herkennen. Geweigerde poorten melden `port unreachable` op Linux, macOS en BSD (op Windows onderdrukt Go die fout, dus daar verloopt bij geweigerde probes de timeout).

### JSON naar een server streamen

Geef `--json-url` op om elke JSON-gebeurtenis direct met een `POST` naar een HTTP-eindpunt te sturen (`-j` is daarbij niet nodig). Draai `--json-server` op de computer die verzamelt als u een ingebouwde ontvanger wilt die de gebeurtenissen naar `stdout` schrijft:

```bash
# op de computer die verzamelt
tcping --json-server 0.0.0.0 8000 > events.jsonl

# op de computer die test
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

Als de collector uit staat of een 5xx/429 teruggeeft, blijft tcping testen en bewaart het standaard tot `10.000` niet-verzonden gebeurtenissen (te wijzigen met `--max-unsent`).

### Metrics (OTLP en InfluxDB)

Stuur probes en periodieke statistieken als metrics naar Prometheus, Grafana Alloy, de OpenTelemetry Collector of InfluxDB:

```bash
# OTLP naar Prometheus (gestart met --web.enable-otlp-receiver)
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP naar Alloy / OpenTelemetry Collector (met een optionele auth-header)
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 of v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

Elke computer geeft zichzelf een naam met het label `source` (standaard zijn hostnaam, of stel `--source-label` in). Zie [docs/observability](../observability/README.md) voor alle metricnamen, query's en kant-en-klare Grafana-omgevingen.

---

## Flags

Flags kunnen voor of na het doel staan, met één of twee streepjes (`-c 5` en `--c 5` zijn hetzelfde). Draai `tcping -h` voor de volledige helptekst.

### Testen

| Flag            | Standaard        | Beschrijving                                                         |
| --------------- | ---------------- | -------------------------------------------------------------------- |
| `-c <n>`        | geen limiet      | Stoppen na `<n>` probes                                              |
| `-i <seconds>`  | `1`              | Interval tussen probes (kommagetallen toegestaan, bijv. `0.5`)       |
| `-t <seconds>`  | `1` (`3` HTTP/S) | Timeout per probe (`0` voor oneindig)                                |
| `-4`            |                  | IPv4 afdwingen                                                       |
| `-6`            |                  | IPv6 afdwingen                                                       |
| `-I <name\|IP>` |                  | Naam of IP-adres van de bronnetwerkinterface voor probes en DNS      |
| `--proxy <URL>` |                  | Proxy-URL voor TCP en HTTP(S) (`http`, `https`, `socks5`, `socks5h`) |

> [!TIP]
> Zonder `-4` of `-6` kiest tcping automatisch een bereikbare adresfamilie. Met `-I` gaat de adresfamilie van de interface voor.

### Naamomzetting

| Flag                      | Standaard       | Beschrijving                                             |
| ------------------------- | --------------- | -------------------------------------------------------- |
| `-r <n>`                  | nooit           | Hostnaam opnieuw opzoeken na `<n>` mislukkingen op rij   |
| `--resolve-every-probe`   |                 | Hostnaam vóór elke probe opzoeken (gaat voor `-r`)       |
| `--dns-server <IP>`       | van het systeem | Eigen DNS-server (`IP`, `IP:port` of `[IPv6]:port`)      |
| `--dns-timeout <seconds>` | `2`             | Timeout voor het opzoeken in DNS (`0` voor oneindig)     |

### HTTP(S)

| Flag           | Standaard | Beschrijving                                                                            |
| -------------- | --------- | --------------------------------------------------------------------------------------- |
| `--insecure`   |           | TLS-certificaatcontrole overslaan voor `https://`-doelen en -proxy's                    |
| `--full-page`  |           | De volledige HTTP(S)-antwoordbody downloaden (gelinkte bestanden worden niet opgehaald) |

### Terminaluitvoer

| Flag                    | Standaard | Beschrijving                                                                |
| ----------------------- | --------- | --------------------------------------------------------------------------- |
| `-v`                    |           | Extra details tonen voor HTTP(S) (TLS, tijden) en UDP (nummer van de probe) |
| `-D`                    |           | Een tijdstempel tonen bij elke probe                                        |
| `--show-source-address` |           | Het bron-IP-adres en de poort van elke probe tonen                          |
| `--failures-only`       |           | Alleen mislukte probes tonen (geslaagde worden nog steeds geteld)           |
| `--no-stats`            |           | Statistieken bij het afsluiten overslaan (`Enter` toont ze nog steeds)      |
| `--no-color`            |           | Gekleurde uitvoer uitzetten                                                 |

### Bestands- en JSON-uitvoer

| Flag                 | Standaard | Beschrijving                                                                 |
| -------------------- | --------- | ---------------------------------------------------------------------------- |
| `-j`                 |           | Uitvoer als JSON                                                             |
| `--pretty`           |           | JSON netter opmaken (vereist `-j` of `--json-url`)                           |
| `--json-url <URL>`   |           | Elke JSON-gebeurtenis met een `POST` naar een HTTP-server sturen             |
| `--csv <file>`       |           | Probes opslaan als CSV (de statistieken krijgen het achtervoegsel `_stats`)  |
| `--csv-no-timestamp` |           | Datum-/tijdachtervoegsel weglaten uit de bestandsnaam van `--csv`            |
| `--sqlite <file>`    |           | Uitvoer opslaan in een sqlite3-database (niet beschikbaar op Windows)        |

### Metrics

| Flag                         | Standaard | Beschrijving                                                                                   |
| ---------------------------- | --------- | ---------------------------------------------------------------------------------------------- |
| `--otlp <URL>`               |           | Metrics naar een OTLP-HTTP-eindpunt sturen                                                     |
| `--otlp-header <header>`     |           | Extra OTLP-header als `"Name: value"` (of stel `OTLP_HEADER` in)                               |
| `--influxdb <URL>`           |           | Metrics naar een InfluxDB-v2- of -v3-server schrijven                                          |
| `--influxdb-org <org>`       |           | InfluxDB-organisatie (verplicht bij `--influxdb`)                                              |
| `--influxdb-bucket <bucket>` |           | InfluxDB-bucket (verplicht bij `--influxdb`)                                                   |
| `--influxdb-token <token>`   |           | InfluxDB-API-token (verplicht bij `--influxdb`; of stel `INFLUXDB_TOKEN` in)                   |
| `--stats-interval <seconds>` | `10`      | Hoe vaak de statistieken naar OTLP of InfluxDB worden gestuurd                                 |
| `--send-interval <seconds>`  | `5`       | Langste wachttijd voor het sturen naar OTLP of InfluxDB, een volle batch gaat eerder           |
| `--max-unsent <n>`           | `10000`   | Maximaal aantal bewaarde resultaten als de externe server uit staat (`--json-url`/OTLP/Influx) |
| `--source-label <name>`      | hostnaam  | Computernaam in JSON-gebeurtenissen en verstuurde metrics                                      |

> [!NOTE]
> - Statistieken worden samen met een probe verstuurd, dus een lange `-i` vertraagt ze.
> - `--max-unsent` gebruikt tot ongeveer 5 MB geheugen per `10.000` resultaten. Verhoog de waarde om langere storingen op te vangen, anders kunnen de oudste resultaten verloren gaan.

### Luisteren

| Flag            | Standaard | Beschrijving                                                                 |
| --------------- | --------- | ---------------------------------------------------------------------------- |
| `--udp-server`  |           | Luisteren en UDP-datagrammen terugsturen (test niet)                         |
| `--json-server` |           | Luisteren en binnenkomende `--json-url`-gebeurtenissen afdrukken (test niet) |

### Algemeen

| Flag                    | Standaard | Beschrijving                                                  |
| ----------------------- | --------- | ------------------------------------------------------------- |
| `-h`                    |           | De hulptekst tonen en afsluiten                               |
| `--version`             |           | De versie tonen en afsluiten                                  |
| `-u`                    |           | Op updates controleren en afsluiten                           |
| `--completions <shell>` |           | De aanvulling afdrukken (`bash`, `zsh`, `fish`, `powershell`) |

---

## Bijdragen

Pull requests en bugmeldingen zijn welkom! Openstaande issues: ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg).

Zie [CONTRIBUTING.md](../../CONTRIBUTING.md) voor hoe u de controles draait, test met gesimuleerd pakketverlies en gesimuleerde vertraging, en een pull request opent.

## Het project helpen

Als tcping nuttig voor u is, overweeg dan het te delen of het project te steunen:

- Trakteer me op een kop koffie: [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub Sponsors: [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### Sponsoren

Gebruikt u tcping op het werk? [Sponsor op bedrijfsniveau](https://github.com/sponsors/pouriyajamshidi) om uw bedrijfslogo hier te tonen.

## Licentie

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
