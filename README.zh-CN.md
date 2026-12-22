<a name="kinpin邻存"></a>

# <img src="settings/assets/kinpin.svg" width="32" height="32" alt=""> KinPin 邻存

[English](README.md) · **简体中文** · [官网](https://kinpin.eachroot.org/zh/) · [EachRoot 森邻](https://github.com/eachroot)

**电脑关机后，读者也能打开你的 IPFS 网站。**

登记一次 ENS 或 IPNS 名称，邻存就会跟踪更新，把网页、图片和样式一起固定到在线节点。新版通过核验后，原来的托管网址才会切换到新快照。IPNS 私钥始终由你保管。

**[登记站点 →](https://kinpin.eachroot.com/activate)** · [核验在线副本](https://docs.eachroot.org/zh/kinpin/verify.html) · [自建服务](OPERATIONS.zh-CN.md) · [发布端 API](#发布端-api)

<p align="center"><img src="settings/assets/pinning-hero.webp" width="460" alt="网站的多层内容组合成一份快照"></p>

<a name="登记站点"></a>
<a name="网页开通"></a>

## 使用官方托管

1. **先发布一次。** 用 [KinPage 邻页](https://kinpage.eachroot.org/zh/)或其他 IPFS 工具发布站点。复制站点的 IPNS 名称或支持的 `.eth` 名称，另存完整发布路径，例如 `/ipfs/<根 CID>`，方便稍后核对。请让发布节点保持在线。
2. **[登记站点](https://kinpin.eachroot.com/activate)。** 用 Google、GitHub 或以太坊钱包登录，查看可用名额。选定站点标识（slug），填写站点的 ENS 或 IPNS 名称。只提供单篇文章的网址或固定的 CID，邻存就无法跟踪后续更新。
3. **[打开站点详情](https://kinpin.eachroot.com/console/sites)。** 核对发布来源。要让邻页自动请求同步，请复制站点令牌并妥善保管，然后在「站点设置 → 外部服务 → KinPin」填写 `https://kinpin.eachroot.com`、站点标识和对应令牌。其他发布工具可以调用同步接口，也可以等邻存定期检查。
4. **[核验在线副本](https://docs.eachroot.org/zh/kinpin/verify.html)。** 将已验证快照的根 CID 和子目录与发布路径逐项比对。先打开快照检查新文章和图片，再让发布电脑离线，打开托管网址复查。

[完整接入指南](https://docs.eachroot.org/zh/kinpin/connect.html) · [工作台总览](https://kinpin.eachroot.com/console) · [管理站点](https://kinpin.eachroot.com/console/sites) · [账号设置](https://kinpin.eachroot.com/console/access)

### 哪个网址发给读者

| 地址 | 读者看到的内容 |
| --- | --- |
| 托管网址 `https://<站点标识>--pin.ethna.me/` | 同一个地址始终提供最新核验通过的版本 |
| 快照网址 `https://<站点标识>--<快照编号>--pin.ethna.me/` | 在快照保留期间打开指定版本。请从工作台复制完整链接，快照编号和根 CID 是两个不同的值。 |

<a name="在原来的公共网关地址打开托管站点"></a>如果站点使用符合条件的单级 ENS 名称，读者还可以[通过 Ethna Gateway 访问已核验版本](OPERATIONS.zh-CN.md#在原来的公共网关地址打开托管站点)。对于使用原生 IPNS 的站点，读者可以直接打开托管网址或快照网址。只把公开网址发给读者，自己保管站点令牌。

## 查看状态和触发检查

```mermaid
flowchart TD
    A["邻页或其他工具发布站点"] --> B["把 ENS 或 IPNS 解析为 IPFS 路径"]
    B --> C["用 Kubo 递归固定整站"]
    C --> D["离线核验数据块并读取首页"]
    D -->|通过| E["托管网址切到新快照"]
    D -->|失败| F["保留上次核验通过的版本"]
```

默认每分钟检查一次。首份快照核验通过前，托管网址返回 `503`。站内文件随站点一起固定，外部资源仍由原网站提供。

| 状态 | 下一步 |
| --- | --- |
| `pending` / `syncing` | 等待检查或正在获取文件，请保持发布节点在线。 |
| `ready` | 比对当前快照和目标版本。即使能打开网页，也可能读到较早的版本。 |
| `degraded` | 读者仍可访问上次核验通过的版本。查看 `lastError`，检查能否从来源取得内容。 |
| `error` | 还没有可用快照。核对名称、文件和首页后再请求同步。 |

## 发布端 API

把 `Authorization: Bearer <站点令牌>` 发往管理服务，官方地址为 `https://kinpin.eachroot.com`。发布端只使用自己的站点令牌，请勿填入管理员令牌或向其他主机转发凭据。

- `POST /api/v1/sites/{slug}/sync` 请求同步。HTTP `202` 表示检查已经排队。
- `GET /api/v1/sites/{slug}` 返回托管网址 `url`、最近解析到的路径 `observed` 和已核验快照 `current`。如果只有 `observed` 与预期相同，还要等 `current.path` 与发布路径完全一致，包括子目录。
- `current.cid` 是已验证的根 CID，`current.url` 是当前快照的网址，`snapshots[].url` 是各个保留版本的快照网址。

[接入示例](https://docs.eachroot.org/zh/developers/api.html) · [完整接口文档](API.md) · <a name="管理员通过接口登记"></a>[管理员在本机登记站点](OPERATIONS.zh-CN.md#管理员通过接口登记)

## 服务器配置

<a name="保留已有数据升级"></a>**已有部署请先[核对并备份两个数据卷](OPERATIONS.zh-CN.md#保留已有数据升级)。** 直接更换 Compose 项目名可能会创建空卷。

- <a name="本地启动"></a>[用 Docker Compose 启动新实例](OPERATIONS.zh-CN.md#本地启动)，再[配置 DNS、HTTPS 和 Kubo](OPERATIONS.zh-CN.md#服务器配置)。
- <a name="sqlite-站点状态"></a>[备份 SQLite、密钥和固定内容](OPERATIONS.zh-CN.md#sqlite-站点状态)。
- <a name="官方服务与公开站点部署"></a>沿用现有服务的数据卷，[部署官方站点配置](OPERATIONS.zh-CN.md#官方服务与公开站点部署)。
- <a name="前端设计预览"></a>[预览界面](OPERATIONS.zh-CN.md#前端设计预览)、<a name="超级管理员与品牌"></a>[设置品牌](OPERATIONS.zh-CN.md#超级管理员与品牌)或<a name="启用-google-和-github-登录"></a>[启用 Google 和 GitHub 登录](OPERATIONS.zh-CN.md#启用-google-和-github-登录)。
- [管理账号、令牌和站点](OPERATIONS.zh-CN.md#账号与站点授权)。删除登记会清除该站点的历史记录，Kubo 中已固定的内容仍然保留。

## 在文章页开放评论

新接入请用 [KinTalk 邻语](https://github.com/eachroot/kintalk)。用邻页发布时可[启用评论插件](https://docs.eachroot.org/zh/kintalk/kinpage.html)，自己维护模板时可[嵌入一次 KinTalk-kit](https://docs.eachroot.org/zh/kintalk/embed.html)。[KinTalk-kit 源码](https://github.com/eachroot/kintalk-kit)

[邻存官方入口](deploy/00-kinpin.conf)已停用旧评论脚本、样式和匿名投稿，`/comments.js`、`/comments.css` 和 `/api/v1/comments/` 均返回 HTTP `410`。有权限的用户仍可在工作台查看和审核历史留言。历史留言不会自动变成 Nostr 签名事件。

[旧评论组件](OPERATIONS.zh-CN.md#旧版自建评论)和<a name="在-telegram-频道审核"></a>[Telegram 频道审核](OPERATIONS.zh-CN.md#在-telegram-频道审核)仅适用于仍开放旧接口的自建实例。

## 实现参考

[邻存](tracker.go)解析来源名称，递归固定整站，离线遍历本地 DAG 核对数据块，再从本地网关读取 `index.html`。[托管请求](gateway.go)使用已保存的 CID 路径。[Kubo RPC](https://docs.ipfs.tech/reference/kubo/rpc/) · [Kubo 网关配置](https://github.com/ipfs/kubo/blob/v0.43.2/docs/config.md#gateway)
