<a name="kinpin邻存"></a>

# <img src="settings/assets/kinpin.svg" width="32" height="32" alt=""> KinPin

**English** · [简体中文](README.zh-CN.md) · [Website](https://kinpin.eachroot.org/) · [EachRoot](https://github.com/eachroot)

**Keep a verified copy of your IPFS site online.**

Readers can open your site even when your publishing computer is off. KinPin follows an ENS or IPNS name, pins the pages, images and styles, and switches the public address to a new version only after verifying it. You keep your IPNS private key.

**[Register a site →](https://kinpin.eachroot.com/activate)** · [Verify a copy](https://docs.eachroot.org/kinpin/verify.html) · [Self-host](OPERATIONS.md) · [Publisher API](#publisher-api)

<p align="center"><img src="settings/assets/pinning-hero.webp" width="460" alt="Layers of an IPFS site kept together as a snapshot"></p>

<a name="登记站点"></a>
<a name="网页开通"></a>

## Use the hosted service

1. **Publish once.** Use [KinPage](https://kinpage.eachroot.org/) or another IPFS publisher. Copy the site's IPNS name or supported `.eth` name. Save the full published path, such as `/ipfs/<root-cid>`, so you can verify the copy later. Keep the publishing node online.
2. **[Register the name](https://kinpin.eachroot.com/activate).** Sign in with Google, GitHub or an Ethereum wallet and check your allowance. Choose a site identifier (slug). Enter the name that tracks updates. A single article URL or a fixed CID cannot follow future versions.
3. **[Open your site](https://kinpin.eachroot.com/console/sites).** Check the source. For automatic sync in KinPage, copy the site token privately. Under **Site Settings → External Services → KinPin**, enter `https://kinpin.eachroot.com`, the slug and its matching token. Other tools can request a sync or wait for the next scheduled check.
4. **[Verify the new version](https://docs.eachroot.org/kinpin/verify.html).** Compare the verified root CID and any subdirectory with the original path. Open the snapshot and check the new article and an image. Then open the public site with the publishing computer offline.

[Full setup guide](https://docs.eachroot.org/kinpin/connect.html) · [Console overview](https://kinpin.eachroot.com/console) · [Manage sites](https://kinpin.eachroot.com/console/sites) · [Manage account access](https://kinpin.eachroot.com/console/access)

### Which address should I share?

| Address | What readers get |
| --- | --- |
| Hosted site, `https://<slug>--pin.ethna.me/` | The latest verified version at a stable address |
| Snapshot, `https://<slug>--<snapshot-id>--pin.ethna.me/` | One specific version while retained. Copy the exact link from the console. The snapshot ID differs from the root CID. |

<a name="在原来的公共网关地址打开托管站点"></a>Eligible single-label ENS names can also [serve a verified snapshot through Ethna Gateway](OPERATIONS.md#serve-a-snapshot-through-ethna-gateway). Native IPNS sites can use the hosted and snapshot URLs directly. Share only the public link. Keep the site token private.

<a name="查看状态和触发检查"></a>

## Check what KinPin is serving

```mermaid
flowchart TD
    A["Publish with KinPage or another tool"] --> B["Resolve ENS or IPNS to an IPFS path"]
    B --> C["Pin the full site with Kubo"]
    C --> D["Verify local blocks and read index.html"]
    D -->|Pass| E["Serve the new snapshot"]
    D -->|Fail| F["Keep the previous verified copy"]
```

The default check interval is one minute. A hosted URL returns `503` until a first snapshot passes verification. External assets still depend on their original hosts.

| Status | Next step |
| --- | --- |
| `pending` / `syncing` | Leave the source online while KinPin retrieves the files. |
| `ready` | Compare the active snapshot with the intended publication. A working URL alone can still show an earlier version. |
| `degraded` | The last verified version is still available. Check `lastError` and restore access to the source. |
| `error` | No snapshot has passed. Check the name, files and homepage, then request another sync. |

## Publisher API

Send `Authorization: Bearer <site-token>` to the management origin, `https://kinpin.eachroot.com` for the hosted service. Keep the administrator token out of publishing clients. Never forward credentials to a different host.

- `POST /api/v1/sites/{slug}/sync` queues a check. HTTP `202` confirms that the request is queued.
- `GET /api/v1/sites/{slug}` returns the public `url`, latest `observed` path and verified `current` snapshot. Wait for `current.path` to match the published path, including any subdirectory. `observed` can change before verification completes.
- `current.cid` identifies the verified root. `current.url` opens that snapshot and `snapshots[].url` lists retained versions.

[API guide](https://docs.eachroot.org/developers/api.html) · [Full HTTP reference in Chinese](API.md) · <a name="管理员通过接口登记"></a>[Register a site as an administrator](OPERATIONS.md#register-a-site-locally)

<a name="服务器配置"></a>

## Server configuration

<a name="保留已有数据升级"></a>**Existing installation?** [Identify and back up both volumes before upgrading](OPERATIONS.md#upgrade-with-existing-data). Changing the Compose project name can start a new instance with empty volumes.

- <a name="本地启动"></a>[Start a new instance with Docker Compose](OPERATIONS.md#start-a-new-instance) and [configure DNS, HTTPS and Kubo](OPERATIONS.md#configure-the-server).
- <a name="sqlite-站点状态"></a>[Back up SQLite, keys and pinned data](OPERATIONS.md#state-and-recovery).
- <a name="官方服务与公开站点部署"></a>[Deploy the official gateway configuration](OPERATIONS.md#official-service-deployment) using the existing service volumes.
- <a name="前端设计预览"></a>[Preview the UI](OPERATIONS.md#preview-the-ui), <a name="超级管理员与品牌"></a>[configure branding](OPERATIONS.md#admin-and-branding) or <a name="启用-google-和-github-登录"></a>[enable Google and GitHub sign-in](OPERATIONS.md#google-and-github-sign-in).
- [Manage accounts, tokens and site deletion](OPERATIONS.md#accounts-and-site-access). Deleting a registration removes its history but leaves pinned content in Kubo.

<a name="在文章页开放评论"></a>

## Comments on your site

Use [KinTalk](https://github.com/eachroot/kintalk) for new discussions. [Enable comments in KinPage](https://docs.eachroot.org/kintalk/kinpage.html) or [embed KinTalk-kit](https://docs.eachroot.org/kintalk/embed.html) once in your article template. [KinTalk-kit source](https://github.com/eachroot/kintalk-kit)

The [official KinPin proxy](deploy/00-kinpin.conf) returns HTTP `410` for `/comments.js`, `/comments.css` and `/api/v1/comments/`. Authorized users can still view and moderate historical comments in the console. Those messages do not become signed Nostr events.

Only self-hosted installations that still serve the old endpoints can use the [legacy widget](OPERATIONS.md#legacy-comments-on-self-hosted-instances) and <a name="在-telegram-频道审核"></a>[review comments in Telegram](OPERATIONS.md#review-in-a-telegram-channel).

<a name="实现参考"></a>

## Implementation

[KinPin](tracker.go) resolves the name, pins the full directory recursively, traverses the local DAG offline and reads `index.html` from the local gateway. [Hosted requests](gateway.go) use the saved CID path. [Kubo RPC](https://docs.ipfs.tech/reference/kubo/rpc/) · [Kubo gateway configuration](https://github.com/ipfs/kubo/blob/v0.43.2/docs/config.md#gateway)
