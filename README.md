## 项目名称

zerok（CLI 脚手架工具）

## 背景说明

在日常新建软件项目时，现有各类脚手架生成的项目目录、工程结构都不符合我个人固定的开发规范：

1. 我偏好单一仓库多工程（monorepo）模式，用于前后端分离项目；
2. Java 项目采用自定义 Maven 结构，不需要默认附带的 `.maven` 目录、自动生成的测试模块；
3. 市面上通用脚手架（如 Spring Initializr、各类前端脚手架）生成出来的模板，目录、模块组织、配置文件都和我的习惯不一致，每次新建项目都需要大量手动删改、调整结构，重复劳动多。

因此，计划开发一款属于自己的 CLI 脚手架工具 `zerok`，通过命令行一键生成符合我个人规范的项目架构模板，省去重复调整目录、清理多余文件的工作，快速初始化项目。

## 核心目标

- 命令行驱动，直接在终端执行命令生成项目骨架；
- 内置多套自定义模板：支持 monorepo 前后端分离项目、自定义 Maven Java 工程等；
- Maven 模板默认不生成 `.maven` 目录、不需要自动创建测试模块；
- 可扩展：后续可以新增更多模板、自定义参数。

## 当前能力

- `zerok new <project-name>` 从编译进可执行文件的内置模板生成项目，不依赖运行时工作目录中存在模板目录；
- `--type` 选择模板，`--output` 指定已存在的父目录，默认写入当前目录；
- 模板文件以 `.tpl` 结尾时使用 `{{ .ProjectName }}`、`{{ .ProjectSlug }}`、`{{ .GroupID }}`、`{{ .GroupPath }}` 渲染并移除后缀；路径中的 `__group_path__` 会替换为 GroupID 对应的目录，其余文件原样写入；
- 项目名、模板路径、输出路径冲突会在渲染阶段校验；目标已存在时拒绝覆盖，写入失败时清理本次创建的目标目录；
- 内置 `maven-custom`、`monorepo-fullstack` 与 `springboot-custom` 三套可实际构建运行的基线模板；
- 核心生成能力位于 `internal/scaffold`，不依赖 Cobra；模板资产通过 `embed` 编译，由 `templates` 注册；
- `zerok --version` 显示构建版本，`zerok update` 从 GitHub Releases 检查并安装最新正式版；
- 核心更新能力位于 `internal/updater`，下载后先校验 SHA-256，再安全替换当前可执行文件。

## 快速使用

```powershell
go build -o bin/zerok.exe .
.\bin\zerok.exe new order-center
.\bin\zerok.exe new order-center -g com.myteam.shop
.\bin\zerok.exe new portal -t monorepo-fullstack -o D:\projects
.\bin\zerok.exe new --help
.\bin\zerok.exe --version
.\bin\zerok.exe update
```

`<project-name>` 最长 64 个字符，只允许英文字母、数字以及单个 `.`、`_`、`-` 分隔符，
须以字母或数字开头和结尾，且不能是 Windows 保留名称。`-o` 指向的父目录必须已经存在。

## 内置模板

### maven-custom

默认模板。生成 Java 17 Maven 单工程，包含 `pom.xml`、`Application.java`、`.gitignore`
和项目说明。只生成 `src/main`，不创建测试目录，也不包含 `.mvn` 或 `.maven` 目录。

```powershell
mvn clean package
java -jar target\order-center.jar
```

### monorepo-fullstack

生成前后端分离的单仓库基线：

- `backend`：Java 17 Maven 工程，使用 JDK 自带 HTTP Server 暴露 `/api/health`；
- `frontend`：Node.js 20+ 工程，提供静态页面并通过同源 `/api` 代理访问后端。

两个工程均不带第三方运行时依赖，页面只在点击后请求真实后端接口。生成后的
`README.md` 给出完整构建、启动方式和 `BACKEND_PORT`、`BACKEND_URL`、
`FRONTEND_HOST`、`FRONTEND_PORT` 环境变量说明。它们是独立于生成器核心的可替换基线，
可直接修改 `templates/monorepo-fullstack` 下的资产来适配具体技术栈。

### springboot-custom

使用 Spring Boot 4.2.1、Java 17 与 Maven，预置 Spring Web MVC、Validation 和 Lombok，
通过 `--group-id` 设置 GroupID 及 Java 包路径。仅生成主源码与 `application.yml`，
不包含 `.mvn`、`.maven`、Maven Wrapper 或测试目录。

```powershell
.\bin\zerok.exe new order-center -t springboot-custom -g com.myteam.order -o D:\projects
cd D:\projects\order-center
mvn clean package
java -jar target\order-center.jar
```

## 版本与自更新

