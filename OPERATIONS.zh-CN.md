# 邻存部署与维护

[English](OPERATIONS.md) · **简体中文** · [返回项目首页](README.zh-CN.md) · [接口文档](API.md)

已有站点请先看[保留已有数据升级](#保留已有数据升级)。如果只想托管个人网站，可以直接[登记站点](https://kinpin.eachroot.com/activate)，无需运行下列命令。

[启动新实例](#本地启动) · [登记测试站点](#管理员通过接口登记) · [服务器配置](#服务器配置) · [备份与恢复](#sqlite-站点状态) · [旧版自建评论](#旧版自建评论)

## 本地启动

安装带 Compose 的 Docker，在仓库根目录用 PowerShell 运行。首次启动需要联网下载镜像。[简明自建指南](https://docs.eachroot.org/zh/hosting/kinpin.html)

以下命令只用于新建实例。Compose 项目名为 `kinpin`，默认数据卷为 `kinpin_hosting-state` 与 `kinpin_kubo-data`。已有站点请先按下方「保留已有数据升级」操作，直接更换项目名会创建空卷。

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

服务就绪后，健康检查应返回 HTTP `200` 和 `{"status":"ok"}`。首次启动时如 Kubo 尚未就绪，稍后重试。`KINPIN_TOKEN` 是管理员令牌，必须至少 32 字符且不含空白，请妥善保管 `.env`，不要提交到 Git。

Compose 会运行独立的 Kubo 节点。HTTP 服务监听本机 8790 端口，Kubo 的管理 API 和只读网关都留在容器的回环地址上。

首页 `/`（也可从 `/sites/` 打开）展示站点固定流程，提供开通与工作台入口。`/activate` 用于登记站点，`/console` 是工作台概览。在 `/console/sites` 可以查找站点、核对同步结果并复制访问网址，在 `/console/access` 可以查看账户及关联已有站点。`/console/comments` 用于管理历史留言。`/admin` 供超级管理员查看全站站点、签发客户开通码和修改品牌。原有的 `/settings` 仍可进入站点管理。

### 前端设计预览

装好 [go.mod](go.mod) 指定的 Go 工具链后，另开一个 PowerShell 终端，在仓库根目录运行。使用本终端的 `KINPIN_TOKEN` 登录控制台，预览的站点状态保存在 `data/design-preview/sites.sqlite`。[打开本地控制台](http://localhost:18879/console)

```powershell
$env:KINPIN_TOKEN = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
$env:KINPIN_LISTEN = '127.0.0.1:18879'
$env:KINPIN_BASE_URL = 'http://localhost:18879'
$env:KINPIN_STATE_FILE = 'data/design-preview/sites.json'
$env:KINPIN_DEV_ASSETS = '1'
go run .
```

首页和控制台由同一个 Go 服务提供，构建时会把 `settings/` 下用到的网页、脚本、字体和媒体打包进二进制。开启本地资源模式后，保存 `settings/` 内的 HTML、CSS 或 JavaScript 即可刷新预览。需要测试实际固定时，可使用上面的 Docker Compose 启动方式。

## 超级管理员与品牌

在服务端设置 `KINPIN_ADMIN_USERNAME`（默认 `admin`）和 `KINPIN_ADMIN_PASSWORD`，重启服务后用这组账号和密码登录 `/admin`。密码留空时，管理员账号登录不可用。在「品牌设置」里可修改名称和主色，上传品牌标志和浏览器图标。保存后应用到首页、登录页和工作台，并保存在 `KINPIN_STATE_FILE` 所在目录的 `branding.json` 中。图片支持 PNG、WebP、JPEG、SVG 和 ICO，每个文件最多 2 MiB。名字和主色留空时沿用部署默认。

未配置品牌时，页面使用 KinPin。自托管实例优先使用管理员保存的品牌，其次使用部署环境变量中的默认外观。在 Docker Compose 中，`KINPIN_BRAND_ASSETS_DIR` 指向宿主机图片目录，容器内从 `/brand` 读取这些文件。

```dotenv
KINPIN_BRAND_NAME="示例站点托管"
KINPIN_BRAND_COLOR='#225FB5'
KINPIN_BRAND_ASSETS_DIR=./brand
KINPIN_BRAND_LOGO_FILE=/brand/logo.svg
KINPIN_BRAND_ICON_FILE=/brand/favicon.png
```

使用 Nginx 时，仓库里的 KinPin 配置为品牌保存接口设有 6 MiB 请求上限，足够连同表单上传两个 2 MiB 图片。Google 和 GitHub 授权页的应用名称在各自的 OAuth 应用设置里填写。

## 账号与站点授权

### 网页开通

1. 打开本实例的 `/activate`，用钱包签名或已启用的社交账号登录。自助开通默认开启，每个账号默认有 1 个站点名额。
2. 填入站点标识和已发布的 ENS 或 IPNS 名称。登记后从站点详情复制站点令牌供发布客户端使用。
3. 以后用登记时的账号登录，即可查看和管理站点。符合条件的单级 `.eth` 来源可以按需启用公共网关。原生 IPNS 来源可以使用 KinPin 的托管和快照网址。

超级管理员可在「开通与额度」设置全站开关与账号名额。已签发的旧版开通码仍可在原有效期内兑换。

在站点详情点击「查看令牌」，即可查看并复制当前站点令牌。管理员和已关联的账号可以查看。旧版令牌在发布客户端下一次用原令牌请求 KinPin 时自动加密保存。

钱包、GitHub 和 Google 可以在「账号设置」关联为同一 KinPin 账号的登录方式。关联时须签名或完成平台授权。两种身份已各自拥有 KinPin 账号时，确认合并后即可用任一种登录方式访问两个账号原有的站点。钱包登录使用链下签名，当前支持普通 Ethereum 钱包账户。[Sign-In with Ethereum](https://eips.ethereum.org/EIPS/eip-4361)

用钱包或社交账号登录后，在「账号设置」输入站点令牌，可以将已有站点授权给当前账号。解除某种登录方式后，原账号仍可用其余方式管理原有站点。

在「站点设置」可以更改显示名称和 ENS/IPNS 发布来源。更改来源会重新核验，历史快照保留。站点标识填错时，管理员或关联账号可删除登记，再用正确的标识重新登记。删除会释放站点名额并清除该站点的快照记录、评论和绑定，Kubo 中的固定内容继续保留，并计入存储用量。

### 启用 Google 和 GitHub 登录

分别注册所需的平台应用。在部署环境的 `.env` 中填入对应的 Client ID 和 Client Secret，再重建并重启 KinPin 服务。回调地址以 `KINPIN_BASE_URL` 为源站，拼接各平台对应的路径。下表使用官方生产域名，自建时请换成自己的管理域名。

| 平台 | 环境变量 | 回调地址 |
| --- | --- | --- |
| Google Web OAuth Client | `KINPIN_GOOGLE_CLIENT_ID` 和 `KINPIN_GOOGLE_CLIENT_SECRET` | `https://kinpin.eachroot.com/auth/social/google/callback` |
| GitHub OAuth App | `KINPIN_GITHUB_CLIENT_ID` 和 `KINPIN_GITHUB_CLIENT_SECRET` | `https://kinpin.eachroot.com/auth/social/github/callback` |

每个平台可独立启用。社交登录在生产环境使用 HTTPS，本地测试可用 `http://localhost` 搭配预览服务的端口。KinPin 保存用于匹配站点的账号标识摘要。社交会话保存在服务进程中，服务重启后重新登录，已有的关联继续有效。[Google 配置文档](https://developers.google.com/identity/openid-connect/openid-connect) · [GitHub OAuth App 配置文档](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app)

## 管理员通过接口登记

以下 PowerShell 示例使用新实例的 `.env` 和本机默认端口。将 `example.eth` 换成自己发布的可解析名称，`example` 换成需要的站点标识。使用其他标识时，一并替换示例中的路径和主机名。不要将管理员令牌交给发布客户端。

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

`slug` 是托管地址里的站点名。`source` 接受由 ASCII 标签组成的 `.eth` 名称、IPNS 公钥名称，以及 `/ipns/名称` 或 `ipns://名称`。ENS 在 Compose 中默认走现有的 `dns.ethna.me` DNSLink 解析服务，可用 `KINPIN_ENS_DOH` 指向自己的另一个解析器。

首次登记会立即排队。重复执行上方读取 `$site` 的最后两行，等 `status` 变成 `ready`，`url` 就可以打开，`current.url` 指向这次核验通过的固定版本。浏览器可直接使用 `http://example.localhost:8790/`。命令行也可以显式指定本机地址。

```powershell
curl.exe --noproxy example.localhost --resolve 'example.localhost:8790:127.0.0.1' $site.url
```

| 地址 | 用途 |
| --- | --- |
| `http://example.localhost:8790/` | 始终显示当前已核验的版本 |
| `http://example--<快照编号>.localhost:8790/` | 始终读取指定历史版本，完整地址见 `snapshots[].url` |

图片、CSS 和文章页面可以通过同一地址的路径读取，例如 `/assets/cover.png`。目录里的站内资源随站点一同固定，外部链接仍由其原网站提供。

## 查看状态和触发检查

服务默认每分钟查询一次源名称。若新 CID 缺文件、首页无法读取或源名称暂时解析失败，访客仍可访问已通过核验的版本。每次发布仍需让源文件在线足够久，以便托管节点取得全部数据。

| 状态 | 含义 |
| --- | --- |
| `pending` / `syncing` | 等待检查或正在解析、固定、核验 |
| `ready` | 当前版本可从托管节点打开 |
| `degraded` | 最新一次检查遇到问题，托管链接仍提供最近一次已核验的版本 |
| `error` | 检查失败，站点还没有可以提供的快照 |

核验时比对完整的 `current.path`，包括子目录，再打开快照检查首页、文章和图片。[核验指南](https://docs.eachroot.org/zh/kinpin/verify.html)

`observed` 是这次解析得到的 IPFS 路径，`current` 是当前对外提供的快照（已核验）。`lastError` 会记录失败原因。托管网址在首个完整快照入库前返回 HTTP 503。

API 使用 `Authorization: Bearer <令牌>`。客户可用钱包或网页登录会话在名额内自行登记。托管网址和快照网址可直接访问。客户令牌可以查看、同步和配置获授权的站点。

| 方法与路径 | 功能 |
| --- | --- |
| `GET /healthz` | 查看 HTTP 服务是否运行 |
| `GET /api/v1/sites` | 列出当前令牌可查看的站点 |
| `POST /api/v1/sites` | 用 `slug` 和 `source` 登记站点 |
| `POST /api/v1/sites/activation-codes` | 使用管理员令牌签发一次性开通码 |
| `GET /api/v1/sites/{slug}` | 查看站点状态、托管网址和历史快照 |
| `POST /api/v1/sites/{slug}/sync` | 立即排队检查，返回 HTTP 202 |
| `PUT /api/v1/sites/{slug}/settings` | 更新显示名称、来源或公共网关设置 |
| `PUT /api/v1/sites/{slug}/access` | 使用管理员令牌或关联账号为站点发放或撤销客户令牌 |

```powershell
curl.exe @curlOptions -X POST -H $authorization "$siteApi/sync"
docker compose logs --tail 50 hosting
```

## 服务器配置

- 在 `.env` 把 `KINPIN_BASE_URL` 改成对外 HTTPS 地址，例如 `https://hosting.example.com`。
- 给该域名及其通配子域 `*.hosting.example.com` 配置 DNS 和 TLS。在服务器反向代理中把它们转发到 `127.0.0.1:8790`，保留访问者请求的 `Host`。
- 每份 SQLite 站点数据库由一个 KinPin 进程使用。为 `hosting-state` 和 `kubo-data` 两个 Compose 数据卷做备份，分别保存业务状态和已固定的 IPFS 内容。
- 当前会保留全部已通过核验的版本。遇到首页校验失败时，候选数据也可能已经固定在 Kubo 中。部署时预留磁盘空间。

如果直接运行 Go 二进制，先准备独立的 Kubo 实例，并按 [configure-kubo.sh](configure-kubo.sh) 配置只读本地网关。程序默认连接 `http://127.0.0.1:5001` 和 `http://127.0.0.1:8080`，可用 `KINPIN_KUBO_RPC`、`KINPIN_KUBO_GATEWAY` 覆盖。Docker Compose 会自动配置这些参数。

### SQLite 站点状态

账号、站点授权、快照、评论和 Telegram 投递任务存入 SQLite。每个站点使用一行，评论与投递任务在同一次写入中保存。默认数据库为 `data/sites.sqlite`，Compose 内为 `/state/sites.sqlite`。

令牌的查看副本以密文保存在站点数据库中。迁移或还原数据库时一并保留同目录下的 `<数据库文件名>.site-token.key`，例如 `sites.sqlite.site-token.key`。

首次打开新数据库时，KinPin 在一个事务中导入 `KINPIN_STATE_FILE` 指向的旧 JSON，默认是 `data/sites.json`。导入后保留原文件，后续启动读取 SQLite。导入失败会在开始提供服务前报错，修复源文件后可以重启重试。直接运行程序时，可以用 `KINPIN_SQLITE_FILE` 指定数据库位置。品牌和社交登录配置保存在旧 JSON 所在目录的 `branding.json` 和 `social.json`。

从旧版升级时，先停止旧 KinPin 实例并备份 `hosting-state`。新版使用同一个数据卷，在事务中迁移旧的逐站授权。每种旧登录身份保留原有的站点权限，身份绑定由用户在「账号设置」验证后完成。

旧版 KinPin 使用升级前的 SQLite 备份启动。需要导出为旧 JSON 时，先停止实例，并将 `KINPIN_STATE_FILE` 指向下方命令生成的新文件。旧 JSON 支持每站每个平台一个身份。若站点授权包含同平台的多个身份，导出会报错。SQLite 备份保留完整的账号关系。

```powershell
go run . export-sites ./data/sites.sqlite ./data/sites.rollback.json
```

### 保留已有数据升级

1. 在旧目录先核对实际挂载。用 `docker compose ls` 找到旧项目名，再把下方 `OLD_CONTAINER_NAME` 换成旧容器名后，检查卷名和挂载路径。老项目可能叫 `kinpage-hosting`，也可能早已使用 `kinpin`。若为绑定目录，保留原路径并另行核对挂载，不能把目录名当作卷名。

   ```bash
   docker inspect --format '{{range .Mounts}}{{println .Type .Name .Destination}}{{end}}' "OLD_CONTAINER_NAME"
   ```

2. 停止旧服务，备份两个完整卷及原配置。保留数据库旁的密钥、令牌和 Kubo 仓库，确认备份可还原。切勿让两套服务同时写入同一卷，也不要运行 `down -v`。
3. 在配置副本里把 `KINPAGE_HOSTING_*` 的前缀改为 `KINPIN_*`，保留原值，尤其是令牌、公开域名、托管后缀和端口。原本以 `KINPIN_` 开头的配置保持不变。若新旧变量同时存在，核对后仅保留新变量。不要用首次安装脚本生成新令牌。
4. 把原来挂到 `/state` 的卷名填入 `KINPIN_STATE_VOLUME`，挂到 `/data/ipfs` 的卷名填入 `KINPIN_KUBO_VOLUME`。升级配置默认要求已有 `sites.sqlite`。仅在确认原实例始终只使用 `sites.json` 时，首次导入可设 `KINPIN_REQUIRE_EXISTING=json`。成功导入后立即改回 `sqlite` 再启动。数据库缺失时不要用旧 JSON 顶替。
5. 保留原项目名，以下以 `kinpin` 为例。自建环境执行下方命令，ethna.me 环境使用[官方服务部署](#官方服务与公开站点部署)中的组合。升级配置只挂载现有卷，先以只读方式检查实际运行用户能否读取数据，再启动服务。检查失败时先核对卷名、所有者和备份。

   ```bash
   docker compose -p kinpin -f compose.yaml -f compose.upgrade.yaml config --quiet
   docker compose -p kinpin -f compose.yaml -f compose.upgrade.yaml up -d --build
   ```

6. 用原凭据验证站点列表、历史快照、已固定的根 CID 和读者地址。确认重启后结果一致。若需回退，先停止新服务，恢复升级前的一整套备份和配置，再用旧版本启动。

### 官方服务与公开站点部署

以下配置专用于已有官方部署。先按[升级步骤](#保留已有数据升级)指定两个现有数据卷，不要用它初始化新实例。

`https://kinpin.eachroot.com` 提供管理 API。配置 `KINPIN_PUBLIC_HOST_SUFFIX=--pin.ethna.me` 后，托管地址使用 `<slug>--pin.ethna.me`，历史版本使用 `<slug>--<快照编号>--pin.ethna.me`。这些地址共用 Cloudflare 的 `*.ethna.me` 证书。 [Cloudflare Universal SSL 覆盖范围](https://developers.cloudflare.com/ssl/edge-certificates/universal-ssl/limitations/#hostname-coverage)

在服务器的项目目录，将 `.env` 的 `KINPIN_BASE_URL` 设为 `https://kinpin.eachroot.com`，填入管理员令牌并设置上述托管后缀。按以下命令启动生产配置。

```bash
chmod 0644 configure-kubo.sh
docker compose -p kinpin -f compose.yaml -f compose.ethna.yaml -f compose.upgrade.yaml config --quiet
docker compose -p kinpin -f compose.yaml -f compose.ethna.yaml -f compose.upgrade.yaml up -d --build
curl -fsS -H 'Host: kinpin.eachroot.com' http://127.0.0.1:8790/healthz
```

`compose.ethna.yaml` 让 Nginx 通过 `my_net` 网络访问托管服务。安装 [deploy/00-kinpin.conf](deploy/00-kinpin.conf) 到 Nginx 的 `conf.d`，运行 `nginx -t` 检查后再重载。管理域名和公开站点分别使用各自的 TLS 证书。管理入口应仅允许可信反向代理回源，公开站点使用网关的回源校验。健康入口为 [kinpin.eachroot.com/healthz](https://kinpin.eachroot.com/healthz)。

该部署使用 `wss://kinpin.eachroot.com/` 提供 IPFS 节点直连。支持此功能的 KinPage 在发布或触发同步时会连接这一入口，KinPin 通过该连接递归拉取内容。Kubo 管理 API 仍监听容器回环地址。

### 在原来的公共网关地址打开托管站点

1. 登记来源时选用对应的 ENS 名称，例如 `example.eth`。
2. 用站点令牌打开 [KinPin 站点设置](https://kinpin.eachroot.com/settings)。勾选「通过公共网关提供已核验版本」并保存。
3. 确认当前发布的版本已核验，再用原地址打开首页和站内资源。例如 `https://example.ethna.me/` 响应中的 `X-KinPin-Snapshot` 标明本次读取的快照。

控制台为有公共网关的站点显示 ENS 名称。打开或复制站点网址时使用公共网关地址，历史快照各自提供固定版本的链接。

只要 ENS 的内容记录仍指向该快照的来源，KinPin 就能在 IPNS 暂时解析失败时继续提供已固定版本。网关会在关闭设置、尚未核验或 ENS 改指其他来源时按公开记录正常解析。浏览器地址始终使用原来的网关域名。

生产 Compose 覆盖文件将 `KINPIN_ENS_GATEWAY_DOMAIN` 设为 `ethna.me`。公共网关统一向 KinPin 请求已启用的站点。主机名由登记的单级 `.eth` 来源推导，保存设置时无需增加 DNS 记录或更新代理配置。独立部署可以仅使用 KinPin 的托管和快照网址。[Ethna Gateway 的 Nginx 配置](https://github.com/eachroot/ethna-gateway/blob/main/ethna.me.conf)

## 旧版自建评论

以下步骤仅适用于原本启用了文章评论、仍提供旧脚本和投稿接口的自建实例。邻存[官方代理](deploy/00-kinpin.conf)对 `/comments.js`、`/comments.css` 和 `/api/v1/comments/` 返回 HTTP `410`。官方工作台仍支持按原有权限[查看与审核历史留言](https://kinpin.eachroot.com/console/comments)。

新站点请[用邻页启用 KinTalk](https://docs.eachroot.org/zh/kintalk/kinpage.html)，或在静态站点[嵌入 KinTalk-kit](https://docs.eachroot.org/zh/kintalk/embed.html)。旧留言保存在邻存数据库里，不会自动转换为 Nostr 签名事件。

在保留旧接口的实例上，文章页直接显示评论和留言表单。组件读取页面同目录的公开 `article.json`，用其中的文章 ID 和嵌入代码里的站点登记查询评论。因此路径网关、子域名网关和文章自定义路径可以共用同一串。已开启脚本或联网限制的网关需要允许加载 KinPin 的脚本、样式和评论接口。

这些旧版自建实例收到的留言会进入站点设置的「待审核」列表。站主批准后，浏览器下次加载评论列表即可看到留言。站点令牌用于管理页面，嵌入代码只包含公开的站点标识和服务地址。评论随站点数据库保存，使用同一数据卷备份。面向公网的网站应使用固定的 KinPin HTTPS 地址。

### 在 Telegram 频道审核

仅限保留旧评论功能的实例。公开频道的读者能看到 Bot 发出的待审核原文，如需保密，请使用私密审核频道。

1. 在 BotFather 为站点创建专用 Bot。在 KinPin 打开「站点设置 → 文章评论 → Telegram 审核」，填写令牌并保存。KinPin 验证 Bot 身份、注册本站 Webhook，并加密保存凭据。每个 Bot 可绑定一个站点。
2. 将 Bot 加到审核频道，设为管理员并开启发帖权限。使用公开频道时，在 KinPin 填写频道的 `@用户名`。生成一次性命令并发到该频道。命令 15 分钟内有效。
3. 由频道管理员点击 Bot 发出的「确认绑定」，再刷新 KinPin 设置。确认者自动加入站点审核名单。站点管理者可以按 Telegram 数字用户 ID 修改名单。
4. 绑定后，Bot 会推送新收到的留言。审核人可以在频道点「通过」或「隐藏」。原帖显示最新审核状态，首次审核完成后移除按钮。在站点设置里，可以重新发送之前未能送达的通知。

为同一个 Bot 保存新令牌可以继续使用已有频道。更换或移除 Bot 后，重新绑定频道即可继续审核，旧留言保存在站点的审核列表中。

平台需要一个可公网访问的 HTTPS 回调入口。默认使用 KinPin 的 HTTPS 主地址，反向代理需要转发 `/api/v1/integrations/telegram/webhook/` 下的站点路径。本地联调可用 `KINPIN_TELEGRAM_WEBHOOK_URL` 指定公网入口的完整基础地址，例如 `https://hooks.example.com/api/v1/integrations/telegram/webhook`。 [Telegram Webhook](https://core.telegram.org/bots/api#setwebhook)

备份站点数据库时同时保存同目录的密钥文件，默认是 `sites.sqlite.telegram.key`。已有的实例级共享 Bot 通过 `KINPIN_TELEGRAM_BOT_TOKEN` 和 `KINPIN_TELEGRAM_WEBHOOK_SECRET` 接入。

评论与通知任务一起保存在站点数据库中。KinPin 重启后会恢复未完成的任务。发送超时可能在频道产生重复帖，已登记的原帖可以操作。

审核结果决定留言是否出现在旧版站点的文章页。
