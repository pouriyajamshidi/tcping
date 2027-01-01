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

یک برنامه‌ی ping چندسکویی که به جای `ICMP` از `TCP`، `UDP` یا `HTTP(S)` استفاده می‌کند و از ابزار ping در لینوکس الهام گرفته است.

اگر tcping در وقت شما صرفه‌جویی می‌کند، [حمایت مالی از پروژه](https://github.com/sponsors/pouriyajamshidi) را در نظر بگیرید.

> [!TIP]
> این سند به زبان‌های [English](../../README.md)، [中文](README.cn.md)، [日本語](README.ja.md)، [한국어](README.ko.md)، [Deutsch](README.de.md)، [Français](README.fr.md)، [Nederlands](README.nl.md) و [Español](README.es.md) هم موجود است.

- وقتی `ICMP` مسدود است مانند `ping` کار می‌کند و از طریق `TCP`، `HTTP(S)` یا `UDP` بررسی می‌کند.
- درصد از دست رفتن بسته‌ها، آمار تأخیر (کمینه، میانگین، بیشینه، انحراف معیار) و طولانی‌ترین زمان فعال بودن و قطعی را گزارش می‌دهد.
- با فشردن کلید `Enter` در هر لحظه آمار را چاپ می‌کند، بدون اینکه برنامه متوقف شود.
- خروجی را به‌صورت **رنگی**، **ساده**، **JSON**، **CSV** یا **sqlite3** می‌دهد، یا metricها را به **OTLP** (مانند Prometheus، Grafana Alloy و OpenTelemetry Collector) و **InfluxDB** می‌فرستد.
- کد وضعیت `HTTP(S)`، نسخه‌ی TLS و cipher، تاریخ انقضای گواهی و زمان‌های اتصال، TLS و اولین بایت را بررسی می‌کند.
- نام میزبان را پس از شکست‌ها (`-r`) یا در هر probe (`--resolve-every-probe`) دوباره resolve می‌کند و زمان هر جستجو را نشان می‌دهد. برای آزمایش توزیع بار DNS و GSLB مفید است.
- به شما اجازه می‌دهد رابط مبدأ، timeout، فاصله‌ی زمانی، سرور DNS، proxy و `IPv4` یا `IPv6` را انتخاب کنید.
- گزارش دقیقی از تمام رویدادهای _موفق_ و _ناموفق_ در طول اجرا ارائه می‌دهد.
- تکمیل خودکار برای پارامترها و رابط‌های شبکه‌ی موجود.

---

## فهرست مطالب

- [دموها](#دموها)
- [دانلود و نصب](#دانلود-و-نصب)
- [استفاده](#استفاده)
- [پارامترها](#پارامترها)
- [مشارکت](#مشارکت)
- [حمایت از پروژه](#حمایت-از-پروژه)
- [مجوز](#مجوز)

---

## دموها

### استفاده‌ی پایه

![tcping](../Images/gifs/tcping.gif)

<details>
<summary><b>برای دیدن دموهای بیشتر کلیک کنید</b></summary>

### probeهای زمان‌دار روی IPv4 (`-D -4`)

![tcping timestamp example](../Images/gifs/tcping_timestamp.gif)

---

### خروجی ساده، آمار فقط با فشردن Enter (`--no-color --no-stats`)

![tcping plain output example](../Images/gifs/tcping_plain.gif)

---

### تلاش دوباره برای resolve کردن نام میزبان (`-r`)

![tcping resolve example](../Images/gifs/tcping_resolve.gif)

---

### خروجی JSON (`-j --pretty`)

![tcping json example](../Images/gifs/tcping_json_pretty.gif)

---

### ارسال زنده‌ی JSON به یک collector (`--json-url --json-server`)

![tcping JSON streaming example](../Images/gifs/tcping_json_stream.gif)

---

### زمان resolve کردن نام میزبان (`--resolve-every-probe`)

![tcping resolution timing example](../Images/gifs/tcping_dns_timing.gif)

---

### رابط مبدأ (`-I`)

![tcping interface example](../Images/gifs/tcping_interface.gif)

---

### probeهای HTTP(S)

![tcping HTTP example](../Images/gifs/tcping_http.gif)

---

### جزئیات probeهای HTTP(S) (`-v`)

![tcping HTTP verbose example](../Images/gifs/tcping_http_verbose.gif)

---

### نادیده گرفتن بررسی گواهی (`--insecure`)

![tcping skip TLS example](../Images/gifs/tcping_skip_tls.gif)

---

### probeها از طریق proxy (`--proxy`)

![tcping proxy example](../Images/gifs/tcping_proxy.gif)

---

### probeهای UDP به یک سرور UDP (`--udp-server`)

![tcping UDP example](../Images/gifs/tcping_udp.gif)

---

### فقط probeهای ناموفق (`--failures-only`)

![tcping failures only example](../Images/gifs/tcping_failures_only.gif)

</details>

---

## دانلود و نصب

| سکو            | نصب                                                                                                          |
| -------------- | ------------------------------------------------------------------------------------------------------------ |
| Windows        | `winget install pj.tcping`                                                                                   |
| macOS          | `brew install pouriyajamshidi/tap/tcping`                                                                    |
| Linux          | [مخازن بسته](#مخازن-بسته-لینوکس)، نصب با یک خط، یا فایل‌های بسته در پایین                                     |
| BSD            | فایل اجرایی از پیش ساخته شده از [صفحه‌ی انتشارها](https://github.com/pouriyajamshidi/tcping/releases/latest/) |
| Nix            | `nix profile install github:pouriyajamshidi/tcping`                                                          |
| Docker         | `docker run -it pouriyajamshidi/tcping example.com 443`                                                      |
| Go (`1.27.5+`) | `go install github.com/pouriyajamshidi/tcping/v3@latest`                                                     |

فایل‌های اجرایی ایستا برای همه‌ی سکوها و معماری‌ها در [صفحه‌ی انتشارها](https://github.com/pouriyajamshidi/tcping/releases/latest/) قرار دارند.

> [!NOTE]
> روی ویندوز `--sqlite` پشتیبانی نمی‌شود و ممکن است Windows Defender هشدار اشتباه بدهد (برای برنامه‌های Go رایج است؛ [پرسش‌های متداول Go](https://go.dev/doc/faq#virus) را ببینید).

### مخازن بسته لینوکس

با افزودن مخزن، مدیر بسته‌ی شما نصب و به‌روزرسانی را انجام می‌دهد.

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
> بسته‌ی AUR هنوز منتشر نشده، چون ثبت‌نام در AUR فعلا بسته است. تا آن زمان از فایل بسته‌ی `.pkg.tar.zst` یا نصب با یک خط استفاده کنید.

<details>
<summary><b>نصب با یک خط در لینوکس</b></summary>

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
<summary><b>فایل‌های بسته‌ی لینوکس (.deb، .rpm، .pkg.tar.zst، .apk)</b></summary>

بسته‌ی مناسب توزیع خود را از [صفحه‌ی انتشارها](https://github.com/pouriyajamshidi/tcping/releases/latest/) دانلود کنید (روی ARM به جای `amd64` از `arm64` استفاده کنید):

| توزیع                | بسته                       | نصب                                                 |
| -------------------- | -------------------------- | --------------------------------------------------- |
| Debian, Ubuntu       | `tcping-amd64.deb`         | `sudo apt install -y ./tcping-amd64.deb`            |
| Fedora, RHEL, CentOS | `tcping-amd64.rpm`         | `sudo dnf install -y ./tcping-amd64.rpm`            |
| Arch, Manjaro        | `tcping-amd64.pkg.tar.zst` | `sudo pacman -U ./tcping-amd64.pkg.tar.zst`         |
| Alpine               | `tcping-amd64.apk`         | `sudo apk add --allow-untrusted ./tcping-amd64.apk` |

هر چهار مورد هم `tcping` و هم تکمیل خودکار شل آن را نصب می‌کنند. اگر `dnf` نصب نیست از `yum` استفاده کنید.

</details>

<details>
<summary><b>نصب دستی، Nix، Docker، x-cmd و ساختن از کد منبع</b></summary>

**ویندوز (دستی):** فایل zip را از [صفحه‌ی انتشارها](https://github.com/pouriyajamshidi/tcping/releases/latest/) بگیرید و باز کنید و `tcping.exe` را در پوشه‌ای بگذارید که در `PATH` شما هست (مثلاً `C:\Windows\System32`).

**BSD / Linux (دستی):**

```bash
curl -fLO https://github.com/pouriyajamshidi/tcping/releases/latest/download/tcping-freebsd-amd64.tar.gz &&
  tar -xf tcping-freebsd-amd64.tar.gz &&
  chmod +x tcping &&
  sudo mv tcping /usr/local/bin/
```

**Nix:**

```bash
nix run github:pouriyajamshidi/tcping -- example.com 80   # اجرا بدون نصب
nix profile install github:pouriyajamshidi/tcping         # نصب همراه با تکمیل خودکار
```

**Docker:**

```bash
docker pull pouriyajamshidi/tcping:latest
# یا از رجیستری کانتینر GitHub
docker pull ghcr.io/pouriyajamshidi/tcping:latest
```

**x-cmd:**

```bash
x tcping example.com 80   # اجرای مستقیم بدون نصب
```

**ساختن از کد منبع:**

```bash
make build   # فایل اجرایی را در build/ می‌گذارد
```

</details>

<details>
<summary><b>تکمیل خودکار شل (bash، zsh، fish، PowerShell)</b></summary>

Homebrew، Nix و بسته‌های لینوکس تکمیل خودکار را برای شما نصب می‌کنند. در غیر این صورت، آن را با `--completions <shell>` بسازید و شل خود را دوباره باز کنید:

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
- **PowerShell** (پارامترهای تک‌خط‌تیره به PowerShell 7 نیاز دارند):
  ```powershell
  New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
  Add-Content $PROFILE "tcping --completions powershell | Out-String | Invoke-Expression"
  ```

</details>

---

## استفاده

به **tcping** یک هدف و یک پورت بدهید تا probe کردن را شروع کند:

```bash
tcping www.example.com 443
tcping www.example.com:443          # قالب میزبان:پورت هم کار می‌کند
tcping 192.168.1.1:80
tcping '[2001:db8::1]:443'          # کروشه‌های IPv6 را برای شل داخل کوتیشن بگذارید
tcping https://www.example.com      # HTTP(S)
tcping udp://127.0.0.1 53           # UDP
tcping tcp://www.example.com 443    # TCP به‌طور صریح
```

گزینه‌های رایج:

```bash
tcping www.example.com 443 -c 5            # پس از ۵ probe متوقف شو
tcping www.example.com 443 -i 2 -t 5       # فاصله‌ی ۲ ثانیه، timeout برابر ۵ ثانیه
tcping www.example.com 443 -I eth2         # از یک رابط مشخص بررسی کن
tcping www.example.com 443 -4              # اجبار IPv4 (یا -6 برای IPv6)
tcping www.example.com 443 -D              # افزودن زمان به هر خط
tcping www.example.com 443 -r 5            # پس از ۵ شکست DNS را دوباره resolve کن
```

قالب‌های خروجی:

```bash
tcping www.example.com 443 -j              # JSON (برای خوانا شدن --pretty را اضافه کنید)
tcping www.example.com 443 --no-color      # متن ساده
tcping www.example.com 443 --csv out.csv   # فایل CSV
tcping www.example.com 443 --sqlite out.db # پایگاه داده‌ی sqlite3
```

با Docker:

```bash
docker run -it pouriyajamshidi/tcping:latest example.com 443
```

> [!TIP]
> در حین اجرای tcping کلید `Enter` را بفشارید تا آمار فعلی بدون متوقف شدن برنامه چاپ شود.

مانند `ping`، اگر دست‌کم یک probe موفق باشد **tcping** با کد `0` و اگر هیچ‌کدام موفق نباشد با کد `1` خارج می‌شود، پس می‌توانید آن را در اسکریپت‌ها به کار ببرید: `tcping -c 1 www.example.com 443 && echo up`.

### HTTP(S)

برای بررسی از طریق HTTP(S) یک URL بدهید. tcping به‌طور پیش‌فرض فقط headerهای پاسخ را می‌خواند، نه بدنه را، و از پورت `80` یا `443` استفاده می‌کند مگر اینکه پورت دیگری بدهید:

```bash
tcping https://www.example.com/health
tcping http://www.example.com:8080/health
tcping https://www.example.com/health -v            # جزئیات و زمان‌های HTTP/TLS
tcping https://self-signed.example.com --insecure   # رد کردن بررسی گواهی
tcping https://www.example.com --full-page -v       # اندازه‌گیری زمان دانلود کل صفحه
```

### proxyها

با `--proxy` می‌توانید probeهای TCP و HTTP(S) را از طریق یک proxy از نوع `http://`، `https://`، `socks5://` یا `socks5h://` بفرستید. متغیرهای محیطی proxy (`HTTP_PROXY`، `HTTPS_PROXY`، `NO_PROXY`) نادیده گرفته می‌شوند.

```bash
tcping https://www.example.com --proxy http://proxy.example.com:3128
tcping db.example.com 5432 --proxy socks5://user:password@127.0.0.1:1080
```

همچنین می‌توانید با `ssh -D 1080 bastion.example.com` خیلی سریع یک proxy از نوع SOCKS5 روی SSH باز کنید.

خود proxy نام میزبان هدف را resolve می‌کند، پس `-r` و `--resolve-every-probe` با proxy کار نمی‌کنند، در حالی که `-4`، `-6`، `--dns-server` و `--insecure` روی اتصال به proxy اعمال می‌شوند. probeهای UDP از proxy استفاده نمی‌کنند.

### UDP

چون UDP دست‌دهی ندارد، یک probe فقط وقتی موفق است که طرف مقابل پاسخ دهد. روی دستگاه هدف `--udp-server` را اجرا کنید تا probeها را برگرداند:

```bash
# روی دستگاه هدف
tcping --udp-server 0.0.0.0 9999

# روی دستگاهی که بررسی می‌کند
tcping udp://target.example.com 9999 -v
```

با `-v` هر پاسخ شماره‌ی probe خود را نشان می‌دهد تا بتوانید بسته‌های گم‌شده را پیدا کنید. پورت‌هایی که اتصال را رد می‌کنند روی لینوکس، macOS و BSD پیام `port unreachable` می‌دهند (روی ویندوز، Go این خطا را پنهان می‌کند، پس probeهای ردشده به جای آن timeout می‌شوند).

### ارسال زنده‌ی JSON به یک سرور

با `--json-url` هر رویداد JSON همان لحظه با `POST` به یک endpoint از نوع HTTP فرستاده می‌شود (نیازی به دادن `-j` نیست). اگر یک گیرنده‌ی داخلی می‌خواهید که رویدادها را در `stdout` چاپ کند، روی دستگاهی که جمع‌آوری می‌کند `--json-server` را اجرا کنید:

```bash
# روی دستگاهی که جمع‌آوری می‌کند
tcping --json-server 0.0.0.0 8000 > events.jsonl

# روی دستگاهی که بررسی می‌کند
tcping www.example.com 443 --json-url http://collector:8000/tcping --source-label brussels
```

اگر collector خاموش باشد یا 5xx/429 برگرداند، tcping به بررسی ادامه می‌دهد و به‌طور پیش‌فرض تا `10,000` رویداد ارسال‌نشده را نگه می‌دارد (با `--max-unsent` قابل تغییر است).

### metricها (OTLP و InfluxDB)

probeها و آمار دوره‌ای را به‌شکل metric به Prometheus، Grafana Alloy، OpenTelemetry Collector یا InfluxDB بفرستید:

```bash
# OTLP به Prometheus (که با --web.enable-otlp-receiver راه‌اندازی شده باشد)
tcping www.example.com 443 --otlp http://localhost:9090/api/v1/otlp

# OTLP به Alloy / OpenTelemetry Collector (با header احراز هویت اختیاری)
export OTLP_HEADER="Authorization: Bearer your-api-token" &&
  tcping www.example.com 443 --otlp http://localhost:4318 --source-label brussels

# InfluxDB نسخه‌ی ۲ یا ۳
export INFLUXDB_TOKEN=your-api-token &&
  tcping www.example.com 443 --influxdb http://localhost:8086 --influxdb-org home --influxdb-bucket tcping
```

هر دستگاه خودش را با برچسب `source` معرفی می‌کند (به‌طور پیش‌فرض نام میزبانش، یا `--source-label` را تنظیم کنید). برای همه‌ی نام‌های metric، پرس‌وجوها و محیط‌های آماده‌ی Grafana، [docs/observability](../observability/README.md) را ببینید.

---

## پارامترها

پارامترها را می‌توان قبل یا بعد از هدف داد، با یک یا دو خط تیره (`-c 5` و `--c 5` یکی هستند). برای متن کامل راهنما `tcping -h` را اجرا کنید.

### بررسی

| پارامتر         | پیش‌فرض                      | توضیح                                                                        |
| --------------- | --------------------------- | ---------------------------------------------------------------------------- |
| `-c <n>`        | بدون حد                     | پس از `<n>` probe متوقف شو                                                   |
| `-i <seconds>`  | `1`                         | فاصله‌ی بین probeها (عدد اعشاری مجاز است، مثلاً `0.5`)                         |
| `-t <seconds>`  | `1` (برای HTTP/S برابر `3`) | timeout هر probe (`0` یعنی بی‌نهایت)                                          |
| `-4`            |                             | اجبار IPv4                                                                   |
| `-6`            |                             | اجبار IPv6                                                                   |
| `-I <name\|IP>` |                             | نام یا آدرس IP رابط مبدأ برای probeها و DNS                                  |
| `--proxy <URL>` |                             | URL مربوط به proxy برای TCP و HTTP(S) (`http`، `https`، `socks5`، `socks5h`) |

> [!TIP]
> بدون `-4` یا `-6`، tcping خودش یک خانواده‌ی آدرس در دسترس را انتخاب می‌کند. با `-I`، خانواده‌ی آدرس همان رابط اولویت دارد.

### تبدیل نام

| پارامتر                   | پیش‌فرض       | توضیح                                                          |
| ------------------------- | ------------ | -------------------------------------------------------------- |
| `-r <n>`                  | هرگز         | پس از `<n>` شکست پشت سر هم نام میزبان را دوباره resolve کن     |
| `--resolve-every-probe`   |              | پیش از هر probe نام میزبان را resolve کن (بر `-r` اولویت دارد) |
| `--dns-server <IP>`       | سراسری سیستم | سرور DNS سفارشی (`IP`، `IP:port` یا `[IPv6]:port`)              |
| `--dns-timeout <seconds>` | `2`          | timeout جستجوی DNS (`0` یعنی بی‌نهایت)                          |

### HTTP(S)

| پارامتر        | پیش‌فرض | توضیح                                                                                  |
| -------------- | ------ | -------------------------------------------------------------------------------------- |
| `--insecure`   |        | بررسی گواهی TLS را برای هدف‌ها و proxyهای `https://` رد کن                              |
| `--full-page`  |        | کل بدنه‌ی پاسخ HTTP(S) را دانلود کن (فایل‌هایی که صفحه به آن‌ها لینک داده دریافت نمی‌شوند) |

### خروجی ترمینال

| پارامتر                 | پیش‌فرض | توضیح                                                                     |
| ----------------------- | ------ | ------------------------------------------------------------------------- |
| `-v`                    |        | جزئیات بیشتر برای HTTP(S) (TLS و زمان‌ها) و UDP (شماره‌ی probe) را نشان بده |
| `-D`                    |        | برای هر probe زمان نشان بده                                               |
| `--show-source-address` |        | آدرس IP مبدأ و پورت استفاده‌شده برای هر probe را نشان بده                  |
| `--failures-only`       |        | فقط probeهای ناموفق را چاپ کن (probeهای موفق همچنان شمرده می‌شوند)         |
| `--no-stats`            |        | هنگام خروج آمار را نشان نده (`Enter` همچنان آن را نشان می‌دهد)             |
| `--no-color`            |        | خروجی رنگی را خاموش کن                                                    |

### خروجی فایل و JSON

| پارامتر              | پیش‌فرض | توضیح                                                                |
| -------------------- | ------ | -------------------------------------------------------------------- |
| `-j`                 |        | خروجی با قالب JSON                                                   |
| `--pretty`           |        | JSON را خوانا کن (به `-j` یا `--json-url` نیاز دارد)                 |
| `--json-url <URL>`   |        | هر رویداد JSON را با `POST` به یک سرور HTTP بفرست                    |
| `--csv <file>`       |        | probeها را در CSV ذخیره کن (فایل آمار پسوند `_stats` می‌گیرد)         |
| `--csv-no-timestamp` |        | پسوند تاریخ/زمان را به نام فایل `--csv` اضافه نکن                    |
| `--sqlite <file>`    |        | خروجی را در یک پایگاه داده‌ی sqlite3 ذخیره کن (روی ویندوز موجود نیست) |

### metricها

| پارامتر                      | پیش‌فرض     | توضیح                                                                                              |
| ---------------------------- | ---------- | -------------------------------------------------------------------------------------------------- |
| `--otlp <URL>`               |            | metricها را به یک endpoint از نوع OTLP HTTP بفرست                                                  |
| `--otlp-header <header>`     |            | header اضافه برای OTLP به‌شکل `"Name: value"` (یا `OTLP_HEADER` را تنظیم کنید)                      |
| `--influxdb <URL>`           |            | metricها را روی یک سرور InfluxDB نسخه‌ی ۲ یا ۳ بنویس                                                |
| `--influxdb-org <org>`       |            | سازمان InfluxDB (با `--influxdb` الزامی است)                                                       |
| `--influxdb-bucket <bucket>` |            | bucket در InfluxDB (با `--influxdb` الزامی است)                                                    |
| `--influxdb-token <token>`   |            | توکن API در InfluxDB (با `--influxdb` الزامی است؛ یا `INFLUXDB_TOKEN` را تنظیم کنید)               |
| `--stats-interval <seconds>` | `10`       | هر چند وقت آمار به OTLP یا InfluxDB فرستاده شود                                                    |
| `--send-interval <seconds>`  | `5`        | بیشترین زمان انتظار پیش از ارسال metricها به OTLP یا InfluxDB؛ دستهٔ پر زودتر فرستاده می‌شود         |
| `--max-unsent <n>`           | `10000`    | بیشترین تعداد نتیجه‌ای که هنگام در دسترس نبودن سرور مقصد نگه داشته می‌شود (`--json-url`/OTLP/Influx) |
| `--source-label <name>`      | نام میزبان | نام دستگاه که همراه رویدادهای JSON و metricهای ارسالی می‌آید                                        |

> [!NOTE]
> - آمار همراه با یک بررسی فرستاده می‌شود، پس `-i` طولانی آن را به تأخیر می‌اندازد.
> - `--max-unsent` برای هر `10,000` نتیجه حداکثر حدود 5 MB حافظه مصرف می‌کند. برای پوشش قطعی‌های طولانی‌تر، مقدارش را بیشتر کنید، وگرنه ممکن است قدیمی‌ترین نتایج دور ریخته شوند.

### گوش دادن

| پارامتر         | پیش‌فرض | توضیح                                                                |
| --------------- | ------ | -------------------------------------------------------------------- |
| `--udp-server`  |        | گوش بده و datagramهای UDP را به فرستنده برگردان (بررسی نمی‌کند)       |
| `--json-server` |        | گوش بده و رویدادهای دریافتی از `--json-url` را چاپ کن (بررسی نمی‌کند) |

### عمومی

| پارامتر                 | پیش‌فرض | توضیح                                                          |
| ----------------------- | ------ | -------------------------------------------------------------- |
| `-h`                    |        | نمایش راهنما و خروج                                            |
| `--version`             |        | نمایش نسخه و خروج                                              |
| `-u`                    |        | بررسی به‌روزرسانی و خروج                                        |
| `--completions <shell>` |        | چاپ اسکریپت تکمیل خودکار (`bash`، `zsh`، `fish`، `powershell`) |

---

## مشارکت

از pull requestها و گزارش‌های باگ استقبال می‌کنیم! issueهای باز: ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg).

برای روش اجرای بررسی‌ها، آزمایش با از دست رفتن بسته و تأخیر شبیه‌سازی‌شده، و باز کردن pull request، فایل [CONTRIBUTING.md](../../CONTRIBUTING.md) را ببینید.

## حمایت از پروژه

اگر tcping برای شما مفید است، آن را با دیگران به اشتراک بگذارید یا از پروژه حمایت کنید:

- یک قهوه برایم بخرید: [![Buy Me A Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/pouriyajamshidi)
- GitHub Sponsors: [![Sponsor](https://img.shields.io/static/v1?label=Sponsor&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86)](https://github.com/sponsors/pouriyajamshidi)

### حامیان مالی

در محل کار از tcping استفاده می‌کنید؟ [در سطح شرکتی حمایت کنید](https://github.com/sponsors/pouriyajamshidi) تا لوگوی شرکت شما در اینجا نمایش داده شود.

## مجوز

![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
