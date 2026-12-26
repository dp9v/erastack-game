# Erastack

[![CI](https://github.com/dp9v/erastack-game/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/dp9v/erastack-game/actions/workflows/ci.yml)
![Go coverage](https://raw.githubusercontent.com/dp9v/erastack-game/badges/go.svg)
![Frontend logic coverage](https://raw.githubusercontent.com/dp9v/erastack-game/badges/web.svg)

A web game about putting events in order. Players take turns placing cards on a shared timeline; whoever empties their
hand first wins. Bring your own card sets, play from any phone or computer, no account needed.

- Private rooms with a code, or public rooms anyone can join
- A card editor in the browser, and sets shared as ZIP files
- English and Russian interface, cards in any language
- Self-hosted: one `docker compose up -d`

The design is described in [docs/PLAN.md](docs/PLAN.md). Two sets to try are in [samples/](samples).

## Host it

On a server with [Docker](https://docs.docker.com/engine/install/), and a domain that points to it:

```bash
mkdir erastack && cd erastack
base=https://raw.githubusercontent.com/dp9v/erastack-game/master
curl -fsSLO "$base/docker-compose.yml"
curl -fsSLO "$base/Caddyfile"
curl -fsSL "$base/.env.example" -o .env
chmod 600 .env
nano .env                  # set DOMAIN, ADMIN_PASSWORD and VERSION
docker compose up -d
```

[docs/DEPLOY.md](docs/DEPLOY.md) covers this in full, with social logins, updates, backups and troubleshooting.

## Card set format

```
my-set.zip
  set.json
  images/       JPEG, PNG or WebP
```

```json
{
  "version": 1,
  "title": "Space",
  "description": "Optional",
  "language": "en",
  "cards": [
    { "text": "Apollo 11 lands on the Moon", "date": { "year": 1969, "month": 7, "day": 20 }, "image": "images/moon.jpg" },
    { "text": "Julius Caesar is assassinated", "date": { "year": -44 } }
  ]
}
```

`month`, `day` and `image` are optional. BC years are negative and there is no year 0.

## Development

Only Docker is needed.

```bash
docker compose -f docker-compose.dev.yml up --build    # http://localhost:5173, admin / development
scripts/test.sh                                        # all tests
```

- [Run and test locally](docs/DEVELOPMENT.md)
- [Make a release](docs/RELEASE.md): push a tag such as `v1.0.0`

The coverage badges show the latest `master`. The frontend one counts only `dates.ts` and `sets.ts`, the unit-tested files.

## License

[MIT](LICENSE)
