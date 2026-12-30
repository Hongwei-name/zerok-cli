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
| **Node.js** | `18+` | `monorepo-fullstack` 前端代理依赖 Node 18 原生内置的 `fetch` |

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
| `monorepo-fullstack` | 后端（Java）+ 前端（Node.js 18+）全栈仓库 | 后端健康检查与前端 `/api` 代理均开箱可用 |

> **关于 `--frontend` 参数**：目前 `vue-ts`、`vue`、`react-ts`、`uniapp` 已纳入参数白名单校验，但现阶段仍统一生成静态 Node.js 18+ 前端基线（CLI 会在创建时给出提示），独立框架骨架将在后续版本逐步拆分。

### 3. 运行生成的项目

以 `monorepo-fullstack` 为例：

```bash
cd my-fullstack

# 构建并启动后端
cd backend
mvn clean package
java -jar target/*.jar

# 另开一个终端启动前端（需要 Node.js 18+）
cd my-fullstack/frontend
node server.js
```

---

## 常用命令与参数

| 命令 / 参数 | 说明 |
| --- | --- |
| `zerok --version` | 查看当前 CLI 版本 |
| `zerok update` | 检查并自动下载更新至最新正式版（旧版本会备份为 `.old`） |
| `zerok new <name>` | 创建新项目 |
| `-t, --template` | 指定模板（`maven-custom` / `springboot-custom` / `monorepo-fullstack`） |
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
