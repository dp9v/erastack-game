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

## Host it on a VDS

You need a server with [Docker](https://docs.docker.com/engine/install/), and a domain whose DNS record points to it.
Ports 80 and 443 must be open.

```bash
git clone https://github.com/dp9v/erastack-game.git
cd erastack-game
cp .env.example .env
nano .env                  # set DOMAIN and ADMIN_PASSWORD
docker compose up -d
```

Open `https://<your domain>` and log in as `admin`. Caddy gets the HTTPS certificate by itself. To offer a first set,
upload a ZIP from `samples/` in the card editor, save it, publish it, and approve it under Administration.

If no published image is available for your version, Docker builds one from the source.

**Without a domain**, set `DOMAIN=:80` to try it over plain HTTP. Passwords are not protected in that mode.

### Social logins

GitHub, Google, Yandex, Microsoft and Facebook are supported. Register an app with the provider, give it the callback
address `https://<your domain>/api/auth/<provider>/callback` (for example `.../api/auth/github/callback`), put both keys
in `.env` and run `docker compose up -d` again. Only the account ID and name are used; no email address is requested.

### Update

Take a backup first. Set the new `VERSION` in `.env`, then:

```bash
git pull
docker compose pull && docker compose up -d
```

A restart ends the games in progress. Accounts and saved sets are kept.

### Backup and restore

The backup holds the database and all pictures, and can be taken while the server runs. Copy it off the server.

```bash
docker compose exec -T server /erastack backup > "erastack-$(date +%F).tar.gz"
```

Restoring **replaces all current data**:

```bash
docker compose down
docker run --rm -i -u 0 -v erastack_data:/data alpine sh -c \
  'rm -rf /data/* && tar xzf - -C /data && chown -R 1000:1000 /data' < erastack-2026-01-31.tar.gz
docker compose up -d
```

### Settings

Every setting, with its default, is listed in [.env.example](.env.example).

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

Needs Go 1.27 and Node 24.

```bash
ADMIN_PASSWORD=development go run ./cmd/server    # API on :8080, data in ./data
cd web && npm install && npm run dev              # frontend on :5173

go test ./...
(cd web && npm run coverage)                      # frontend unit tests
./e2e/stack.sh up                                 # the complete setup, twice, with empty databases
cd e2e && npm install && npx playwright install chromium && npm test
./e2e/stack.sh down
```

Pull requests fail if Go coverage is below 75%, or if `dates.ts` and `sets.ts`, the unit-tested frontend files, are
below 80%. The coverage badges show the latest `master`; the frontend one counts only those two files.

A tag such as `v1.0.0` makes GitHub Actions publish images for amd64 and arm64.

## License

[MIT](LICENSE)
