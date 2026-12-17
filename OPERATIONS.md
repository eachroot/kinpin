# Deploy and maintain KinPin

**English** · [简体中文](OPERATIONS.zh-CN.md) · [Project overview](README.md) · [Publisher API](https://docs.eachroot.org/developers/api.html)

Already running KinPin? [Identify the existing volumes before upgrading](#upgrade-with-existing-data). If you just want a hosted copy of a site, [register with the official service](https://kinpin.eachroot.com/activate) and skip deployment.

[New instance](#start-a-new-instance) · [Test registration](#register-a-site-locally) · [Server configuration](#configure-the-server) · [Recovery](#state-and-recovery) · [Legacy comments](#legacy-comments-on-self-hosted-instances)

## Start a new instance

Install Docker with Compose. Run the following in PowerShell at the repository root. The first build needs network access. [Short setup guide](https://docs.eachroot.org/hosting/kinpin.html)

**Use these commands for a new instance only.** The default project `kinpin` creates `kinpin_hosting-state` and `kinpin_kubo-data`. Changing an existing installation's project name can silently create empty volumes.

```powershell
if (-not (Test-Path -LiteralPath '.env')) {
    $newToken = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
    $settings = (Get-Content -Raw -Encoding UTF8 '.env.example').Replace(
        'KINPIN_TOKEN=', "KINPIN_TOKEN=$newToken"
    )
    [IO.File]::WriteAllText((Join-Path $PWD '.env'), $settings, [Text.UTF8Encoding]::new($false))
}
docker compose config --quiet
docker compose up --build -d
curl.exe -fsS --noproxy localhost --resolve 'localhost:8790:127.0.0.1' 'http://localhost:8790/healthz'
```

Expect HTTP `200` with `{"status":"ok"}`. If Kubo is still starting, try the last command again. Keep `.env` private and out of Git. `KINPIN_TOKEN` grants administrator access and must contain at least 32 characters without whitespace.

Compose starts a dedicated Kubo node. KinPin listens on the host's loopback interface at port 8790. The Kubo management API and read-only gateway stay on the container's loopback interface.

| Path | Use |
| --- | --- |
| `/` or `/sites/` | Learn how pinning works and open registration or the console |
| `/activate` | Register a site |
| `/console` and `/console/sites` | Review sites, check sync results and copy public links |
| `/console/access` and `/console/comments` | Link existing sites or moderate historical comments |
| `/settings` | Open the original site management page |
| `/admin` | Review all sites, set allowances, issue activation codes and configure branding |

### Preview the UI

Install the Go toolchain specified in [go.mod](go.mod). In a separate PowerShell session, run these commands at the repository root. Use that session's `KINPIN_TOKEN` to access the [local console](http://localhost:18879/console). Preview data lives in `data/design-preview/sites.sqlite`.

```powershell
$env:KINPIN_TOKEN = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
$env:KINPIN_LISTEN = '127.0.0.1:18879'
$env:KINPIN_BASE_URL = 'http://localhost:18879'
$env:KINPIN_STATE_FILE = 'data/design-preview/sites.json'
$env:KINPIN_DEV_ASSETS = '1'
go run .
```

The Go binary embeds the pages, scripts, fonts and media in `settings/`. Local asset mode lets you refresh after editing HTML, CSS or JavaScript. Use the Compose setup to test actual pinning.

## Admin and branding

Configure `KINPIN_ADMIN_USERNAME` (default `admin`) and `KINPIN_ADMIN_PASSWORD`, restart the service and sign in at `/admin`. An empty password disables this sign-in method.

Set a name and primary color, then upload a logo and browser icon. The homepage, sign-in page and console use these settings. KinPin stores them in `branding.json` beside `KINPIN_STATE_FILE`. Images can be PNG, WebP, JPEG, SVG or ICO, up to 2 MiB each.

The saved settings take priority over deployment defaults. Leave a field blank to use its default. An unconfigured deployment uses the KinPin name. With Compose, `KINPIN_BRAND_ASSETS_DIR` identifies a host directory mounted at `/brand`.

```dotenv
KINPIN_BRAND_NAME="Example Site Hosting"
KINPIN_BRAND_COLOR='#225FB5'
KINPIN_BRAND_ASSETS_DIR=./brand
KINPIN_BRAND_LOGO_FILE=/brand/logo.svg
KINPIN_BRAND_ICON_FILE=/brand/favicon.png
```

The [Nginx example](deploy/00-kinpin.conf) allows a 6 MiB branding request to accommodate two 2 MiB files and form data. Configure the name shown on Google and GitHub consent screens in the corresponding OAuth apps.

## Accounts and site access

### Register in the browser

1. Open `/activate` on your instance and sign in with a wallet or an enabled social provider. Self-service registration defaults to one site per account.
2. Enter a slug and a published ENS or IPNS name. Open the site's details and copy its site token privately to the publishing client.
3. Use the same account to manage the site. Eligible single-label `.eth` sources can enable public gateway serving. Native IPNS sources can use hosted and snapshot links.

An administrator can turn self-service on or off and change account limits. Previously issued activation codes remain redeemable until expiry.

Administrators and linked accounts can reveal a site's current token in its details. For a legacy token, KinPin saves an encrypted copy when the publisher next uses that token. To claim an existing site, sign in and enter its site token under account settings.

Link a wallet, GitHub or Google account by proving control of each identity. If each identity already owns a KinPin account, confirm the merge to give either sign-in access to both accounts' original sites. After unlinking one sign-in, the remaining identities retain access. Wallet sign-in uses an off-chain signature from a regular Ethereum account. [Sign-In with Ethereum](https://eips.ethereum.org/EIPS/eip-4361)

Changing the display name or ENS/IPNS source is possible in site settings. A source change triggers verification and retains history. To correct a slug, an administrator or linked account must delete the registration and register again. **Deletion removes snapshot records, comments and account links.** It frees the site slot. Pinned content stays in Kubo and continues to count toward storage usage.

### Google and GitHub sign-in

Register an OAuth app for each provider you need. Set the corresponding variables in `.env` and recreate the hosting service. Set each callback to `KINPIN_BASE_URL` followed by the provider path. Replace the official domain below with your own management host.

| Provider | Variables | Callback URL |
| --- | --- | --- |
| Google Web OAuth Client | `KINPIN_GOOGLE_CLIENT_ID` and `KINPIN_GOOGLE_CLIENT_SECRET` | `https://kinpin.eachroot.com/auth/social/google/callback` |
| GitHub OAuth App | `KINPIN_GITHUB_CLIENT_ID` and `KINPIN_GITHUB_CLIENT_SECRET` | `https://kinpin.eachroot.com/auth/social/github/callback` |

Use HTTPS in production. For local testing, use `http://localhost` with your preview port. KinPin stores a digest of the account identifier for matching site access. Sessions live in memory. A restart requires signing in again and preserves existing links. [Google setup](https://developers.google.com/identity/openid-connect/openid-connect) · [GitHub OAuth apps](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app)

## Register a site locally

This PowerShell example uses the new instance's `.env` and default local port. Replace `example.eth` with a resolvable name you publish. If you change the `example` slug, update the paths and hostnames too. Never give the administrator token to a publishing client.

```powershell
$origin = 'http://localhost:8790'
$tokenLine = Get-Content -Encoding UTF8 '.env' | Where-Object { $_ -like 'KINPIN_TOKEN=*' }
$token = ($tokenLine -split '=', 2)[1]
$authorization = "Authorization: Bearer $token"
$curlOptions = @('-fsS', '--noproxy', 'localhost', '--resolve', 'localhost:8790:127.0.0.1')
$siteApi = "$origin/api/v1/sites/example"

$request = @{
    slug = 'example'
    source = 'example.eth'
} | ConvertTo-Json -Compress
$request | curl.exe @curlOptions -H $authorization -H 'Content-Type: application/json' --data-binary '@-' "$origin/api/v1/sites"

$site = curl.exe @curlOptions -H $authorization $siteApi | ConvertFrom-Json
$site | ConvertTo-Json -Depth 6
```

The `slug` is the site's public identifier. The `source` can be an ASCII `.eth` name, an IPNS public key name, `/ipns/<name>` or `ipns://<name>`. Compose resolves ENS through the DNSLink resolver at `dns.ethna.me` by default. Set `KINPIN_ENS_DOH` to use your own resolver.

Registration immediately queues a check. Repeat the last two lines to refresh `$site`. Once `status` is `ready`, open `url` for the site and `current.url` for that particular snapshot. A browser can open `http://example.localhost:8790/`. To force local resolution in curl, use the same PowerShell session.

```powershell
curl.exe --noproxy example.localhost --resolve 'example.localhost:8790:127.0.0.1' $site.url
```

| Address | Result |
| --- | --- |
| `http://example.localhost:8790/` | Latest verified version |
| `http://example--<snapshot-id>.localhost:8790/` | One retained version. Use the exact `snapshots[].url` value. |

Images, CSS and articles use paths such as `/assets/cover.png` on the same host. Files in the site directory are pinned together. External assets still rely on their original servers.

## Read status and request a sync

KinPin checks the source every minute by default. Keep the source online until KinPin can retrieve all the files. Missing blocks, an unreadable homepage or a temporary resolution failure leave the last verified copy available.

| Status | Meaning |
| --- | --- |
| `pending` / `syncing` | Waiting, resolving, pinning or verifying |
| `ready` | A verified snapshot is available |
| `degraded` | The latest check failed and a previous copy is still available |
| `error` | The check failed with no verified copy to serve |

Compare the full `current.path` with the intended target, including any subdirectory. Open the snapshot and check an article and an image. [Verification guide](https://docs.eachroot.org/kinpin/verify.html)

`observed` records the latest resolved path. `current` identifies the version being served. `lastError` explains a failure. The hosted site returns HTTP `503` before its first successful verification.

Use `Authorization: Bearer <token>` for management API calls. Wallet or browser sessions allow registration within account limits. A site token can read, sync and configure its own site. Readers need no token for hosted or snapshot URLs.

| Method and path | Purpose |
| --- | --- |
| `GET /healthz` | Check HTTP availability |
| `GET /api/v1/sites` | List sites accessible to the caller |
| `POST /api/v1/sites` | Register a `slug` and `source` |
| `POST /api/v1/sites/activation-codes` | Issue a single-use code as an administrator |
| `GET /api/v1/sites/{slug}` | Read status, hosted URL and snapshots |
| `POST /api/v1/sites/{slug}/sync` | Queue a check and return HTTP `202` |
| `PUT /api/v1/sites/{slug}/settings` | Update display name, source or public gateway settings |
| `PUT /api/v1/sites/{slug}/access` | Issue or revoke a site token as an administrator or linked account |

Reuse the variables from [local registration](#register-a-site-locally).

```powershell
curl.exe @curlOptions -X POST -H $authorization "$siteApi/sync"
docker compose logs --tail 50 hosting
```

## Configure the server

- Set `KINPIN_BASE_URL` in `.env` to your public HTTPS origin, for example `https://hosting.example.com`.
- Configure DNS and TLS for that host and `*.hosting.example.com`. Proxy both to `127.0.0.1:8790` and preserve the incoming `Host` header.
- Run one KinPin process per SQLite site database. Back up both Compose volumes. `hosting-state` holds service state and `kubo-data` holds pinned content.
- Budget for every verified version. A candidate can remain pinned in Kubo even when homepage verification fails.

For a standalone Go binary, run a dedicated Kubo node and configure a read-only local gateway as in [configure-kubo.sh](configure-kubo.sh). `KINPIN_KUBO_RPC` defaults to `http://127.0.0.1:5001` and `KINPIN_KUBO_GATEWAY` to `http://127.0.0.1:8080`. Compose sets up these connections automatically.

### State and recovery

SQLite stores accounts, site access, snapshots, comments and Telegram delivery jobs. Each site uses one row. A comment and its notification job commit together. The default database is `data/sites.sqlite` or `/state/sites.sqlite` in Compose.

Back up `<database-name>.site-token.key` alongside the database, for example `sites.sqlite.site-token.key`. KinPin needs this key to decrypt saved site tokens. Also keep the Telegram key for deployments that use it.

On first opening a new database, KinPin imports legacy JSON from `KINPIN_STATE_FILE` (default `data/sites.json`) in one transaction. It retains the file and uses SQLite on later starts. If import fails, startup stops before serving traffic. Fix the source and retry. For standalone deployments, `KINPIN_SQLITE_FILE` can override the database path. `branding.json` and `social.json` stay beside the legacy state path.

Stop the old instance and back up `hosting-state` first. The new version migrates per-site permissions in a transaction on the same volume. Each previous login retains its site access. Users can verify and link identities in account settings.

Use the pre-upgrade SQLite backup to run an older release. If a legacy release requires JSON, stop the service, export to a fresh file and point `KINPIN_STATE_FILE` at that file. JSON allows one identity per provider per site. Export fails if the site has multiple identities for the same provider. Keep the full SQLite backup for all account relationships.

```powershell
go run . export-sites ./data/sites.sqlite ./data/sites.rollback.json
```

### Upgrade with existing data

1. In the old project directory, use `docker compose ls` to confirm the project name. Replace `OLD_CONTAINER_NAME` below with the running container name and inspect the actual mounts. Older projects may use `kinpage-hosting` or `kinpin`. Keep bind mounts at their original paths and handle them separately from named volumes.

   ```bash
   docker inspect --format '{{range .Mounts}}{{println .Type .Name .Destination}}{{end}}' "OLD_CONTAINER_NAME"
   ```

2. Stop the old services. Back up both complete volumes and the original settings, including adjacent key files, tokens and the Kubo repository. Verify that you can restore them. Never allow two deployments to write to the same volume or run `down -v`.
3. In a copy of the configuration, rename `KINPAGE_HOSTING_*` variables to `KINPIN_*`. Preserve their values, especially the token, domain, public suffix and ports. Keep existing `KINPIN_*` variables. Resolve duplicates and retain the new names only. Do not regenerate the token.
4. Set `KINPIN_STATE_VOLUME` to the existing volume mounted at `/state` and `KINPIN_KUBO_VOLUME` to the one mounted at `/data/ipfs`. The upgrade expects an existing `sites.sqlite`. Only if the installation has always used JSON alone, set `KINPIN_REQUIRE_EXISTING=json` for the first import. Restore `sqlite` before the next start. Never substitute stale JSON for a missing database.
5. Keep the old project name (`kinpin` below). For ethna.me, use the [official deployment commands](#official-service-deployment) instead. The upgrade overlay checks existing volumes read-only with the runtime users before startup. If it fails, verify names, ownership and backups.

   ```bash
   docker compose -p kinpin -f compose.yaml -f compose.upgrade.yaml config --quiet
   docker compose -p kinpin -f compose.yaml -f compose.upgrade.yaml up -d --build
   ```

6. Use the original credentials to check the sites, snapshot history, pinned root CIDs and reader URLs. Confirm they survive a restart. To roll back, stop the new services, restore the entire pre-upgrade backup and settings, then start the old version.

### Official service deployment

This configuration requires the existing official volumes from the [upgrade steps](#upgrade-with-existing-data). For a fresh installation use the [new instance instructions](#start-a-new-instance).

The management API runs at `https://kinpin.eachroot.com`. With `KINPIN_PUBLIC_HOST_SUFFIX=--pin.ethna.me`, a hosted site uses `<slug>--pin.ethna.me` and a snapshot uses `<slug>--<snapshot-id>--pin.ethna.me`. Both fit the `*.ethna.me` certificate. [Cloudflare hostname coverage](https://developers.cloudflare.com/ssl/edge-certificates/universal-ssl/limitations/#hostname-coverage)

Set `KINPIN_BASE_URL=https://kinpin.eachroot.com`, the administrator token and the public suffix in the server's `.env`. Run from the deployment directory.

```bash
chmod 0644 configure-kubo.sh
docker compose -p kinpin -f compose.yaml -f compose.ethna.yaml -f compose.upgrade.yaml config --quiet
docker compose -p kinpin -f compose.yaml -f compose.ethna.yaml -f compose.upgrade.yaml up -d --build
curl -fsS -H 'Host: kinpin.eachroot.com' http://127.0.0.1:8790/healthz
```

`compose.ethna.yaml` connects Nginx to KinPin over `my_net`. Install [deploy/00-kinpin.conf](deploy/00-kinpin.conf) in Nginx's `conf.d`, run `nginx -t` and reload. Use the respective certificates for management and hosted sites. Restrict management origin requests to trusted reverse proxies. Public sites rely on the gateway origin check. [Health endpoint](https://kinpin.eachroot.com/healthz)

Compatible KinPage publishers connect to `wss://kinpin.eachroot.com/` during publishing or sync. KinPin retrieves content recursively over this direct IPFS connection. The Kubo management API remains on container loopback.

### Serve a snapshot through Ethna Gateway

1. Register a matching ENS name, such as `example.eth`.
2. Use the site token in [site settings](https://kinpin.eachroot.com/settings) and enable serving the verified version through the public gateway.
3. After verification, load the homepage and assets through the original address, for example `https://example.ethna.me/`. Check the `X-KinPin-Snapshot` response header for the snapshot served.

The console shows the ENS name and uses the public gateway address when you open or copy the site URL. Each historical snapshot retains its separate link.

While ENS still points to the same source, KinPin can continue serving pinned content during a temporary IPNS outage. With the option disabled, no verified copy, or a changed ENS target, the gateway resolves the public record normally. The browser keeps the original gateway host.

The production Compose overlay sets `KINPIN_ENS_GATEWAY_DOMAIN=ethna.me`. The [gateway](https://github.com/eachroot/ethna-gateway/blob/main/ethna.me.conf) requests enabled sites from KinPin and derives hostnames from registered single-label `.eth` names. Enabling one requires no per-site DNS or proxy change. Standalone installations can simply use hosted and snapshot URLs.

## Legacy comments on self-hosted instances

These steps apply only to self-hosted instances that already support article comments and still serve the original public endpoints. The [official proxy](deploy/00-kinpin.conf) returns HTTP `410` for `/comments.js`, `/comments.css` and `/api/v1/comments/`. Authorized users can [review historical messages](https://kinpin.eachroot.com/console/comments) in the hosted console.

For new discussions, [enable KinTalk in KinPage](https://docs.eachroot.org/kintalk/kinpage.html) or [embed KinTalk-kit](https://docs.eachroot.org/kintalk/embed.html). Historical KinPin messages stay in their original database. They do not become signed Nostr events.

The legacy widget displays the thread and submission form on the article page. It reads the public `article.json` in the same directory and combines its article ID with the embedded site identity. Path gateways, subdomain gateways and custom paths can therefore share a thread. Restricted gateways must allow the widget script, stylesheet and comment API.

On these installations, submissions enter the pending list in site settings. Approved comments appear when the browser next loads the thread. The embed contains only the public slug and service address. Keep the token in the management interface. Use a stable HTTPS address and back up comments with the site database.

### Review in a Telegram channel

Only use this workflow for the legacy service. Everyone in a public channel can see the bot's post before moderation. Use a private review channel if needed.

1. Create a dedicated bot with BotFather. Save its token in **Site settings → Article comments → Telegram review**. KinPin verifies the bot, registers the webhook and encrypts its credentials. A bot serves one site.
2. Make the bot a channel administrator with permission to post. For a public channel, enter its `@username` in KinPin. Generate a one-time command and post it to the channel within 15 minutes.
3. A channel administrator must confirm the link using the bot's button. Refresh KinPin settings. The person who confirmed becomes a reviewer. Site managers can edit the list by numeric Telegram user ID.
4. The bot posts incoming messages. Reviewers can approve or hide them in the channel. The original notification shows the latest status and loses its buttons after the first decision. Retry failed notifications in site settings.

Rotating the token for the same bot preserves the channel. After replacing or removing the bot, link a channel again. Historical messages stay in the moderation list.

Telegram needs a public HTTPS callback. By default it uses KinPin's HTTPS origin. Proxy the site-specific paths under `/api/v1/integrations/telegram/webhook/`. For local testing, set `KINPIN_TELEGRAM_WEBHOOK_URL` to a complete public base such as `https://hooks.example.com/api/v1/integrations/telegram/webhook`. [Telegram webhook reference](https://core.telegram.org/bots/api#setwebhook)

Back up the adjacent key file (normally `sites.sqlite.telegram.key`) with the database. Existing shared-bot deployments use `KINPIN_TELEGRAM_BOT_TOKEN` and `KINPIN_TELEGRAM_WEBHOOK_SECRET`.

KinPin stores notifications and comments together and resumes unfinished work after a restart. A send timeout can produce duplicate channel posts. Use the registered notification to moderate. The decision controls display on the legacy article page.
