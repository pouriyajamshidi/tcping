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

`ICMP` 대신 `TCP`, `UDP`, `HTTP(S)`를 사용하는 크로스 플랫폼 ping 프로그램으로, Linux의 ping 유틸리티에서 영감을 받았습니다.

tcping이 시간을 절약해 준다면 [프로젝트 후원하기](https://github.com/sponsors/pouriyajamshidi)를 고려해 보세요.

> [!TIP]
> 이 문서는 [English](../../README.md), [中文](README.cn.md), [日本語](README.ja.md), [فارسی](README.fa.md), [Deutsch](README.de.md), [Français](README.fr.md), [Nederlands](README.nl.md), [Español](README.es.md)로도 볼 수 있습니다.

- `ICMP`가 차단되어 있을 때 `ping`처럼 동작하며, `TCP`, `HTTP(S)`, `UDP`로 프로브합니다.
- 패킷 손실률, 지연 시간 통계(최솟값, 평균값, 최댓값, 표준 편차), 가장 긴 가동 시간과 중단 시간을 보고합니다.
- `Enter` 키를 누르면 프로그램을 멈추지 않고 언제든지 통계를 출력합니다.
- **컬러**, **일반 텍스트**, **JSON**, **CSV**, **sqlite3**로 출력하거나, 메트릭을 **OTLP**(Prometheus, Grafana Alloy, OpenTelemetry Collector)와 **InfluxDB**로 보냅니다.
- `HTTP(S)` 상태 코드, TLS 버전과 암호 스위트, 인증서 만료일, 그리고 연결, TLS, 첫 바이트까지의 시간을 살펴봅니다.
- 실패한 뒤(`-r`)나 모든 프로브마다(`--resolve-every-probe`) 호스트 이름을 다시 해석하고 조회에 걸린 시간을 보여 줍니다. DNS 로드 밸런싱과 GSLB를 테스트하는 데 유용합니다.
- 출발 인터페이스, 타임아웃, 간격, DNS 서버, 프록시, 그리고 `IPv4`나 `IPv6`를 고를 수 있습니다.
- 실행 중 발생한 모든 _성공_ 및 _실패_ 이벤트에 대한 자세한 보고서를 제공합니다.
- 사용 가능한 플래그와 인터페이스에 대한 자동 완성을 지원합니다.

---

## 목차

- [데모](#데모)
- [다운로드 및 설치](#다운로드-및-설치)
- [사용법](#사용법)
- [플래그](#플래그)
- [기여하기](#기여하기)
- [프로젝트 돕기](#프로젝트-돕기)
- [라이선스](#라이선스)

---

## 데모

### 기본 사용법

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>클릭하여 더 많은 데모 보기</b></summary>

### 타임스탬프가 있는 IPv4 프로브(`-D -4`)

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### 일반 텍스트 출력, Enter를 누를 때만 통계 표시(`--no-color --no-stats`)

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### 호스트 이름 조회 재시도(`-r`)

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### JSON 출력(`-j --pretty`)

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### JSON을 수집기로 스트리밍(`--json-url --json-server`)

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### 호스트 이름 해석 시간(`--resolve-every-probe`)

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### 출발 인터페이스(`-I`)

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### HTTP(S) 프로브

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### HTTP(S) 프로브 상세 정보(`-v`)

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### 인증서 검증 건너뛰기(`--insecure`)

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### 프록시를 통한 프로브(`--proxy`)

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### UDP 서버에 대한 UDP 프로브(`--udp-server`)

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### 실패한 프로브만 표시(`--failures-only`)

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## 다운로드 및 설치

| 플랫폼         | 설치 방법                                                                                     |
| -------------- | --------------------------------------------------------------------------------------------- |
| Windows        | `winget install pj.tcping`                                                                    |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                     |
| Linux          | [패키지 저장소](#linux-패키지-저장소), 한 줄 설치, 또는 아래의 패키지 파일                    |
| BSD            | [릴리스 페이지](https://github.com/pouriyajamshidi/tcping/releases/latest/)의 빌드된 바이너리 |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                           |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                       |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                      |

모든 플랫폼과 아키텍처용 정적 바이너리는 [릴리스 페이지](https://github.com/pouriyajamshidi/tcping/releases/latest/)에 있습니다.

> [!NOTE]
> Windows에서는 `--sqlite`를 지원하지 않으며, Windows Defender가 잘못 탐지할 수 있습니다(Go 바이너리에서는 흔한 일입니다. [Go FAQ](https://go.dev/doc/faq#virus)를 참고하세요).

### Linux 패키지 저장소

저장소를 추가하면 패키지 관리자가 설치와 업데이트를 맡아 줍니다.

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
> 현재 AUR 가입이 닫혀 있어 AUR 패키지는 아직 게시되지 않았습니다. 그때까지는 `.pkg.tar.zst` 패키지 파일이나 한 줄 설치를 사용하세요.

<details>
<summary><b>Linux 한 줄 설치</b></summary>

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
<summary><b>Linux 패키지 파일(.deb, .rpm, .pkg.tar.zst, .apk)</b></summary>

[릴리스 페이지](https://github.com/pouriyajamshidi/tcping/releases/latest/)에서 사용 중인 배포판의 패키지를 내려받으세요(ARM에서는 `amd64`를 `arm64`로 바꾸세요).

| 배포판               | 패키지                     | 설치                                                |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian, Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora, RHEL, CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch, Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

네 가지 모두 `tcping`과 Shell 자동 완성을 함께 설치합니다. `dnf`가 없다면 `yum`을 사용하세요.

</details>

<details>
<summary><b>수동 설치, Nix, Docker, x-cmd, 소스에서 빌드하기</b></summary>

**Windows(수동)**: [릴리스 페이지](https://github.com/pouriyajamshidi/tcping/releases/latest/)에서 받은 zip 파일의 압축을 풀고 `tcping.exe`를 `PATH`에 있는 폴더(예: `C:\Windows\System32`)에 넣으세요.

**BSD / Linux(수동)**:

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix:**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # 설치 없이 실행
nix profile install github:pouriyajamshidi/tcping         # 자동 완성과 함께 설치
```

**Docker:**

```bash
docker pull pouriyajamshidi/tcping:latest
# 또는 GitHub 컨테이너 레지스트리에서
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd:**

```bash
x tcping example.com 80   # 설치 없이 바로 실행
```

**소스에서 빌드하기:**

```bash
make build   # 바이너리는 build/에 만들어집니다
```

</details>

<details>
<summary><b>Shell 자동 완성(bash, zsh, fish, PowerShell)</b></summary>

Homebrew, Nix, Linux 패키지는 자동 완성을 알아서 설치합니다. 그렇지 않다면 `--completions <shell>`로 생성한 뒤 shell을 다시 시작하세요.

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
- **PowerShell**(대시 하나짜리 플래그는 PowerShell 7이 필요합니다):
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## 사용법

**tcping**에 대상과 포트를 주면 프로브를 시작합니다.

```bash
tcping www.example.com 443
tcping www.example.com:443          # 호스트:포트 형식도 됩니다
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # shell을 위해 IPv6 대괄호를 따옴표로 감쌉니다
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # TCP를 명시
```

자주 쓰는 옵션:

```bash
tcping www.example.com 443 -c 5            # 프로브 5번 후 중지
tcping www.example.com 443 -i 2 -t 5       # 간격 2초, 타임아웃 5초
tcping www.example.com 443 -I eth2         # 지정한 인터페이스에서 프로브
tcping www.example.com 443 -4              # IPv4 강제(IPv6는 -6)
tcping www.example.com 443 -D              # 타임스탬프 추가
tcping www.example.com 443 -r 5            # 5번 실패하면 DNS를 다시 해석
```

출력 형식:

```bash
tcping www.example.com 443 -j              # JSON(--pretty를 붙이면 보기 좋게 정리)
tcping www.example.com 443 --no-color      # 일반 텍스트
tcping www.example.com 443 --csv out.csv   # CSV 파일
tcping www.example.com 443 --sqlite out.db # sqlite3 데이터베이스
```

Docker 사용:

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> tcping이 실행 중일 때 `Enter` 키를 누르면 멈추지 않고 현재 통계를 출력합니다.

`ping`처럼 **tcping**은 프로브가 하나라도 성공하면 `0`으로, 하나도 성공하지 못하면 `1`로 종료하므로 스크립트에서 쓸 수 있습니다. 예: `tcping -c 1 www.example.com 443 && echo up`

### HTTP(S)

URL을 주면 HTTP(S)로 프로브합니다. 기본적으로 tcping은 본문이 아닌 응답 헤더만 읽으며, 다른 포트를 지정하지 않으면 `80` 또는 `443` 포트를 씁니다.

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # HTTP/TLS 상세 정보와 시간
tcping https://self-signed.example.com --insecure   # 인증서 검사 건너뛰기
tcping https://www.example.com --full-page -v       # 페이지 전체를 내려받는 시간 측정
```

### 프록시

`--proxy`를 쓰면 TCP와 HTTP(S) 프로브를 `http://`, `https://`, `socks5://`, `socks5h://` 프록시를 통해 보냅니다. 프록시 환경 변수(`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY`)는 무시됩니다.

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

`ssh -D 1080 bastion.example.com`으로 SSH를 통한 SOCKS5 프록시를 간단히 열 수도 있습니다.

프록시가 대상의 호스트 이름을 직접 해석하므로 `-r`과 `--resolve-every-probe`는 `--proxy`와 함께 쓸 수 없으며, `-4`, `-6`, `--dns-server`, `--insecure`는 프록시 연결에 적용됩니다. UDP 프로브는 프록시를 쓰지 않습니다.

### UDP

UDP에는 핸드셰이크가 없으므로 상대가 응답해야만 프로브가 성공합니다. 대상 컴퓨터에서 `--udp-server`를 실행하면 프로브를 그대로 돌려보냅니다.

```bash
# 대상 컴퓨터에서
tcping --udp-server 0.0.0.0 9999

# 프로브하는 컴퓨터에서
tcping udp://target.example.com 9999 -v
```

`-v`를 붙이면 각 응답에 프로브 번호가 표시되므로 유실된 패킷을 찾을 수 있습니다. 거부된 포트는 Linux, macOS, BSD에서 `port unreachable`로 보고됩니다(Windows에서는 Go가 이 오류를 숨기므로, 거부된 프로브는 대신 타임아웃됩니다).

### JSON을 서버로 스트리밍하기

`--json-url`을 주면 모든 JSON 이벤트가 발생하는 대로 HTTP 엔드포인트로 `POST`됩니다(`-j`를 함께 줄 필요는 없습니다). 이벤트를 `stdout`으로 출력하는 내장 수신기가 필요하면 수집하는 컴퓨터에서 `--json-server`를 실행하세요.

```bash
# 수집하는 컴퓨터에서
tcping --json-server 0.0.0.0 8000 > events.jsonl

# 프로브하는 컴퓨터에서
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

수집기가 다운되었거나 5xx/429를 반환해도 tcping은 프로브를 계속하고, 기본적으로 보내지 못한 이벤트를 최대 `10,000`개까지 보관합니다(`--max-unsent`로 바꿀 수 있습니다).

### 메트릭(OTLP와 InfluxDB)

프로브와 주기적인 통계를 메트릭으로 Prometheus, Grafana Alloy, OpenTelemetry Collector, InfluxDB에 보냅니다.

```bash
# OTLP로 Prometheus에 전송(--web.enable-otlp-receiver로 시작)
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP로 Alloy / OpenTelemetry Collector에 전송(인증 헤더는 선택 사항)
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB v2 또는 v3
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

각 컴퓨터는 `source` 레이블로 자신을 식별합니다(기본값은 호스트 이름이며, `--source-label`로 지정할 수 있습니다). 모든 메트릭 이름, 쿼리, 바로 실행할 수 있는 Grafana 환경은 [docs/observability](../observability/README.md)를 참고하세요.

---

## 플래그

플래그는 대상의 앞이나 뒤에 줄 수 있고, 대시는 하나든 둘이든 상관없습니다(`-c 5`와 `--c 5`는 같습니다). 전체 도움말은 `tcping -h`로 볼 수 있습니다.

### 프로브

| 플래그          | 기본값            | 설명                                                             |
| --------------- | ----------------- | ---------------------------------------------------------------- |
| `-c <n>`        | 제한 없음         | `<n>`번 프로브한 뒤 중지                                         |
| `-i <seconds>`  | `1`               | 프로브 사이의 간격(소수 허용, 예: `0.5`)                         |
| `-t <seconds>`  | `1`(HTTP/S는 `3`) | 프로브당 타임아웃(`0`은 무제한)                                  |
| `-4`            |                   | IPv4 강제                                                        |
| `-6`            |                   | IPv6 강제                                                        |
| `-I <name\|IP>` |                   | 프로브와 DNS에 쓸 출발 인터페이스 이름 또는 IP 주소              |
| `--proxy <URL>` |                   | TCP와 HTTP(S)용 프록시 URL(`http`, `https`, `socks5`, `socks5h`) |

> [!TIP]
> `-4`나 `-6`을 지정하지 않으면 tcping이 도달할 수 있는 주소 체계를 자동으로 고릅니다. `-I`를 쓰면 그 인터페이스의 주소 체계가 우선합니다.

### 이름 해석

| 플래그                    | 기본값        | 설명                                                        |
| ------------------------- | ------------- | ----------------------------------------------------------- |
| `-r <n>`                  | 안 함         | 연속으로 `<n>`번 실패하면 호스트 이름을 다시 해석           |
| `--resolve-every-probe`   |               | 모든 프로브 전에 호스트 이름을 해석(`-r`보다 우선)          |
| `--dns-server <IP>`       | 시스템 설정값 | 사용자 지정 DNS 서버(`IP`, `IP:port` 또는 `[IPv6]:port`)    |
| `--dns-timeout <seconds>` | `2`           | DNS 조회 타임아웃(`0`은 무제한)                             |

### HTTP(S)

| 플래그         | 기본값 | 설명                                                           |
| -------------- | ------ | -------------------------------------------------------------- |
| `--insecure`   |        | `https://` 대상과 프록시의 TLS 인증서 검사 건너뛰기            |
| `--full-page`  |        | HTTP(S) 응답 본문 전체를 내려받기(링크된 파일은 가져오지 않음) |

### 터미널 출력

| 플래그                  | 기본값 | 설명                                                        |
| ----------------------- | ------ | ----------------------------------------------------------- |
| `-v`                    |        | HTTP(S)(TLS, 시간)와 UDP(프로브 번호)의 추가 상세 정보 표시 |
| `-D`                    |        | 각 프로브에 타임스탬프 표시                                 |
| `--show-source-address` |        | 각 프로브에 사용한 출발지 IP와 포트 표시                    |
| `--failures-only`       |        | 실패한 프로브만 출력(성공한 프로브도 계속 집계됨)           |
| `--no-stats`            |        | 종료할 때 통계 요약을 생략(`Enter`를 누르면 여전히 표시됨)  |
| `--no-color`            |        | 컬러 출력 끄기                                              |

### 파일 및 JSON 출력

| 플래그               | 기본값 | 설명                                                            |
| -------------------- | ------ | --------------------------------------------------------------- |
| `-j`                 |        | JSON으로 출력                                                   |
| `--pretty`           |        | JSON을 보기 좋게 정리(`-j` 또는 `--json-url` 필요)              |
| `--json-url <URL>`   |        | 각 JSON 이벤트를 HTTP 서버로 `POST`                             |
| `--csv <file>`       |        | 프로브를 CSV로 저장(통계 파일에는 `_stats` 접미사가 붙음)       |
| `--csv-no-timestamp` |        | `--csv` 파일 이름에서 날짜/시간 접미사 생략                     |
| `--sqlite <file>`    |        | 출력을 sqlite3 데이터베이스에 저장(Windows에서는 사용 불가)     |

### 메트릭

| 플래그                       | 기본값      | 설명                                                                          |
| ---------------------------- | ----------- | ----------------------------------------------------------------------------- |
| `--otlp <URL>`               |             | 메트릭을 OTLP HTTP 엔드포인트로 전송                                          |
| `--otlp-header <header>`     |             | 추가 OTLP 헤더, `"Name: value"` 형식(또는 `OTLP_HEADER` 설정)                 |
| `--influxdb <URL>`           |             | 메트릭을 InfluxDB v2 또는 v3 서버에 기록                                      |
| `--influxdb-org <org>`       |             | InfluxDB 조직(`--influxdb`와 함께 쓸 때 필수)                                 |
| `--influxdb-bucket <bucket>` |             | InfluxDB 버킷(`--influxdb`와 함께 쓸 때 필수)                                 |
| `--influxdb-token <token>`   |             | InfluxDB API 토큰(`--influxdb`와 함께 쓸 때 필수, 또는 `INFLUXDB_TOKEN` 설정) |
| `--stats-interval <seconds>` | `10`        | OTLP나 InfluxDB로 통계 요약을 보내는 주기                                     |
| `--send-interval <seconds>`  | `5`         | OTLP나 InfluxDB로 보내기 전 최대 대기 시간, 배치가 차면 더 일찍 보냄          |
| `--max-unsent <n>`           | `10000`     | 원격 서버가 다운된 동안 보관할 최대 결과 수(`--json-url`/OTLP/Influx)         |
| `--source-label <name>`      | 호스트 이름 | JSON 이벤트와 원격 메트릭에 붙는 컴퓨터 이름                                  |

> [!NOTE]
> - 통계는 프로브와 함께 전송되므로 `-i`가 길면 늦어집니다.
> - `--max-unsent`는 결과 `10,000`개당 최대 약 5 MB의 메모리를 씁니다. 더 긴 장애에 대비하려면 값을 늘리세요. 그러지 않으면 가장 오래된 결과부터 버려질 수 있습니다.

### 수신 대기

| 플래그          | 기본값 | 설명                                                            |
| --------------- | ------ | --------------------------------------------------------------- |
| `--udp-server`  |        | 기다리다가 UDP 데이터그램을 그대로 돌려보냄(프로브하지 않음)    |
| `--json-server` |        | 기다리다가 들어오는 `--json-url` 이벤트를 출력(프로브하지 않음) |

### 일반

| 플래그                  | 기본값 | 설명                                                         |
| ----------------------- | ------ | ------------------------------------------------------------ |
| `-h`                    |        | 도움말을 보여 주고 종료                                      |
| `--version`             |        | 버전을 보여 주고 종료                                        |
| `-u`                    |        | 업데이트를 확인하고 종료                                     |
| `--completions <shell>` |        | 자동 완성 스크립트 출력(`bash`, `zsh`, `fish`, `powershell`) |

---

## 기여하기

풀 리퀘스트와 버그 신고를 환영합니다! 열린 이슈: ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg)

검사를 실행하고, 패킷 손실과 지연을 흉내 내어 테스트하고, 풀 리퀘스트를 여는 방법은 [CONTRIBUTING.md](../../CONTRIBUTING.md)를 참고하세요.

## 프로젝트 돕기

tcping이 유용하다면 주변에 공유하거나 프로젝트를 후원해 주세요.

- 커피 한 잔 사 주기: [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub 스폰서: [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### 스폰서

직장에서 tcping을 사용하고 계신가요? [기업 등급으로 후원](https://github.com/sponsors/pouriyajamshidi)하시면 여기에 회사 로고를 표시해 드립니다.

## 라이선스

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
