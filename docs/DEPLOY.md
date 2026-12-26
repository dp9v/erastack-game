# Deploy on a server

## What you need

- A Linux server (VDS), amd64 or arm64, with [Docker](https://docs.docker.com/engine/install/).
- A domain whose DNS record points to the server.
- Ports 80 and 443 open, and not used by another program.

## Install

The game comes as a ready-made image, so the server needs only three files, not the whole repository:

```bash
mkdir erastack && cd erastack
base=https://raw.githubusercontent.com/dp9v/erastack-game/master
curl -fsSLO "$base/docker-compose.yml"
curl -fsSLO "$base/Caddyfile"
curl -fsSL "$base/.env.example" -o .env
chmod 600 .env
nano .env
```

Set these values:

```
DOMAIN=game.example.com
ADMIN_PASSWORD=<at least 8 characters>
VERSION=1.0.0
```

`VERSION` is a number from the [releases page](https://github.com/dp9v/erastack-game/releases), without the `v`. Without
it the server uses `latest`, which exists only after the first release; until then, use a
[snapshot](RELEASE.md#snapshots). Then start it:

```bash
docker compose pull
docker compose up -d
docker compose ps        # both services are up, and the server is "healthy"
```

Open `https://<your domain>` and log in as `admin`. Caddy gets the HTTPS certificate by itself, which can take a minute.

To build the image from the source instead, clone the repository, create `.env` there and run
`docker compose up -d --build`. That needs more memory than running the game.

To offer a first set, upload a ZIP from [samples/](../samples) in the card editor, save it, publish it, and approve it
under Administration.

**Without a domain**, set `DOMAIN=:80` to try it over plain HTTP. Passwords are not protected in that mode.

## Settings

Every setting, with its default, is listed in [.env.example](../.env.example). Run `docker compose up -d` after a change.
`ADMIN_PASSWORD` is used only when the account is created; changing it later has no effect.

### Social logins

GitHub, Google, Yandex, Microsoft and Facebook are supported. Register an app with the provider, give it the callback
address `https://<your domain>/api/auth/<provider>/callback` (for example `.../api/auth/github/callback`), put both keys
in `.env` and run `docker compose up -d` again. Only the account ID and name are used; no email address is requested.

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
3. If the release notes mention a change to `docker-compose.yml` or `Caddyfile`, download that file again as in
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
docker compose logs --tail 100 caddy
```

| Problem | Likely cause |
|---|---|
| `set DOMAIN in .env` or `set ADMIN_PASSWORD in .env` | The value is missing in `.env` |
| `port is already allocated` | Another program uses port 80 or 443 |
| The browser reports a certificate error | The DNS record does not point to this server yet, or port 80 or 443 is closed. See the Caddy log |
| Caddy does not start, and `Caddyfile` is a directory | The file was missing at the first start. Run `docker compose down`, remove the directory, download the file and start again |
| `unauthorized`, `denied` or `not found` while pulling | The image is private or the version does not exist, see [RELEASE.md](RELEASE.md) |
| The admin password does not work | It was changed in `.env` after the account was created; the first one still applies |
