# bazox

Small CLI for scraping `bazos.cz` into compact JSON that LLMs and other agents can traverse without chewing through HTML.

`bazox` fetches and parses:
- search result pages
- individual listings
- seller ratings and seller inventory
- the full Bazos category map

It is intentionally simple:
- Go binary
- tiny dependency surface
- JSON-first output
- fixture-backed parser tests

## Install

Build locally:

```bash
go build -o bazox .
```

Install with Go:

```bash
go install github.com/egrm/bazox@latest
```

Or install the binary to your local bin directory:

```bash
go build -o ~/.local/bin/bazox .
```

## Usage

```bash
bazox --help
bazox search --help
bazox listing --help
bazox seller --help
bazox categories --help
```

Examples:

```bash
bazox search --query macbook --category pc --postal 12800 --radius 25
bazox listing --url https://pc.bazos.cz/inzerat/217044823/novy-apple-macbook-air-13-m3512gb8gbzaruka-apple-2027.php
bazox seller --listing-url https://pc.bazos.cz/inzerat/217044823/novy-apple-macbook-air-13-m3512gb8gbzaruka-apple-2027.php
bazox categories --pretty
```

## Output

Compact JSON is the default. Use `--pretty` when a human has to look at it.

The category map keeps both:
- `sections` when Bazos groups leaf categories under a section header
- `categories` for direct leaf categories that are not sectioned

That keeps token use lower than flattening everything and avoids fake category rows caused by Bazos linking section headers back to the group root.

## Notes

- Bazos pages are mostly server-rendered and scrape cleanly.
- Seller ratings and seller inventory are reachable.
- Phone reveal is not included. Bazos gates that behind a verified-user flow.

## Development

Run the project checks:

```bash
./scripts/check.sh
```

Install the local git hook:

```bash
./scripts/install-hooks.sh
```

## License

MIT
