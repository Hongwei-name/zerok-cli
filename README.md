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
- 模板文件以 `.tpl` 结尾时使用 `{{ .ProjectName }}`、`{{ .ProjectSlug }}` 渲染并移除后缀，其余文件原样写入；
- 项目名、模板路径、输出路径冲突会在渲染阶段校验；目标已存在时拒绝覆盖，写入失败时清理本次创建的目标目录；
- 内置 `maven-custom` 与 `monorepo-fullstack` 两套可实际构建运行的基线模板；
- 核心生成能力位于 `internal/scaffold`，不依赖 Cobra；模板资产通过 `embed` 编译，由 `templates` 注册。

## 快速使用

```powershell
go build -o bin/zerok.exe .
.\bin\zerok.exe new order-center
.\bin\zerok.exe new portal -t monorepo-fullstack -o D:\projects
.\bin\zerok.exe new --help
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

## 模板开发约定

1. 在 `templates/<template-id>/` 下放置模板文件；目录名即 `--type` 的取值。
2. 需要在 `templates/embed.go` 的 `go:embed` 指令中纳入新增目录，并在 `Builtins()` 注册标识、说明与根路径。
3. 仅文件内容支持模板变量 `ProjectName`（原始项目名）与 `ProjectSlug`（转小写、非字母数字折叠为 `-`）。
   路径按相对模板根目录原样落盘；文件以 `.tpl` 结尾时渲染并去掉该后缀，其余文件按字节复制。
4. 模板只允许普通文件与目录。绝对路径、`..`、反斜杠、冒号、Windows 保留名称以及渲染后的路径冲突均会报错。
5. 修改模板或生成规则后运行 `go test ./...`；涉及内置模板内容时，还应实际构建生成结果。

## 项目结构

```text
zerok-cli/
├── cmd/                     Cobra 命令、参数与进程退出码
├── internal/scaffold/       模板注册、校验、渲染、输出计划与落盘
├── templates/               embed 资产与内置模板注册
│   ├── maven-custom/
│   └── monorepo-fullstack/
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
