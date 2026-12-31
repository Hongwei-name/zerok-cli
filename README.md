# zerok-cli

`zerok` 是一个轻量的多平台项目脚手架 CLI 工具，用于快速初始化 Java（Maven / Spring Boot）与全栈 Monorepo 项目，支持交互式版本选择、参数校验与一键自更新。

- **GitHub**：https://github.com/Hongwei-name/zerok-cli
- **Gitee 镜像**：https://gitee.com/chwmwh/zerok-cli

---

## 环境要求

生成并运行项目前，请确保本机已安装对应运行环境：

| 工具 | 版本要求 | 说明 |
| --- | --- | --- |
| **Java (JDK)** | `17` / `21` / `25` | 避免默认指向 Java 8，否则运行 JAR 会报 `UnsupportedClassVersionError` |
| **Maven** | `3.8+` | 用于构建 Java 后端与全栈后端模块 |
| **Node.js** | `22.18+`（22 系列）或 `24.12+` | Vue、React、uni-app 构建；静态前端需要 Node 18+ |

---

## 快速安装

### Windows（PowerShell 一键安装）

```powershell
irm [https://raw.githubusercontent.com/Hongwei-name/zerok-cli/dev/install.ps1](https://raw.githubusercontent.com/Hongwei-name/zerok-cli/dev/install.ps1) | iex
```

### macOS / Linux（一键安装）

```bash
curl -fsSL [https://raw.githubusercontent.com/Hongwei-name/zerok-cli/dev/install.sh](https://raw.githubusercontent.com/Hongwei-name/zerok-cli/dev/install.sh) | bash
```

### 手动下载

前往 [GitHub Releases](https://github.com/Hongwei-name/zerok-cli/releases) 或 [Gitee Releases](https://gitee.com/chwmwh/zerok-cli/releases) 下载对应平台的二进制文件与 `checksums.txt`：

- Windows：`zerok_windows_amd64.exe` / `zerok_windows_arm64.exe` / `zerok_windows_386.exe`
- Linux：`zerok_linux_amd64` / `zerok_linux_arm64`
- macOS：`zerok_darwin_amd64` / `zerok_darwin_arm64`

将其重命名为 `zerok`（Windows 为 `zerok.exe`），放入已加入系统 `PATH` 的目录即可。

> **安装后提示找不到 `zerok` 命令？**  
> 当前已打开的终端不会自动加载新的用户 `PATH`，请关闭并**重新打开一个终端窗口**后再验证。

### 验证安装

```bash
zerok --version
```

---

## 快速上手

### 1. 创建项目

#### 交互式创建（推荐）

在终端中直接指定项目名与模板，CLI 会自动引导选择 Java 版本（支持 `maven-custom`、`springboot-custom`、`monorepo-fullstack`）：

```bash
zerok new my-app -t springboot-custom
```

#### 非交互式（通过参数指定）

```bash
# 创建一个 Java 21 的 Maven 项目到指定目录
zerok new my-maven -t maven-custom -o ./workspace -j 21

# 创建一个 Spring Boot 项目
zerok new my-api -t springboot-custom -o ./workspace -j 17

# 创建一个全栈 Monorepo 项目
zerok new my-fullstack -t monorepo-fullstack -o ./workspace -j 17
```

### 2. 内置模板说明

| 模板名 | 说明 | 当前状态 |
| --- | --- | --- |
| `maven-custom` | 基础 Maven Java 项目 | 支持动态写入 Java 版本，开箱即打包运行 |
| `springboot-custom` | Spring Boot 后端服务项目 | 默认启动端口 `8080`；当前未预置首页 `/` 路由（直接访问 `/` 会返回 `404`） |
| `monorepo-fullstack` | Spring Boot 后端 + Vue、React、uni-app 或静态 Node 前端 | 复用 `springboot-custom`，保留 `/api/health` 和前端代理 |

使用 `--frontend vue`、`--frontend react` 或 `--frontend uniapp` 选择前端。默认生成 Vue。
`--frontend static` 保留原静态 Node 前端，旧参数 `vue-ts`、`react-ts` 继续生成静态前端并提示。

两个 Spring Boot 模板使用同一 Spring Boot 版本，支持 CLI 的 Java 17、21 和 25 目标。
`-j` 设置项目编译目标。构建前用 `mvn -version` 确认 Maven 使用的 JDK 至少达到项目目标版本。

```bash
zerok new my-fullstack -t monorepo-fullstack -j 17 --frontend react
```

进入生成项目后，按项目 README 启动后端和前端。uni-app 验证目标为 H5 和微信小程序。

---

## 常用命令与参数

| 命令 / 参数 | 说明 |
| --- | --- |
| `zerok --version` | 查看当前 CLI 版本 |
| `zerok update` | 检查并自动下载更新至最新正式版（旧版本会备份为 `.old`） |
| `zerok new <name>` | 创建新项目 |
| `-t, --type` | 指定模板（`maven-custom` / `springboot-custom` / `monorepo-fullstack`） |
| `-o, --output` | 指定项目输出目录 |
| `-j, --java-version` | 指定 Java 编译目标版本（白名单：`17` / `21` / `25`，非法值将返回退出码 `1`） |

---

## 常见问题

1. **运行 JAR 报错 `UnsupportedClassVersionError`**  
   本机默认 `java` 版本过低（如 Java 8）。请检查 `java -version`，并将 `JAVA_HOME` / `PATH` 切换至 JDK 17 或更高版本。

2. **全栈项目前端代理报错 `502` 或 `fetch is not defined`**  
   本机默认 `node` 版本低于 18。请升级并切换到 Node.js 18+（推荐 LTS 版本）。

3. **在国内执行 `zerok update` 下载较慢**  
   可直接前往 [Gitee Releases](https://gitee.com/chwmwh/zerok-cli/releases) 手动下载对应版本的二进制文件覆盖本地程序。

---

## 本地开发与构建

```bash
# 运行测试
go test -race -count=1 ./...

# 代码检查
go vet ./...

# 本地构建（去除调试符号以减小体积）
go build -trimpath -ldflags "-s -w" -o bin/zerok-dev.exe .
```

### 自动发版流程

推送形如 `v0.2.2` 的语义化版本 Tag 后，GitHub Actions 会自动完成：
1. 格式检查、`go vet` 与 `go test -race`。
2. 交叉编译 Windows / Linux / macOS 多架构二进制文件并生成 `checksums.txt`。
3. 发布 GitHub Release（设为 `Latest`）。
4. 若已配置仓库 Secret `GITEE_TOKEN`，自动将 Tag 与 Release 产物同步至 Gitee 镜像仓库。

---

## Author

zero_K
