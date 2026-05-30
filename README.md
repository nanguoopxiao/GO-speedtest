# Go Speedtest

这是一个基于 Go、PostgreSQL 和 LibreSpeed 前端脚本的网页测速服务。Go 程序负责页面、静态资源、测速 API、结果保存、结果页和管理后台；浏览器端通过 Web Worker、XHR 进度事件和 Performance API 完成真实测速采样。

当前默认监听端口是 `8090`，不是 `8080`。如果 `8090` 也被占用，可以通过 `SPEEDTEST_ADDR` 自定义。

## 功能

- Go 单二进制运行，不依赖 PHP 或 Apache。
- 提供首页、结果页和 Basic Auth 管理后台。
- 提供测速 API：`/api/v1/ip`、`/api/v1/download`、`/api/v1/upload`、`/api/v1/ping`、`/api/v1/results`。
- 可选 PostgreSQL 存储测速历史、近期结果、7 天排行和历史排行。
- 支持 IP 脱敏、反向代理真实 IP、Linux systemd 和 Windows PowerShell 启动方式。

## 目录说明

```text
cmd/speedtest-server/       程序入口
internal/config/            环境变量配置
internal/server/            HTTP 路由、API 和页面处理
internal/storage/           PostgreSQL 表结构和查询
internal/web/               内嵌 HTML 模板和静态资源
deploy/systemd/             Linux systemd 示例
deploy/windows/             Windows 启动脚本
config.example.env          配置示例，不要写入真实密码
```

`bin/` 是本地构建产物目录，已经在 `.gitignore` 中忽略，不建议提交到 GitHub。

## 配置

配置全部通过环境变量传入，可参考 [config.example.env](config.example.env)。生产环境不要把真实密码写进 README、源码或提交记录。

常用配置：

```text
SPEEDTEST_ADDR=:8090
SPEEDTEST_PUBLIC_NAME=网络测速
SPEEDTEST_PUBLIC_ORG=网络信息中心

SPEEDTEST_DB_HOST=127.0.0.1
SPEEDTEST_DB_PORT=5432
SPEEDTEST_DB_USER=speedtest
SPEEDTEST_DB_PASSWORD=change-me
SPEEDTEST_DB_NAME=speed
SPEEDTEST_DB_SSLMODE=disable

SPEEDTEST_ADMIN_PASSWORD=change-me
SPEEDTEST_REDACT_IP=false
SPEEDTEST_TRUST_PROXY=false
```

也可以直接提供完整 PostgreSQL 连接串：

```text
SPEEDTEST_DATABASE_URL=postgres://speedtest:password@127.0.0.1:5432/speed?sslmode=disable
```

端口自定义示例：

```powershell
$env:SPEEDTEST_ADDR=':9000'
go run ./cmd/speedtest-server
```

`SPEEDTEST_ADDR` 支持 Go `net/http` 的监听地址格式：

- `:8090`：监听所有网卡的 8090 端口。
- `127.0.0.1:8090`：只允许本机访问。
- `0.0.0.0:8090`：监听所有 IPv4 网卡，适合局域网或反向代理后部署。

如果没有配置数据库，服务仍可打开首页并进行测速，但结果保存、结果页、排行榜和管理后台会返回不可用。

## 本地运行

需要 Go 1.26 或兼容版本。

最小运行方式，不保存结果：

```powershell
go run ./cmd/speedtest-server
```

访问地址：

- 首页：`http://127.0.0.1:8090/`
- 健康检查：`http://127.0.0.1:8090/healthz`

启用 PostgreSQL 和管理后台：

```powershell
$env:SPEEDTEST_ADDR=':8090'
$env:SPEEDTEST_DB_HOST='127.0.0.1'
$env:SPEEDTEST_DB_PORT='5432'
$env:SPEEDTEST_DB_USER='speedtest'
$env:SPEEDTEST_DB_PASSWORD='your-db-password'
$env:SPEEDTEST_DB_NAME='speed'
$env:SPEEDTEST_DB_SSLMODE='disable'
$env:SPEEDTEST_ADMIN_PASSWORD='your-admin-password'
go run ./cmd/speedtest-server
```

启用数据库后可访问：

- 结果页：`http://127.0.0.1:8090/result/{id}`
- 管理后台：`http://127.0.0.1:8090/admin`
- 结果 JSON：`http://127.0.0.1:8090/api/v1/results/{id}`

程序启动时会自动创建 `speedtest_results` 表和索引。

## 测试和构建

运行测试：

```powershell
go test ./...
```

构建 Windows 可执行文件：

```powershell
go build -o bin/speedtest-server.exe ./cmd/speedtest-server
```

交叉编译 Linux amd64：

```powershell
$env:GOOS='linux'; $env:GOARCH='amd64'; go build -o bin/speedtest-server-linux-amd64 ./cmd/speedtest-server
$env:GOOS='windows'; $env:GOARCH='amd64'
```

构建生成的 `bin/` 目录不会被 Git 跟踪。

## 部署

### Linux systemd

参考 [deploy/systemd/speedtest.service](deploy/systemd/speedtest.service)。建议：

1. 将二进制放到 `/opt/speedtest/speedtest-server`。
2. 将环境变量放到 `/etc/speedtest/speedtest.env`。
3. 在环境文件中设置 `SPEEDTEST_ADDR=:8090` 或你自己的端口。
4. 对外服务建议放在 Nginx、Caddy 或 IIS 反向代理后，并由代理负责 HTTPS。

### Windows

先构建 `bin/speedtest-server.exe`，再运行 [deploy/windows/run-speedtest.ps1](deploy/windows/run-speedtest.ps1)。脚本默认监听 `0.0.0.0:8090`，也可以提前设置环境变量覆盖：

```powershell
$env:SPEEDTEST_ADDR='0.0.0.0:9000'
.\deploy\windows\run-speedtest.ps1
```

## 反向代理建议

- 不要对 `/api/v1/download` 启用压缩，否则下载测速会失真。
- 上传接口需要允许较大的 POST body，默认前端上传块为 20MB，并发 3 路。
- 如果在代理后获取真实客户端 IP，设置 `SPEEDTEST_TRUST_PROXY=true`，并确保代理正确传递 `X-Forwarded-For` 或 `X-Real-IP`。
- 公网部署时建议增加限流、访问日志和监控，避免下载/上传接口被滥用。

## 隐私

测速历史可能包含客户端 IP、User-Agent、Accept-Language、测速指标、ISP 信息和诊断日志。若需要更强隐私保护，启用：

```text
SPEEDTEST_REDACT_IP=true
```

启用后，新写入结果会把客户端 IP 和日志中的常见 IP 字面量替换为 `0.0.0.0`。

## 推送到 GitHub 前

当前目录如果还不是 Git 仓库，可以按下面步骤初始化：

```powershell
git init
git add .
git status --short
git commit -m "Initial Go speedtest server"
git branch -M main
git remote add origin https://github.com/<你的用户名>/<仓库名>.git
git push -u origin main
```

推送前重点检查：

- 不要提交真实 `.env`、数据库密码、管理员密码或 token。
- 不要提交 `bin/`、`.logo/`、日志文件和本地编辑器配置。
- `config.example.env` 只保留示例值。
- 如果之前已经把敏感信息提交进历史，需要先清理 Git 历史再公开仓库。

## 许可

保留原项目许可，详见 [LICENSE](LICENSE)。
