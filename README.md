# Calais
A [ledger](https://ledger-cli.org/) companion tool, to update [commodities and currencies](https://ledger-cli.org/doc/ledger3.html#Commodities-and-Currencies) values. Calais writes the latest price for each commodity or stock into the standard `prices.db` file used by ledger.


# Build

```bash
make build
```

# Release

Calais follows [Semantic Versioning](https://semver.org/) (`vMAJOR.MINOR.PATCH`, with optional pre-release suffixes such as `v0.2.0-rc.1`).

Cutting a release:

```bash
# 1. Create and validate an annotated SemVer tag on a clean working tree
make release TAG=v0.1.0

# 2. Push the tag to trigger the GitHub Release workflow
git push origin v0.1.0
```

Pushing a `v*` tag triggers `.github/workflows/release.yaml`, which:
- Validates the tag against SemVer.
- Runs `go mod verify`, `go vet`, and `go test -race ./...`.
- Cross-compiles binaries for `linux/amd64`, `linux/arm64`, `darwin/amd64`, and `darwin/arm64` with version metadata injected (`calais -version`).
- Packages `calais_<version>_<os>_<arch>.tar.gz` archives and a `checksums.txt` (SHA-256) manifest.
- Publishes a GitHub Release with auto-generated release notes (configured in `.github/release.yml`), automatically marking tags with a `-` suffix (e.g. `v1.0.0-rc.1`) as pre-releases.

To build release archives locally without tagging:

```bash
make package VERSION=v0.1.0
```

# Configure

Calais can be used with Yahoo! finance (no API key required),  [marketstack](https://marketstack.com/) (requires API key)
and [fixer](https://fixer.io/) (requires API key) accounts. Populate the configuration files with the API keys:

```yaml
# stock pricing
marketstack:
  key: "YOUR_MARKETSTACK_KEY"
  stocks:
    - AAPL
    - MSFT

yahoo:
  stocks:
    - GOOG

fixer:
  key: "YOUR_FIXER_KEY"
  pairs:
    - { from: "EUR", to: "USD" }
    - { from: "GBP", to: "USD" }

ledger:
   price_db: "/opt/prices.db"

pushover:
  config:
    - token: PUSHOVER_APP_TOKEN
      recipient: PUSHOVER_RECIPIENT_TOKEN
  notify:
    - { stock: "GOOG", price: 450 }
  notify_currency:
    - { from: "EUR", to: "USD", price: 1.13, when: "below" }
```

The configuration file is self-explanatory.
The `when: "below"` keyword is optional and is supported by `notify` (stocks) and `notify_currency` (currencies).
When present, it notifies the user when the value drops below the target price.
When omitted, the default behavior is to notify when the price reaches or exceeds the target value.

# How to setup and use

```bash
$ echo $LEDGER_PRICE_DB
/opt/prices.db

$ cat ~/.calais/config.yaml
# stock pricing
marketstack:
  key: "<marketstack-api-key>"
  stocks:
    - TITC.AT
    - SXR8.DE

fixer:
  key: "<fixer.io-api-key>"
  pairs:
    - { from: "EUR", to: "USD" }

ledger:
   price_db: /opt/.prices.db

$ calais -c ~/.calais/config.yaml
INFO[0000] wrote stock price                             date="2025-09-18 00:00:00 +0000 +0000" price=36.2 symbol=TITC.AT
INFO[0001] wrote stock price                             date="2025-09-17 00:00:00 +0000 +0000" price=595.22 symbol=SXR8.DE
INFO[0001] wrote currency price                          date="2025-09-19 08:29:07 +0300 EEST" pair=EUR/USD rate=1.17755

$ tail -n 3 ~/.prices.db
P 2025/09/18 00:00:00 TITC.AT 36.20 EUR
P 2025/09/17 00:00:00 SXR8.DE 595.22 EUR
P 2025/09/19 08:29:07 EUR 1.177550 USD
```

## Trivia
Calais is one of the [Boreads](https://en.wikipedia.org/wiki/Boreads), sons of the North Wind (Boreas). Hailing from Thrace, Calais and his brother Zetes sailed with the Argonauts a long long time ago in a world far far away and earned fame for rescuing Phineus from the harpies.
