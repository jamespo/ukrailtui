# ukrailtui

A terminal UI (TUI) for viewing live UK National Rail journey times between two
stations, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

It uses the National Rail **Live Departure Board** (LDBWS) REST API from the
[Rail Data Marketplace](https://raildata.org.uk/dashboard/dataProduct/P-d81d6eaf-8060-4467-a339-1c833e50cbbe/discussion).

![ukrailtui showing departures from Upminster to Limehouse](docs/screenshot.png)

## Setup

1. Get a free API key for the *Live Departure Board* product on the Rail Data
   Marketplace.
2. Provide the key in one of two ways:
   - Environment variable (takes precedence): `export NATRAIL_API=your-key`
   - Config file `api_key` field (see below).

## Build & run

```sh
go build -o ukrailtui .

# Prompt for stations (or use the last journey you searched):
./ukrailtui

# Or pass source and destination CRS codes directly:
./ukrailtui UPM LHS
```

## Usage

- Enter 3-letter CRS station codes (e.g. `UPM` for Upminster, `LHS` for
  Limehouse) on the input screen; `Tab` switches fields, `Enter` searches.
- `r` — refresh now (rate-limited to once every 15 seconds).
- The board also auto-refreshes every minute.
- `e` — edit the journey (change stations).
- `q` / `Ctrl-C` — quit.

The last journey searched is remembered, so the app opens straight onto it next
time.

## Config file

Stored at `$XDG_CONFIG_HOME/ukrailtui/config.json` (defaults to
`~/.config/ukrailtui/config.json`):

```json
{
  "api_key": "your-key",
  "source": "UPM",
  "dest": "LHS"
}
```

`source` and `dest` are written automatically as you search. `api_key` is only
read from here if `NATRAIL_API` is not set.
