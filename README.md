# Erastack

[![CI](https://github.com/dp9v/erastack-game/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/dp9v/erastack-game/actions/workflows/ci.yml)
![Go coverage](https://raw.githubusercontent.com/dp9v/erastack-game/badges/go.svg)
![Frontend logic coverage](https://raw.githubusercontent.com/dp9v/erastack-game/badges/web.svg)

A web game about putting events in order. Players take turns placing cards on a shared timeline; whoever empties their
hand first wins. Bring your own card sets, play from any phone or computer, no account needed.

- Private rooms with a code, or public rooms anyone can join
- A card editor in the browser, and sets shared as ZIP files
- Many cards at once from JSON, with ready prompts to have an AI chat write them, format your own list or translate them
- English and Russian interface, and card sets in several languages: every player picks their own
- Self-hosted: one `docker compose up -d`

The design is described in [docs/PLAN.md](docs/PLAN.md). A set to try, in English and Russian, is in [samples/](samples).

## Host it

With [Docker](https://docs.docker.com/engine/install/):

```bash
mkdir erastack && cd erastack
base=https://raw.githubusercontent.com/dp9v/erastack-game/master
curl -fsSLO "$base/docker-compose.yml"
curl -fsSL "$base/.env.example" -o .env
chmod 600 .env
nano .env                  # set ADMIN_PASSWORD and VERSION
docker compose up -d
```

The game is then on <http://localhost:8080>.

[docs/DEPLOY.md](docs/DEPLOY.md) covers this in full, with social logins, updates, backups and troubleshooting.

## Card set format

```
my-set.zip
  set.json
  images/       JPEG, PNG or WebP
```

```json
{
  "version": 2,
  "languages": ["en", "ru"],
  "title": { "en": "Space", "ru": "Космос" },
  "cards": [
    {
      "text": { "en": "Apollo 11 lands on the Moon", "ru": "«Аполлон-11» садится на Луну" },
      "date": { "year": 1969, "month": 7, "day": 20 },
      "image": "images/moon.jpg"
    },
    { "text": { "en": "Julius Caesar is assassinated", "ru": "Убит Юлий Цезарь" }, "date": { "year": -44 } }
  ]
}
```

- A set has at least one language, the main one first: `en` or `ru`, the languages of the interface. The title and every
  card need a text in each of them. So does the `description`, if there is one.
- `month`, `day` and `image` are optional. BC years are negative and there is no year 0.

The editor can also import such JSON without a ZIP, or only its list of cards. Images are then added in the editor.

## Development

Only Docker is needed.

```bash
docker compose -f docker-compose.dev.yml up --build    # http://localhost:5173, admin / development
scripts/test.sh                                        # all tests
```

- [Run and test locally](docs/DEVELOPMENT.md)
- [Make a release](docs/RELEASE.md): push a tag such as `v1.0.0`
- [Test scenarios](docs/test-scenarios/README.md): what to check on a test server after a release

The coverage badges show the latest `master`. The frontend one counts only `dates.ts`, `import.ts`, `languages.ts` and `sets.ts`, the unit-tested files.

## License

[MIT](LICENSE)
