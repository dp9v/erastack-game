# Run and test locally

You only need [Docker](https://docs.docker.com/engine/install/) with Compose, and Git. Go and Node are not required.

```bash
git clone https://github.com/dp9v/erastack-game.git
cd erastack-game
```

## Run it while changing the code

```bash
docker compose -f docker-compose.dev.yml up --build
```

Open <http://localhost:5173> and log in as `admin` with the password `development`. The first start takes a few minutes,
because it downloads and compiles everything; later ones are quick.

| You changed | What to do |
|---|---|
| `web/src`, `web/public`, `web/index.html` | Nothing, the browser updates by itself |
| Go code | `docker compose -f docker-compose.dev.yml restart server` |
| `web/package.json` | Stop, then start again with `--build` |

Stop with Ctrl+C. Data is kept in a volume; to start again with an empty database:

```bash
docker compose -f docker-compose.dev.yml down -v
```

To use another port, put `DEV_PORT=5180` before the command. To play from a phone in the same network, put
`DEV_BIND=0.0.0.0` before it and open `http://<address of the computer>:5173`. Everyone in that network can then log in as
the administrator.

## Run the real image

This builds the image from the source and runs it. If you have no `.env` yet:

```bash
cp .env.example .env
```

Set these values in it:

```
ADMIN_PASSWORD=<at least 8 characters>
HTTP_PORT=127.0.0.1:8180
```

```bash
docker compose up -d --build     # start, and rebuild after changes
docker compose logs -f server    # logs, Ctrl+C to leave
docker compose down              # stop, data is kept
```

Open <http://localhost:8180>.

## Test

```bash
scripts/test.sh          # everything
scripts/test.sh go       # Go: format, vet, unit tests, coverage of at least 75%
scripts/test.sh web      # frontend: types, build, unit tests, coverage of at least 80%
scripts/test.sh audit    # Go static analysis, known vulnerabilities in Go and npm packages
scripts/test.sh e2e      # browsers against the complete setup, with empty databases
```

- The exit code is 0 only if all the checks passed.
- `e2e` uses ports 8190 and 8191, and removes its containers afterwards. It downloads an image with
  browsers of about 1 GB once. Traces of failed tests are left in `e2e/test-results/docker`.
- `e2e` needs Docker's host network. It works as is on Linux; in Docker Desktop, turn on **Settings → Resources →
  Network → Enable host networking**.
- The Go race detector does not work on machines with 16 KB memory pages, such as a Raspberry Pi 5. The script skips it
  there and says so. CI always uses it.

The caches can be removed at any time with `docker volume rm erastack-test-modules erastack-test-build`.

GitHub runs the same checks on every pull request, and all of them must pass before it can be merged.

## Add a language

1. Add its code and its own name to `web/src/languages.json`. The server reads the same file.
2. Translate `web/src/locales/en.json` into a new file, and add it to `web/src/i18n.ts`.
3. Check the BC suffix in `web/src/dates.ts`.

Card sets can then use the language too.

## Without Docker

With Go 1.27 and Node 24 installed:

```bash
ADMIN_PASSWORD=development go run ./cmd/server    # API on :8080, data in ./data
cd web && npm install && npm run dev              # frontend on :5173
```