本地直接构建的版本显示为 `dev`；Release 工作流会通过 Go 链接参数注入 `vX.Y.Z` 标签。
`zerok update` 只访问 GitHub 最新的正式 Release，不下载草稿或预发布版本：

1. 比较当前版本与最新 Release 的语义化版本；当前版本不低于最新正式版时直接退出，退出码为 `0`；
2. `dev` 或其他非语义化本地构建会安装最新正式版；按 `GOOS/GOARCH` 选择
   `zerok_<goos>_<goarch>[.exe]` 资源；
3. 从同一 Release 下载 `checksums.txt`，校验 SHA-256、资源大小和文件类型后，才替换当前可执行文件；
4. 临时文件创建在可执行文件同目录，Unix 使用同文件系统重命名替换；Windows 通过同目录暂存旧版本完成替换；
5. Windows 正在运行的旧文件若无法立即删除，会保留为 `<可执行文件>.old` 并输出路径，下次更新时自动清理。

仓库当前为私有仓库，因此需要从环境变量注入具有读取仓库 Contents 权限的令牌。优先读取
`GH_TOKEN`，其次读取 `GITHUB_TOKEN`；程序不会把令牌写入配置、日志或 Release 请求地址。
服务器默认使用 `https://api.github.com`，GitHub Enterprise 可通过 HTTPS 的
`ZEROK_UPDATE_API_URL` 覆盖。Gitea、GitLab 或自定义 JSON 格式不在此次兼容范围。

```powershell
$env:GH_TOKEN = gh auth token
.\bin\zerok.exe update
```

更新只由 `zerok update` 显式触发，不会在 `new` 等命令执行时后台上传或下载。若仓库尚未发布
正式 Release，执行 `update` 会报告「仓库尚无可用 Release」；首个版本必须先经过确认再发布。
当前完整性校验信任 GitHub Release 及其同源 `checksums.txt`，尚未引入独立代码签名；如果后续
扩大发布渠道或协作者权限，应增加发布签名验证。

## 发布版本

[.github/workflows/release.yml](.github/workflows/release.yml) 仅在推送 `v*` Tag 时触发，不会在
`dev` 日常提交时发布。工作流会执行格式检查、`go vet`、Linux 竞态检测，交叉构建以下 7 个平台资源，
汇总生成 `checksums.txt`，然后创建 GitHub Release：

- Windows：`386`、`amd64`、`arm64`；
- Linux：`amd64`、`arm64`；
- macOS：`amd64`、`arm64`。

确认某次提交可以发布后，由维护者给该提交打语义化版本 Tag 并推送；推送 Tag 会创建正式 Release：

```powershell
git tag v0.1.0 <已确认发布的提交>
git push origin v0.1.0
```

发布后可用 `zerok --version` 确认新版本，再运行 `zerok update` 验证在线更新。不要手动上传或
覆盖 Release 资源；更新器依赖工作流生成的固定资源名与校验文件。

## 模板开发约定

1. 在 `templates/<template-id>/` 下放置模板文件；目录名即 `--type` 的取值。
2. 需要在 `templates/embed.go` 的 `go:embed` 指令中纳入新增目录，并在 `Builtins()` 注册标识、说明与根路径。
3. 文件内容支持模板变量 `ProjectName`（原始项目名）、`ProjectSlug`（转小写、非字母数字折叠为 `-`）、
   `GroupID`（默认 `com.zerok`）与 `GroupPath`（如 `com/zerok`）。`--group-id` 只接受全小写字母和数字组成、
   由点分隔且每段以字母开头的 Java 包名。路径中的 `__group_path__` 替换为 `GroupPath`；
   文件以 `.tpl` 结尾时渲染并去掉该后缀，其余文件按字节复制。
4. 模板只允许普通文件与目录。绝对路径、`..`、反斜杠、冒号、Windows 保留名称以及渲染后的路径冲突均会报错。
5. 修改模板或生成规则后运行 `go test ./...`；涉及内置模板内容时，还应实际构建生成结果。

## 项目结构

```text
zerok-cli/
├── cmd/                     Cobra 命令、参数与进程退出码
├── internal/buildinfo/      构建版本与 Release 仓库标识
├── internal/scaffold/       模板注册、校验、渲染、输出计划与落盘
├── internal/updater/        版本比较、Release 下载、校验与可执行文件替换
├── templates/               embed 资产与内置模板注册
│   ├── maven-custom/
│   └── monorepo-fullstack/
├── .github/workflows/       Tag 触发的跨平台 Release 工作流
├── main.go                  进程入口
├── go.mod
└── go.sum
```

本地验证：

```powershell
gofmt -l main.go cmd internal templates
go vet ./...
go test ./...
go build -o bin/zerok.exe .
```
