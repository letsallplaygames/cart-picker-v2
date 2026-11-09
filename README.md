# PickCart

PickCart is a warehouse order-picking app for Raspberry Pi carts. It loads batches and shipments from Odoo, shows what to pick and where, and lights the cart bin each item goes into using WS2812B LEDs on GPIO 18.

Built with Go and [Fyne](https://fyne.io). It runs on a Raspberry Pi with a 64-bit OS, and on macOS for development (LEDs are simulated).

## How it works

1. The startup screen asks for the cart number and cart profile.
2. **Shipments**: pick a recent Odoo batch, or individual shipments, to load onto the cart.
3. **Pick Cart**: shows the cart grid. Each shipment is assigned a bin, heaviest shipments first. The bins for the current item light up, colored by quantity.
4. **Pick List**: one line per product, in warehouse route order, showing the quantity and which shipments it goes to.
5. **Boxes**: suggests the smallest box for each shipment, based on product dimensions from Odoo.
6. **Find Order**: scan a tracking number, or search by customer name or external order ID, to light up that order's bin.

### Pick route

The Pick List is sorted to follow the walking route through the warehouse. The aisle order and directions are set by `pickRoute` in [internal/ui/app.go](internal/ui/app.go):

| Order | Aisle | Direction |
|---|---|---|
| 1 | D | ascending |
| 2 | G | descending |
| 3 | C | descending |
| 4 | B | ascending |
| 5 | A | descending |
| 6 | Y | ascending |
| 7 | F | ascending |

G runs perpendicular to the other rows, near the bottom of C and D, so it doesn't follow the back-and-forth pattern. In descending aisles, both the main number and the sub-number reverse (for example C2.2 → C2.1 → C1.1). Locations in other aisles, or in a format that can't be read, come after the route. Items with no location come last.

## Cart profiles

Profiles are defined in [internal/config/config.go](internal/config/config.go).

| Profile | Shelf rows (columns per row) | Max shipments |
|---|---|---|
| `standard` | 28, 28, 14, 14, 8, 8 | 100 |
| `medium_cart` | 14, 14, 14, 14, 8, 8 | 72 |
| `small_cart` | 28, 28, 28, 14, 14, 14 | 126 |
| `large_cart` | 8, 8, 8, 8, 8, 8 | 48 |

### LED mapping

[pick_shelf_light_positions.csv](pick_shelf_light_positions.csv) maps each bin position to an LED index on each cart. The first column is the bin position (for example `A1`), and column *n* is the LED index on cart *n*. When a cart is rewired, update that cart's column.

## Configuration

Create a `.env` file in the repo root:

```env
ODOO_API_KEY=
ODOO_BASE_URL=
ODOO_DATABASE=
```

`ODOO_API_KEY` and `ODOO_BASE_URL` are required.

## Building and running

### Raspberry Pi

For first-time Pi setup, see [COMMANDS.md](COMMANDS.md). It covers system packages, building the `rpi_ws281x` library, and installing the desktop shortcut.

Build:

```bash
CGO_ENABLED=1 go build -tags ws2811 -o bin/pickcart ./cmd/pickcart
```

Without the `ws2811` tag, the build uses a stub LED controller and no lights are driven.

Run:

```bash
sudo -E ./bin/pickcart --clear-cache
```

The app needs root to drive the LEDs. Running [deploy/pi/install-desktop-shortcut.sh](deploy/pi/install-desktop-shortcut.sh) once per Pi does two things:
- adds a desktop icon and menu entry
- allows the app to run with `sudo` without a password

### macOS (development)

```bash
go run ./cmd/pickcart
go test ./...
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `--cart` | `1` | Cart number. Selects the LED mapping column. |
| `--profile` | `standard` | Cart profile. |
| `--clear-cache` | `false` | Deletes the Odoo response cache before starting. |

If `--cart` or `--profile` is passed, that value is filled in on the startup screen.

## Caching and logs

- Odoo responses are cached in `data/api_cache.db` (BoltDB):
  - most responses for 24 hours
  - inventory for 4 hours
- Entries older than 7 days are deleted at startup. Expired inventory is still used as a fallback when Odoo can't be reached.
- Logs are written to `app.log` and to stderr.

## Utilities

| Command | Purpose |
|---|---|
| `go run ./cmd/hardwarecheck` | Checks whether the Pi has what's needed to drive the LEDs. |
| `go run -tags ws2811 ./cmd/testleds --cart 1 --locations A1,B2` | Lights specific bins to test the wiring. Run with `--help` for all options. |

## Project layout

```text
cmd/
  pickcart/       main app
  hardwarecheck/  LED hardware readiness check
  testleds/       manual LED test tool
internal/
  boxing/         box size recommendation
  cache/          BoltDB response cache
  config/         .env loading and cart profiles
  dimensions/     product dimension types
  domain/         shared types
  hardware/       Pi/GPIO detection
  led/            LED controller (Pi) and stub (other platforms), CSV mapping
  odoo/           Odoo API client and data provider
  picker/         batch/shipment loading
  ui/             Fyne screens and tabs
deploy/pi/        launcher script, desktop entry, shortcut installer
scripts/          Python LED mapping helpers
```
