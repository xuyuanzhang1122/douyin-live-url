# douyin-live-url

### 目前暂不推荐使用web ui进行使用，各位若想使用可以自行更改

[![CI](https://github.com/xuyuanzhang1122/douyin-live-url/actions/workflows/ci.yml/badge.svg)](https://github.com/xuyuanzhang1122/douyin-live-url/actions/workflows/ci.yml)

抖音直播分享链接解析工具。它把手机端复制出来的长分享文案、短链或
`live.douyin.com` 链接解析成结构化结果，并尽量拿到真正可打开的 Web 直播间地址：

```text
https://live.douyin.com/{web_room_id}
```

项目当前只做链接解析，不做录制。后续可以把 `canonical_url`、`room_id`、
`web_room_id` 接到监控或录制模块里。

## 功能

- 支持完整抖音手机分享文案、短链、`live.douyin.com` 链接。
- 默认使用本机 Chrome/Edge 无头浏览器解析跳转。
- Web UI 可以填写 Cookie，并注入到无头浏览器上下文。
- 如果只解析到 `room_id`，不会伪造成 `live.douyin.com/{room_id}`。
- 提供 CLI、HTTP API、React Web UI。
- GitHub Actions 自动测试并在 tag 推送时发布 release 包。

## 从 Release 运行

在 GitHub Releases 下载对应系统的压缩包，解压后运行：

```powershell
.\dyresolve.exe -listen :8080
```

然后打开：

```text
http://127.0.0.1:8080
```

Linux/macOS:

```bash
./dyresolve -listen :8080
```

Release 包里已经包含构建好的 `web/dist`，无需再安装 Node.js。

## 从源码运行

需要 Go、Node.js，以及本机已安装 Chrome 或 Edge。

```powershell
cd web
npm install
npm run build
cd ..
go run ./cmd/dyresolve -listen :8080
```

打开：

```text
http://127.0.0.1:8080
```

查看后端检测到的能力：

```powershell
Invoke-RestMethod http://127.0.0.1:8080/capabilities
```

示例返回：

```json
{
  "server_cookie_domains": [],
  "browser_fallback": true,
  "browser_executable": "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
  "ai_diagnostics": false
}
```

## Cookie

Web UI 右侧有 Cookie 面板。填写后，每次点击“解析链接”都会把 Cookie 传给
`POST /resolve`，后端会把 Cookie 注入无头浏览器，再访问抖音页面。

CLI 也支持启动时传 Cookie：

```powershell
go run ./cmd/dyresolve -cookie "live.douyin.com=sessionid=xxx; ttwid=xxx" "<分享文案>"
```

项目只读取用户提供的 Cookie，不做登录自动化。

## HTTP API

启动服务：

```powershell
go run ./cmd/dyresolve -listen :8080
```

解析链接：

```powershell
Invoke-RestMethod `
  -Method Post `
  -Uri http://127.0.0.1:8080/resolve `
  -ContentType application/json `
  -Body '{"input":"https://v.douyin.com/example/","cookies":{"live.douyin.com":"sessionid=...; ttwid=..."}}'
```

返回字段：

```json
{
  "original_input": "...",
  "extracted_url": "https://v.douyin.com/example/",
  "canonical_url": "https://live.douyin.com/731323158863",
  "web_room_id": "731323158863",
  "room_id": "7634755084068342582",
  "status": "resolved",
  "source": "browser",
  "raw_final_url": "https://live.douyin.com/731323158863?room_id=..."
}
```

常见状态：

- `resolved`：已解析到真正 Web 直播间地址。
- `need_cookie`：只拿到部分信息，通常需要 Cookie 或有效登录态。
- `blocked`：页面验证、风控或浏览器解析失败。
- `live_ended`：直播结束。
- `invalid`：输入中没有可识别链接。

## CLI

直接解析：

```powershell
go run ./cmd/dyresolve "5- #在抖音，记录美好生活#【主播】正在直播 https://v.douyin.com/example/"
```

启动 Web UI/API：

```powershell
go run ./cmd/dyresolve -listen :8080
```

使用外部浏览器解析命令覆盖内置无头浏览器：

```powershell
go run ./cmd/dyresolve -browser-cmd .\resolve-with-browser.exe "<分享文案>"
```

外部命令接收目标 URL 作为最后一个参数，并输出：

```json
{
  "final_url": "https://live.douyin.com/731323158863?room_id=...",
  "html": "<html>...</html>"
}
```

## 开发

前端开发：

```powershell
go run ./cmd/dyresolve -listen :8080
cd web
npm run dev
```

测试：

```powershell
go test ./...
cd web
npm run build
```

## 发布

CI 会在 `main` 分支 push 时运行 Go 测试和 Web 构建。

推送 tag 会触发 release workflow：

```powershell
git tag v0.1.0
git push origin v0.1.0
```

Release workflow 会构建：

- Windows amd64 zip
- Linux amd64 tar.gz
- macOS arm64 tar.gz

每个 release 包都包含 `dyresolve` 二进制、`README.md` 和 `web/dist`。
