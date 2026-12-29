# Make a release

**Pushing a version tag such as `v1.0.0` starts the release.** Merging into `master` only publishes a
[snapshot](#snapshots).

## Steps

1. Merge everything that belongs in the release into `master`, and check that
   [CI](https://github.com/dp9v/erastack-game/actions/workflows/ci.yml?query=branch%3Amaster) is green there.
2. Choose the number. The last one is on the [releases page](https://github.com/dp9v/erastack-game/releases).

   | Change | Example |
   |---|---|
   | Only fixes | `v1.0.0` → `v1.0.1` |
   | New features | `v1.0.1` → `v1.1.0` |
   | Whoever hosts it has to do something by hand | `v1.1.0` → `v2.0.0` |
   | Trial before a real release | `v1.1.0-rc.1` |

3. Tag `master` and push the tag:

   ```bash
   git switch master
   git pull
   git tag -a v1.0.0 -m "v1.0.0"
   git push origin v1.0.0
   ```

4. Watch it under [Actions → Release](https://github.com/dp9v/erastack-game/actions/workflows/release.yml).
5. Update the server, see [DEPLOY.md](DEPLOY.md#update). A release does not touch any server.

## What happens

| Step | Result |
|---|---|
| Check the tag | Stops if the tag is not a version, or its commit is not on `master` |
| Tests | The same checks as on a pull request |
| Publish the image | `ghcr.io/dp9v/erastack-game` for amd64 and arm64, tagged `1.0.0`, `1.0` and `latest` |
| Create the GitHub release | Notes are written from the merged pull requests; you can edit them afterwards |

Each step runs only if the previous one passed. A trial version such as `v1.1.0-rc.1` gets only its own image tag, not
`latest`, and is marked as a pre-release.

## Snapshots

Every merge into `master` publishes an image once CI has passed; there is nothing to do by hand. Its version is the last
release with the patch number increased and `-SNAPSHOT` added: after `v1.0.0` it is `1.0.1-SNAPSHOT`. Before the first
release it is `0.0.1-SNAPSHOT`. Trial versions such as `v1.1.0-rc.1` do not count as the last release.

- The next merge replaces the image under the same version, until a new release is made.
- `latest` does not change, and no GitHub release is created.
- Progress is under [Actions → Snapshot](https://github.com/dp9v/erastack-game/actions/workflows/snapshot.yml).

`/api/version` on a server tells which commit a snapshot was built from and when.
[The test scenarios](test-scenarios/README.md) say what to check on a test server.

To try one on a test server, set `VERSION=1.0.1-SNAPSHOT` in `.env`. Run this again after each merge to get the new image:

```bash
docker compose pull && docker compose up -d
```

## Once, after the first image is published

The first image is usually a snapshot. GitHub may create the image as private, and then servers cannot download it. Open
[the package](https://github.com/users/dp9v/packages/container/package/erastack-game) → **Package settings** → **Change
visibility** → **Public**. Check it from a computer that is not logged in to ghcr.io:

```bash
docker pull ghcr.io/dp9v/erastack-game:0.0.1-SNAPSHOT
```

## If it fails

- **A temporary problem**, such as a network error: open the run and choose **Re-run failed jobs**.
- **A problem in the code**: fix it through a pull request and release the next number, for example `v1.0.1`.
- **A wrong tag, and no image was published**: delete it, then tag again.

  ```bash
  git push --delete origin v1.0.0
  git tag -d v1.0.0
  ```

Do not reuse a number whose image was published: servers may already run it.
