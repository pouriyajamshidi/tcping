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

Un programa ping multiplataforma que usa `TCP`, `UDP` o `HTTP(S)` en lugar de `ICMP`, inspirado en la utilidad ping de Linux.

Si tcping te ahorra tiempo, considera [patrocinar el proyecto](https://github.com/sponsors/pouriyajamshidi).

> [!TIP]
> Este documento también está disponible en [English](../../README.md), [中文](README.cn.md), [日本語](README.ja.md), [한국어](README.ko.md), [فارسی](README.fa.md), [Deutsch](README.de.md), [Français](README.fr.md) y [Nederlands](README.nl.md).

- Funciona como `ping` cuando `ICMP` está bloqueado, sondeando por `TCP`, `HTTP(S)` o `UDP`.
- Informa de la pérdida de paquetes, las estadísticas de latencia (mínimo, media, máximo, desviación estándar) y el tiempo más largo en línea y fuera de línea.
- Muestra las estadísticas en cualquier momento al pulsar la tecla `Enter`, sin detener el programa.
- Produce la salida **en color**, **en texto plano**, en **JSON**, **CSV** o **sqlite3**, o envía métricas a **OTLP** (Prometheus, Grafana Alloy, OpenTelemetry Collector) e **InfluxDB**.
- Examina los códigos de estado `HTTP(S)`, la versión de TLS y el cifrado, la caducidad del certificado y los tiempos de conexión, de TLS y del primer byte.
- Vuelve a resolver los nombres de host tras los fallos (`-r`) o en cada sondeo (`--resolve-every-probe`) e indica cuánto tarda cada resolución. Útil para probar el balanceo de carga por DNS y GSLB.
- Te deja elegir la interfaz de origen, el tiempo de espera, el intervalo, el servidor DNS, el proxy e `IPv4` o `IPv6`.
- Ofrece informes detallados de todos los eventos _correctos_ y _fallidos_ durante su ejecución.
- Autocompletado para las opciones y las interfaces disponibles.

---

## Índice

- [Demostraciones](#demostraciones)
- [Descarga e instalación](#descarga-e-instalación)
- [Uso](#uso)
- [Opciones](#opciones)
- [Contribuir](#contribuir)
- [Ayuda al proyecto](#ayuda-al-proyecto)
- [Licencia](#licencia)

---

## Demostraciones

### Uso básico

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>Haz clic para ver más demostraciones</b></summary>

### Sondeos con marca de tiempo por IPv4 (`-D -4`)

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### Salida en texto plano, con estadísticas solo al pulsar Enter (`--no-color --no-stats`)

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### Volver a resolver el nombre de host (`-r`)

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### Salida JSON (`-j --pretty`)

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### Enviar el JSON a un colector (`--json-url --json-server`)

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### Tiempo de resolución del nombre de host (`--resolve-every-probe`)

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### Interfaz de origen (`-I`)

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### Sondeos HTTP(S)

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### Detalles de los sondeos HTTP(S) (`-v`)

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### Omitir la verificación del certificado (`--insecure`)

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### Sondeos a través de un proxy (`--proxy`)

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### Sondeos UDP contra un servidor UDP (`--udp-server`)

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### Solo los sondeos fallidos (`--failures-only`)

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## Descarga e instalación

| Plataforma     | Instalación                                                                                                                  |
| -------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| Windows        | `winget install pj.tcping`                                                                                                   |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                                                    |
| Linux          | [Repositorios de paquetes](#repositorios-de-paquetes-para-linux), instalación en una línea o archivos de paquetes, más abajo |
| BSD            | Binario precompilado de la [página de versiones](https://github.com/pouriyajamshidi/tcping/releases/latest/)                 |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                                                          |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                                                      |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                                                     |

Los binarios estáticos para todas las plataformas y arquitecturas están en la [página de versiones](https://github.com/pouriyajamshidi/tcping/releases/latest/).

> [!NOTE]
> En Windows no se admite `--sqlite`, y Windows Defender puede dar un falso positivo (algo común en los binarios de Go; consulta las [preguntas frecuentes de Go](https://go.dev/doc/faq#virus)).

### Repositorios de paquetes para Linux

Si añades el repositorio, tu gestor de paquetes se encarga de la instalación y las actualizaciones.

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
> El paquete del AUR aún no está publicado porque el registro en el AUR está cerrado por ahora. Mientras tanto, usa el archivo de paquete `.pkg.tar.zst` o la instalación en una línea.

<details>
<summary><b>Linux: instalación en una línea</b></summary>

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
<summary><b>Linux: archivos de paquetes (.deb, .rpm, .pkg.tar.zst, .apk)</b></summary>

Descarga el paquete de tu distribución desde la [página de versiones](https://github.com/pouriyajamshidi/tcping/releases/latest/) (cambia `amd64` por `arm64` en ARM):

| Distribución         | Paquete                    | Instalación                                         |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian, Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora, RHEL, CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch, Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

Los cuatro instalan `tcping` y su autocompletado del shell. Usa `yum` si `dnf` no está instalado.

</details>

<details>
<summary><b>Instalación manual, Nix, Docker, x-cmd y compilación desde el código fuente</b></summary>

**Windows (manual):** extrae el archivo zip de la [página de versiones](https://github.com/pouriyajamshidi/tcping/releases/latest/) y pon `tcping.exe` en una carpeta de tu `PATH` (por ejemplo `C:\Windows\System32`).

**BSD / Linux (manual):**

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix:**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # ejecutar sin instalar
nix profile install github:pouriyajamshidi/tcping         # instalar con el autocompletado
```

**Docker:**

```bash
docker pull pouriyajamshidi/tcping:latest
# o desde el registro de contenedores de GitHub
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd:**

```bash
x tcping example.com 80   # ejecutar directamente sin instalar
```

**Compilar desde el código fuente:**

```bash
make build   # deja el binario en build/
```

</details>

<details>
<summary><b>Autocompletado del shell (bash, zsh, fish, PowerShell)</b></summary>

Homebrew, Nix y los paquetes de Linux instalan el autocompletado por ti. Si no, genéralo con `--completions <shell>` y reinicia tu shell:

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
- **PowerShell** (las opciones de un solo guion necesitan PowerShell 7):
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## Uso

Dale a **tcping** un destino y un puerto para empezar a sondear:

```bash
tcping www.example.com 443
tcping www.example.com:443          # host:puerto también funciona
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # pon los corchetes de IPv6 entre comillas para tu shell
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # TCP explícito
```

Opciones comunes:

```bash
tcping www.example.com 443 -c 5            # parar tras 5 sondeos
tcping www.example.com 443 -i 2 -t 5       # intervalo de 2 s, tiempo de espera de 5 s
tcping www.example.com 443 -I eth2         # sondear desde una interfaz concreta
tcping www.example.com 443 -4              # forzar IPv4 (o -6 para IPv6)
tcping www.example.com 443 -D              # añadir marcas de tiempo
tcping www.example.com 443 -r 5            # volver a resolver el DNS tras 5 fallos
```

Formatos de salida:

```bash
tcping www.example.com 443 -j              # JSON (añade --pretty para darle formato)
tcping www.example.com 443 --no-color      # texto plano
tcping www.example.com 443 --csv out.csv   # archivo CSV
tcping www.example.com 443 --sqlite out.db # base de datos sqlite3
```

Con Docker:

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> Pulsa la tecla `Enter` mientras tcping está en marcha para mostrar las estadísticas actuales sin detenerlo.

Igual que `ping`, **tcping** termina con `0` si al menos un sondeo tuvo éxito y con `1` si no lo tuvo ninguno, así que puedes usarlo en scripts: `tcping -c 1 www.example.com 443 && echo up`.

### HTTP(S)

Dale una URL para sondear por HTTP(S). Por defecto, tcping solo lee las cabeceras de la respuesta, no el cuerpo, y usa el puerto `80` o `443` salvo que indiques otro:

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # detalles y tiempos de HTTP/TLS
tcping https://self-signed.example.com --insecure   # omitir la comprobación del certificado
tcping https://www.example.com --full-page -v       # medir la descarga de la página entera
```

### Proxies

Usa `--proxy` para enviar los sondeos TCP y HTTP(S) a través de un proxy `http://`, `https://`, `socks5://` o `socks5h://`. Las variables de entorno de proxy (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`) se ignoran.

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

También puedes abrir un proxy SOCKS5 rápido por SSH con `ssh -D 1080 bastion.example.com`.

El proxy resuelve él mismo el nombre de host del destino, así que `-r` y `--resolve-every-probe` no se pueden usar con `--proxy`, mientras que `-4`, `-6`, `--dns-server` e `--insecure` se aplican a la conexión al proxy. Los sondeos UDP no usan proxies.

### UDP

Como UDP no tiene negociación, un sondeo solo tiene éxito si el otro lado responde. Ejecuta `--udp-server` en la máquina de destino para que devuelva los sondeos:

```bash
# en la máquina de destino
tcping --udp-server 0.0.0.0 9999

# en la máquina que sondea
tcping udp://target.example.com 9999 -v
```

Con `-v`, cada respuesta muestra el número de su sondeo, así que puedes ver qué paquetes se perdieron. Los puertos rechazados informan de `port unreachable` en Linux, macOS y BSD (en Windows, Go oculta ese error, así que los sondeos rechazados agotan el tiempo de espera).

### Enviar el JSON a un servidor

Usa `--json-url` para enviar con `POST` cada evento JSON a un endpoint HTTP en cuanto ocurre (no hace falta añadir `-j`). Ejecuta `--json-server` en la máquina que recoge si quieres un receptor integrado que imprima los eventos en `stdout`:

```bash
# en la máquina que recoge
tcping --json-server 0.0.0.0 8000 > events.jsonl

# en la máquina que sondea
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

Si el colector está caído o devuelve un 5xx/429, tcping sigue sondeando y guarda por defecto hasta `10.000` eventos sin enviar (se cambia con `--max-unsent`).

### Métricas (OTLP e InfluxDB)

Envía los sondeos y estadísticas periódicas como métricas a Prometheus, Grafana Alloy, el OpenTelemetry Collector o InfluxDB:

```bash
# OTLP a Prometheus (arrancado con --web.enable-otlp-receiver)
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP a Alloy / OpenTelemetry Collector (con una cabecera de autenticación opcional)
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 o v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

Cada máquina se identifica con la etiqueta `source` (por defecto su nombre de host, o indica `--source-label`). Consulta [docs/observability](../observability/README.md) para ver todos los nombres de las métricas, las consultas y entornos de Grafana listos para usar.

---

## Opciones

Las opciones pueden ir antes o después del destino, con uno o dos guiones (`-c 5` y `--c 5` son lo mismo). Ejecuta `tcping -h` para ver el texto de ayuda completo.

### Sondeo

| Opción          | Por defecto      | Descripción                                                              |
| --------------- | ---------------- | ------------------------------------------------------------------------ |
| `-c <n>`        | sin límite       | Parar tras `<n>` sondeos                                                 |
| `-i <seconds>`  | `1`              | Intervalo entre sondeos (se admiten decimales, por ejemplo `0.5`)        |
| `-t <seconds>`  | `1` (`3` HTTP/S) | Tiempo de espera por sondeo (`0` para infinito)                          |
| `-4`            |                  | Forzar IPv4                                                              |
| `-6`            |                  | Forzar IPv6                                                              |
| `-I <name\|IP>` |                  | Nombre o dirección IP de la interfaz de origen para los sondeos y el DNS |
| `--proxy <URL>` |                  | URL del proxy para TCP y HTTP(S) (`http`, `https`, `socks5`, `socks5h`)  |

> [!TIP]
> Sin `-4` ni `-6`, tcping elige automáticamente una familia de direcciones alcanzable. Con `-I`, manda la familia de direcciones de la interfaz.

### Resolución de nombres

| Opción                    | Por defecto    | Descripción                                                                  |
| ------------------------- | -------------- | ---------------------------------------------------------------------------- |
| `-r <n>`                  | nunca          | Volver a resolver el nombre de host tras `<n>` fallos seguidos               |
| `--resolve-every-probe`   |                | Resolver el nombre de host antes de cada sondeo (tiene prioridad sobre `-r`) |
| `--dns-server <IP>`       | el del sistema | Servidor DNS propio (`IP`, `IP:port` o `[IPv6]:port`)                        |
| `--dns-timeout <seconds>` | `2`            | Tiempo de espera de la consulta DNS (`0` para infinito)                      |

### HTTP(S)

| Opción         | Por defecto | Descripción                                                                               |
| -------------- | ----------- | ----------------------------------------------------------------------------------------- |
| `--insecure`   |             | Omitir la comprobación del certificado TLS en destinos y proxies `https://`               |
| `--full-page`  |             | Descargar todo el cuerpo de la respuesta HTTP(S) (los archivos enlazados no se descargan) |

### Salida en el terminal

| Opción                  | Por defecto | Descripción                                                              |
| ----------------------- | ----------- | ------------------------------------------------------------------------ |
| `-v`                    |             | Mostrar más detalles de HTTP(S) (TLS, tiempos) y UDP (número del sondeo) |
| `-D`                    |             | Mostrar una marca de tiempo en cada sondeo                               |
| `--show-source-address` |             | Mostrar la IP y el puerto de origen usados en cada sondeo                |
| `--failures-only`       |             | Mostrar solo los sondeos fallidos (los correctos se siguen contando)     |
| `--no-stats`            |             | No mostrar las estadísticas al salir (`Enter` las sigue mostrando)       |
| `--no-color`            |             | Desactivar la salida en color                                            |

### Salida a archivo y JSON

| Opción               | Por defecto | Descripción                                                               |
| -------------------- | ----------- | ------------------------------------------------------------------------- |
| `-j`                 |             | Salida en JSON                                                            |
| `--pretty`           |             | Dar formato legible al JSON (necesita `-j` o `--json-url`)                |
| `--json-url <URL>`   |             | Enviar cada evento JSON con `POST` a un servidor HTTP                     |
| `--csv <file>`       |             | Guardar los sondeos en CSV (las estadísticas llevan el sufijo `_stats`)   |
| `--csv-no-timestamp` |             | Omitir el sufijo de fecha y hora en el nombre de archivo de `--csv`       |
| `--sqlite <file>`    |             | Guardar la salida en una base de datos sqlite3 (no disponible en Windows) |

### Métricas

| Opción                       | Por defecto    | Descripción                                                                                    |
| ---------------------------- | -------------- | ---------------------------------------------------------------------------------------------- |
| `--otlp <URL>`               |                | Enviar métricas a un endpoint HTTP de OTLP                                                     |
| `--otlp-header <header>`     |                | Cabecera OTLP extra, como `"Name: value"` (o define `OTLP_HEADER`)                             |
| `--influxdb <URL>`           |                | Escribir las métricas en un servidor InfluxDB v2 o v3                                          |
| `--influxdb-org <org>`       |                | Organización de InfluxDB (obligatoria con `--influxdb`)                                        |
| `--influxdb-bucket <bucket>` |                | Bucket de InfluxDB (obligatorio con `--influxdb`)                                              |
| `--influxdb-token <token>`   |                | Token de la API de InfluxDB (obligatorio con `--influxdb`; o define `INFLUXDB_TOKEN`)          |
| `--stats-interval <seconds>` | `10`           | Cada cuánto enviar las estadísticas a OTLP o InfluxDB                                          |
| `--send-interval <seconds>`  | `5`            | Espera máxima antes de enviar métricas a OTLP o InfluxDB, un lote lleno se envía antes         |
| `--max-unsent <n>`           | `10000`        | Máximo de resultados guardados cuando el servidor remoto está caído (`--json-url`/OTLP/Influx) |
| `--source-label <name>`      | nombre de host | Nombre de la máquina que llevan los eventos JSON y las métricas enviadas                       |

> [!NOTE]
> - Las estadísticas se envían junto con un sondeo, así que un `-i` largo las retrasa.
> - `--max-unsent` ocupa hasta unos 5 MB de memoria por cada `10.000` resultados. Auméntalo para cubrir caídas más largas, o se pueden perder los resultados más antiguos.

### Escucha

| Opción          | Por defecto | Descripción                                                            |
| --------------- | ----------- | ---------------------------------------------------------------------- |
| `--udp-server`  |             | Escuchar y devolver los datagramas UDP (no sondea)                     |
| `--json-server` |             | Escuchar e imprimir los eventos de `--json-url` que llegan (no sondea) |

### General

| Opción                  | Por defecto | Descripción                                                      |
| ----------------------- | ----------- | ---------------------------------------------------------------- |
| `-h`                    |             | Mostrar la ayuda y salir                                         |
| `--version`             |             | Mostrar la versión y salir                                       |
| `-u`                    |             | Buscar actualizaciones y salir                                   |
| `--completions <shell>` |             | Imprimir el autocompletado (`bash`, `zsh`, `fish`, `powershell`) |

---

## Contribuir

¡Los pull requests y los informes de errores son bienvenidos! Issues abiertos: ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg).

Consulta [CONTRIBUTING.md](../../CONTRIBUTING.md) para saber cómo ejecutar las comprobaciones, probar con pérdida de paquetes y latencia simuladas y abrir un pull request.

## Ayuda al proyecto

Si tcping te resulta útil, puedes compartirlo o apoyar el proyecto:

- Invítame a un café: [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub Sponsors: [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### Patrocinadores

¿Usas tcping en el trabajo? [Patrocina en el nivel de empresa](https://github.com/sponsors/pouriyajamshidi) para que el logotipo de tu empresa aparezca aquí.

## Licencia

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
