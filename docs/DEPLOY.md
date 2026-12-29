# Host it with Docker

You need [Docker](https://docs.docker.com/engine/install/) on an amd64 or arm64 machine.

## Install

The game comes as a ready-made image, so you need only two files, not the whole repository:

```bash
mkdir erastack && cd erastack
base=https://raw.githubusercontent.com/dp9v/erastack-game/master
curl -fsSLO "$base/docker-compose.yml"
curl -fsSL "$base/.env.example" -o .env
chmod 600 .env
nano .env
```

Set these values:

```
ADMIN_PASSWORD=<at least 8 characters>
VERSION=1.0.0
```

`VERSION` is a number from the [releases page](https://github.com/dp9v/erastack-game/releases), without the `v`. Without
it the server uses `latest`, which exists only after the first release; until then, use a
[snapshot](RELEASE.md#snapshots). Then start it:

```bash
docker compose pull
docker compose up -d
docker compose ps        # the server is "healthy"
```

Open <http://localhost:8080> and log in as `admin`.

To build the image from the source instead, clone the repository, create `.env` there and run
`docker compose up -d --build`. That needs more memory than running the game.

To offer a first set, upload the ZIP from [samples/](../samples) in the card editor, save it, publish it, and approve it
under Administration.

## Settings

Every setting, with its default, is listed in [.env.example](../.env.example). Run `docker compose up -d` after a change.
`ADMIN_PASSWORD` is used only when the account is created; changing it later has no effect.

The game serves plain HTTP on `HTTP_PORT`, 8080 by default. If you make it reachable another way:

- Set `PUBLIC_URL` to the address players open. Social logins need it, and `https://` protects the login cookies.
- Set `TRUST_PROXY=true` behind a reverse proxy, and make the game reachable only through it. Without this setting, all
  visitors share the same limits. The proxy must pass WebSockets and the original `Host`, and add the visitor's address to
  `X-Forwarded-For`.

### Social logins

GitHub, Google, Yandex, Microsoft and Facebook are supported. Register an app with the provider, give it the callback
address `<PUBLIC_URL>/api/auth/<provider>/callback` (for example `.../api/auth/github/callback`), put both keys
in `.env` and run `docker compose up -d` again. Only the account ID and name are used; no email address is requested.

## Which version runs

The footer of every page shows the version. `/api/version` also gives the commit and the time it was built from, which
tells two snapshots with the same number apart:

```bash
curl -s http://localhost:8080/api/version
```

## Backup and restore

The backup holds the database and all pictures, and can be taken while the server runs. Copy it off the server.

```bash
docker compose exec -T server /erastack backup > "erastack-$(date +%F).tar.gz"
ls -l erastack-*.tar.gz      # it must not be empty
```

Restoring **replaces all current data**:

```bash
docker compose down
docker run --rm -i -u 0 -v erastack_data:/data alpine sh -c \
  'rm -rf /data/* && tar xzf - -C /data && chown -R 1000:1000 /data' < erastack-2026-01-31.tar.gz
docker compose up -d
```

## Logs

```bash
docker compose logs -t server | grep 'login failed'    # wrong passwords
docker compose logs -t server | grep 'admin:'          # what administrators changed
```

A wrong login shows the account, or an empty name if there is no such account. These entries
hold no passwords or visitor addresses. At most 30 MB of logs are kept, and an update or `docker compose down` deletes
them.

## Update

A restart ends the games in progress. Accounts and saved sets are kept.

1. Take a backup, as above.
2. Set the new `VERSION` in `.env`.
3. If the release notes mention a change to `docker-compose.yml`, download it again as in
   [Install](#install). Do not download `.env` again: that would overwrite your settings.
4. Run:

   ```bash
   docker compose pull
   docker compose up -d
   ```

### Go back to the previous version

Set the old `VERSION` in `.env` and run `docker compose up -d`. If the new version changed the database, the old one may
not work with it: restore the backup taken before the update. This loses everything saved since then.

## If something is wrong

```bash
docker compose ps
docker compose logs --tail 100 server
```

| Problem | Likely cause |
|---|---|
| `set ADMIN_PASSWORD in .env` | The value is missing in `.env` |
| `port is already allocated` | Another program uses the port; set another `HTTP_PORT` |
| Logging in seems to work, but you stay logged out | `PUBLIC_URL` starts with `https://`, but the page is open over `http://` |
| `unauthorized`, `denied` or `not found` while pulling | The image is private or the version does not exist, see [RELEASE.md](RELEASE.md) |
| The admin password does not work | It was changed in `.env` after the account was created; the first one still applies |
