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

Ein plattformübergreifendes Ping-Programm, das `TCP`, `UDP` oder `HTTP(S)` statt `ICMP` verwendet und vom Ping-Werkzeug von Linux inspiriert ist.

Wenn Ihnen tcping Zeit spart, ziehen Sie in Betracht, [das Projekt zu sponsern](https://github.com/sponsors/pouriyajamshidi).

> [!TIP]
> Dieses Dokument gibt es auch auf [English](../../README.md), [中文](README.cn.md), [日本語](README.ja.md), [한국어](README.ko.md), [فارسی](README.fa.md), [Français](README.fr.md), [Nederlands](README.nl.md) und [Español](README.es.md).

- Funktioniert wie `ping`, wenn `ICMP` blockiert ist, und prüft über `TCP`, `HTTP(S)` oder `UDP`.
- Meldet den Paketverlust, die Latenzstatistik (Minimum, Durchschnitt, Maximum, Standardabweichung) sowie die längste Betriebs- und Ausfallzeit.
- Gibt die Statistik jederzeit aus, wenn Sie `Enter` drücken, ohne das Programm zu beenden.
- Gibt **farbig**, **einfach**, als **JSON**, **CSV** oder **sqlite3** aus oder sendet Metriken an **OTLP** (Prometheus, Grafana Alloy, OpenTelemetry Collector) und **InfluxDB**.
- Untersucht bei `HTTP(S)` den Statuscode, die TLS-Version und die Cipher Suite, den Ablauf des Zertifikats sowie die Zeiten für Verbindungsaufbau, TLS und das erste Byte.
- Löst Hostnamen nach Fehlschlägen (`-r`) oder bei jeder Probe (`--resolve-every-probe`) erneut auf und zeigt die Dauer der Abfragen. Nützlich, um DNS-Load-Balancing und GSLB zu testen.
- Lässt Sie Quellschnittstelle, Timeout, Intervall, DNS-Server, Proxy und `IPv4` oder `IPv6` wählen.
- Liefert detaillierte Berichte über alle _erfolgreichen_ und _fehlgeschlagenen_ Ereignisse während des Laufs.
- Automatische Vervollständigung für verfügbare Flags und Schnittstellen.

---

## Inhaltsverzeichnis

- [Demos](#demos)
- [Download und Installation](#download-und-installation)
- [Verwendung](#verwendung)
- [Flags](#flags)
- [Mitwirken](#mitwirken)
- [Das Projekt unterstützen](#das-projekt-unterstützen)
- [Lizenz](#lizenz)

---

## Demos

### Grundlegende Verwendung

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>Klicken für weitere Demos</b></summary>

### Probes mit Zeitstempel über IPv4 (`-D -4`)

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### Einfache Ausgabe, Statistik nur bei Druck auf Enter (`--no-color --no-stats`)

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### Hostnamen-Abfrage wiederholen (`-r`)

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### JSON-Ausgabe (`-j --pretty`)

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### JSON an einen Collector streamen (`--json-url --json-server`)

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### Dauer der Hostnamen-Auflösung (`--resolve-every-probe`)

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### Quellschnittstelle (`-I`)

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### HTTP(S)-Probes

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### Details der HTTP(S)-Probes (`-v`)

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### Zertifikatsprüfung überspringen (`--insecure`)

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### Probes über einen Proxy (`--proxy`)

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### UDP-Probes gegen einen UDP-Server (`--udp-server`)

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### Nur fehlgeschlagene Probes (`--failures-only`)

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## Download und Installation

| Plattform      | Installation                                                                                                  |
| -------------- | ------------------------------------------------------------------------------------------------------------- |
| Windows        | `winget install pj.tcping`                                                                                    |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                                     |
| Linux          | [Paketquellen](#linux-paketquellen), Ein-Zeilen-Installation oder Paketdateien, siehe unten                   |
| BSD            | Vorkompilierte Binärdatei von der [Release-Seite](https://github.com/pouriyajamshidi/tcping/releases/latest/) |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                                           |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                                       |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                                      |

Statische Binärdateien für alle Plattformen und Architekturen finden Sie auf der [Release-Seite](https://github.com/pouriyajamshidi/tcping/releases/latest/).

> [!NOTE]
> Unter Windows wird `--sqlite` nicht unterstützt, und Windows Defender schlägt möglicherweise fälschlich Alarm (bei Go-Programmen üblich, siehe die [Go-FAQ](https://go.dev/doc/faq#virus)).

### Linux-Paketquellen

Wenn Sie die Paketquelle hinzufügen, übernimmt Ihr Paketmanager Installation und Updates.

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
> Das AUR-Paket ist noch nicht veröffentlicht, weil die Registrierung beim AUR derzeit geschlossen ist. Bis dahin nutzen Sie die Paketdatei `.pkg.tar.zst` oder die Ein-Zeilen-Installation.

<details>
<summary><b>Linux: Ein-Zeilen-Installation</b></summary>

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
<summary><b>Linux: Paketdateien (.deb, .rpm, .pkg.tar.zst, .apk)</b></summary>

Laden Sie das Paket für Ihre Distribution von der [Release-Seite](https://github.com/pouriyajamshidi/tcping/releases/latest/) herunter (ersetzen Sie `amd64` auf ARM durch `arm64`):

| Distribution         | Paket                      | Installation                                        |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian, Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora, RHEL, CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch, Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

Alle vier installieren `tcping` und die Shell-Vervollständigung. Verwenden Sie `yum`, wenn `dnf` nicht installiert ist.

</details>

<details>
<summary><b>Manuelle Installation, Nix, Docker, x-cmd und Bauen aus dem Quellcode</b></summary>

**Windows (manuell):** Entpacken Sie die Zip-Datei von der [Release-Seite](https://github.com/pouriyajamshidi/tcping/releases/latest/) und legen Sie `tcping.exe` in einen Ordner in Ihrem `PATH` (zum Beispiel `C:\Windows\System32`).

**BSD / Linux (manuell):**

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix:**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # ohne Installation ausführen
nix profile install github:pouriyajamshidi/tcping         # mit Vervollständigung installieren
```

**Docker:**

```bash
docker pull pouriyajamshidi/tcping:latest
# oder aus der GitHub Container Registry
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd:**

```bash
x tcping example.com 80   # direkt ohne Installation ausführen
```

**Aus dem Quellcode bauen:**

```bash
make build   # legt die Binärdatei in build/ ab
```

</details>

<details>
<summary><b>Shell-Vervollständigung (bash, zsh, fish, PowerShell)</b></summary>

Homebrew, Nix und die Linux-Pakete installieren die Vervollständigung für Sie. Andernfalls erzeugen Sie sie mit `--completions <shell>` und starten Ihre Shell neu:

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
- **PowerShell** (Flags mit einem Bindestrich brauchen PowerShell 7):
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## Verwendung

Geben Sie **tcping** ein Ziel und einen Port, dann beginnt es mit den Probes:

```bash
tcping www.example.com 443
tcping www.example.com:443          # host:port funktioniert auch
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # IPv6-Klammern für die Shell in Anführungszeichen setzen
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # TCP ausdrücklich angegeben
```

Häufige Optionen:

```bash
tcping www.example.com 443 -c 5            # nach 5 Probes anhalten
tcping www.example.com 443 -i 2 -t 5       # 2 Sekunden Intervall, 5 Sekunden Timeout
tcping www.example.com 443 -I eth2         # von einer bestimmten Schnittstelle prüfen
tcping www.example.com 443 -4              # IPv4 erzwingen (oder -6 für IPv6)
tcping www.example.com 443 -D              # Zeitstempel hinzufügen
tcping www.example.com 443 -r 5            # DNS nach 5 Fehlschlägen erneut auflösen
```

Ausgabeformate:

```bash
tcping www.example.com 443 -j              # JSON (mit --pretty besser lesbar)
tcping www.example.com 443 --no-color      # einfacher Text
tcping www.example.com 443 --csv out.csv   # CSV-Datei
tcping www.example.com 443 --sqlite out.db # sqlite3-Datenbank
```

Mit Docker:

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> Drücken Sie `Enter`, während tcping läuft, um die aktuelle Statistik auszugeben, ohne es anzuhalten.

Wie `ping` beendet sich **tcping** mit `0`, wenn mindestens eine Probe erfolgreich war, und mit `1`, wenn es keine war. So können Sie es in Skripten verwenden: `tcping -c 1 www.example.com 443 && echo up`.

### HTTP(S)

Geben Sie eine URL an, um über HTTP(S) zu prüfen. Standardmäßig liest tcping nur die Antwort-Header, nicht den Body, und nutzt Port `80` oder `443`, sofern Sie keinen anderen angeben:

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # HTTP-/TLS-Details und Zeiten
tcping https://self-signed.example.com --insecure   # Zertifikatsprüfung überspringen
tcping https://www.example.com --full-page -v       # Zeit für den Download der ganzen Seite messen
```

### Proxys

Mit `--proxy` senden Sie TCP- und HTTP(S)-Probes über einen `http://`-, `https://`-, `socks5://`- oder `socks5h://`-Proxy. Die Umgebungsvariablen für Proxys (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`) werden ignoriert.

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

Mit `ssh -D 1080 bastion.example.com` öffnen Sie auch schnell einen SOCKS5-Proxy über SSH.

Der Proxy löst den Hostnamen des Ziels selbst auf, daher können `-r` und `--resolve-every-probe` nicht zusammen mit `--proxy` verwendet werden, während `-4`, `-6`, `--dns-server` und `--insecure` für die Verbindung zum Proxy gelten. UDP-Probes nutzen keine Proxys.

### UDP

UDP hat keinen Handshake, eine Probe ist also nur erfolgreich, wenn die Gegenseite antwortet. Starten Sie `--udp-server` auf dem Zielrechner, damit er die Probes zurückschickt:

```bash
# auf dem Zielrechner
tcping --udp-server 0.0.0.0 9999

# auf dem prüfenden Rechner
tcping udp://target.example.com 9999 -v
```

Mit `-v` zeigt jede Antwort die Nummer ihrer Probe, sodass Sie verlorene Pakete erkennen. Abgelehnte Ports melden unter Linux, macOS und BSD `port unreachable` (unter Windows unterdrückt Go diesen Fehler, abgelehnte Probes laufen dort stattdessen in das Timeout).

### JSON an einen Server streamen

Mit `--json-url` wird jedes JSON-Ereignis sofort per `POST` an einen HTTP-Endpunkt geschickt (`-j` ist dafür nicht nötig). Starten Sie `--json-server` auf dem sammelnden Rechner, wenn Sie einen eingebauten Empfänger möchten, der die Ereignisse auf `stdout` ausgibt:

```bash
# auf dem sammelnden Rechner
tcping --json-server 0.0.0.0 8000 > events.jsonl

# auf dem prüfenden Rechner
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

Wenn der Collector ausgefallen ist oder 5xx/429 zurückgibt, prüft tcping weiter und puffert standardmäßig bis zu `10.000` nicht gesendete Ereignisse (mit `--max-unsent` änderbar).

### Metriken (OTLP und InfluxDB)

Senden Sie Probes und regelmäßige Statistiken als Metriken an Prometheus, Grafana Alloy, den OpenTelemetry Collector oder InfluxDB:

```bash
# OTLP an Prometheus (gestartet mit --web.enable-otlp-receiver)
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP an Alloy / OpenTelemetry Collector (mit optionalem Auth-Header)
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 oder v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

Jeder Rechner benennt sich mit dem Label `source` (standardmäßig sein Hostname, oder setzen Sie `--source-label`). Alle Metriknamen, Abfragen und fertige Grafana-Stacks finden Sie in [docs/observability](../observability/README.md).

---

## Flags

Flags können vor oder nach dem Ziel stehen, mit einem oder zwei Bindestrichen (`-c 5` und `--c 5` sind dasselbe). `tcping -h` zeigt den vollständigen Hilfetext.

### Probes

| Flag            | Standard         | Beschreibung                                                         |
| --------------- | ---------------- | -------------------------------------------------------------------- |
| `-c <n>`        | unbegrenzt       | Nach `<n>` Probes anhalten                                           |
| `-i <seconds>`  | `1`              | Intervall zwischen den Probes (Dezimalzahlen erlaubt, z. B. `0.5`)   |
| `-t <seconds>`  | `1` (`3` HTTP/S) | Timeout pro Probe (`0` für unendlich)                                |
| `-4`            |                  | IPv4 erzwingen                                                       |
| `-6`            |                  | IPv6 erzwingen                                                       |
| `-I <name\|IP>` |                  | Name oder IP-Adresse der Quellschnittstelle für Probes und DNS       |
| `--proxy <URL>` |                  | Proxy-URL für TCP und HTTP(S) (`http`, `https`, `socks5`, `socks5h`) |

> [!TIP]
> Ohne `-4` oder `-6` wählt tcping automatisch eine erreichbare Adressfamilie. Mit `-I` hat die Adressfamilie der Schnittstelle Vorrang.

### Namensauflösung

| Flag                      | Standard   | Beschreibung                                                 |
| ------------------------- | ---------- | ------------------------------------------------------------ |
| `-r <n>`                  | nie        | Hostnamen nach `<n>` Fehlschlägen in Folge erneut auflösen   |
| `--resolve-every-probe`   |            | Hostnamen vor jeder Probe auflösen (hat Vorrang vor `-r`)    |
| `--dns-server <IP>`       | systemweit | Eigener DNS-Server (`IP`, `IP:port` oder `[IPv6]:port`)      |
| `--dns-timeout <seconds>` | `2`        | Timeout der DNS-Abfrage (`0` für unendlich)                  |

### HTTP(S)

| Flag           | Standard | Beschreibung                                                                           |
| -------------- | -------- | -------------------------------------------------------------------------------------- |
| `--insecure`   |          | TLS-Zertifikatsprüfung für `https://`-Ziele und -Proxys überspringen                   |
| `--full-page`  |          | Den ganzen HTTP(S)-Antwort-Body herunterladen (verlinkte Dateien werden nicht geladen) |

### Terminalausgabe

| Flag                    | Standard | Beschreibung                                                                    |
| ----------------------- | -------- | ------------------------------------------------------------------------------- |
| `-v`                    |          | Zusätzliche Details für HTTP(S) (TLS, Zeiten) und UDP (Nummer der Probe) zeigen |
| `-D`                    |          | Für jede Probe einen Zeitstempel zeigen                                         |
| `--show-source-address` |          | Die für jede Probe verwendete Quell-IP und den Port zeigen                      |
| `--failures-only`       |          | Nur fehlgeschlagene Probes ausgeben (erfolgreiche werden weiterhin gezählt)     |
| `--no-stats`            |          | Statistik beim Beenden weglassen (`Enter` zeigt sie weiterhin)                  |
| `--no-color`            |          | Farbige Ausgabe abschalten                                                      |

### Datei- und JSON-Ausgabe

| Flag                 | Standard | Beschreibung                                                                 |
| -------------------- | -------- | ---------------------------------------------------------------------------- |
| `-j`                 |          | Als JSON ausgeben                                                            |
| `--pretty`           |          | JSON lesbar formatieren (braucht `-j` oder `--json-url`)                     |
| `--json-url <URL>`   |          | Jedes JSON-Ereignis per `POST` an einen HTTP-Server senden                   |
| `--csv <file>`       |          | Probes als CSV speichern (die Statistik bekommt die Endung `_stats`)         |
| `--csv-no-timestamp` |          | Datums-/Zeitsuffix im `--csv`-Dateinamen weglassen                           |
| `--sqlite <file>`    |          | Ausgabe in einer sqlite3-Datenbank speichern (unter Windows nicht verfügbar) |

### Metriken

| Flag                         | Standard | Beschreibung                                                                                  |
| ---------------------------- | -------- | --------------------------------------------------------------------------------------------- |
| `--otlp <URL>`               |          | Metriken an einen OTLP-HTTP-Endpunkt senden                                                   |
| `--otlp-header <header>`     |          | Zusätzlicher OTLP-Header als `"Name: value"` (oder `OTLP_HEADER` setzen)                      |
| `--influxdb <URL>`           |          | Metriken auf einen InfluxDB-v2- oder -v3-Server schreiben                                     |
| `--influxdb-org <org>`       |          | InfluxDB-Organisation (erforderlich mit `--influxdb`)                                         |
| `--influxdb-bucket <bucket>` |          | InfluxDB-Bucket (erforderlich mit `--influxdb`)                                               |
| `--influxdb-token <token>`   |          | InfluxDB-API-Token (erforderlich mit `--influxdb`; oder `INFLUXDB_TOKEN` setzen)              |
| `--stats-interval <seconds>` | `10`     | Wie oft die Statistik an OTLP oder InfluxDB gesendet wird                                     |
| `--send-interval <seconds>`  | `5`      | Längste Wartezeit vor dem Senden an OTLP oder InfluxDB, ein voller Stapel geht früher raus    |
| `--max-unsent <n>`           | `10000`  | Maximal gepufferte Ergebnisse, wenn der Zielserver ausgefallen ist (`--json-url`/OTLP/Influx) |
| `--source-label <name>`      | Hostname | Rechnername in JSON-Ereignissen und gesendeten Metriken                                       |

> [!NOTE]
> - Die Statistik wird zusammen mit einer Probe gesendet, ein langes `-i` verzögert sie also.
> - `--max-unsent` braucht bis zu etwa 5 MB Speicher je `10.000` Ergebnisse. Erhöhen Sie den Wert, um längere Ausfälle zu überbrücken, sonst können die ältesten Ergebnisse verloren gehen.

### Lauschen

| Flag            | Standard | Beschreibung                                                           |
| --------------- | -------- | ---------------------------------------------------------------------- |
| `--udp-server`  |          | Lauschen und UDP-Datagramme zurückschicken (prüft nicht)               |
| `--json-server` |          | Lauschen und eingehende `--json-url`-Ereignisse ausgeben (prüft nicht) |

### Allgemein

| Flag                    | Standard | Beschreibung                                                     |
| ----------------------- | -------- | ---------------------------------------------------------------- |
| `-h`                    |          | Hilfe anzeigen und beenden                                       |
| `--version`             |          | Version anzeigen und beenden                                     |
| `-u`                    |          | Nach Updates suchen und beenden                                  |
| `--completions <shell>` |          | Vervollständigung ausgeben (`bash`, `zsh`, `fish`, `powershell`) |

---

## Mitwirken

Pull Requests und Fehlerberichte sind willkommen! Offene Issues: ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg).

In [CONTRIBUTING.md](../../CONTRIBUTING.md) steht, wie Sie die Prüfungen ausführen, mit simuliertem Paketverlust und simulierter Latenz testen und einen Pull Request öffnen.

## Das Projekt unterstützen

Wenn tcping für Sie nützlich ist, erwägen Sie, es weiterzuempfehlen oder das Projekt zu unterstützen:

- Einen Kaffee spendieren: [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub Sponsors: [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### Sponsoren

Nutzen Sie tcping bei der Arbeit? [Sponsern Sie auf der Unternehmensstufe](https://github.com/sponsors/pouriyajamshidi), damit Ihr Firmenlogo hier angezeigt wird.

## Lizenz

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
