# {{ .ProjectName }}

�?zerok �?`monorepo-fullstack` 模板生成的前后端分离单仓库基线�?
## 工程布局

```text
{{ .ProjectName }}/
├── backend/    Java 17 Maven 后端，提�?/api/health
└── frontend/   Node.js 18+ 前端，静态页面并通过 /api 代理访问后端
```

模板不生成测试模块，也不包含 `.mvn` �?`.maven` 目录。两个工程均无第三方运行时依赖，
可直接替换为团队选用的具体框架�?
## 启动后端

```powershell
mvn -f backend/pom.xml clean package
java -jar backend/target/{{ .ProjectSlug }}-backend.jar
```

默认监听 `http://127.0.0.1:8080`。可通过 `BACKEND_PORT` 修改端口�?
## 启动前端

```powershell
npm --prefix frontend run dev
```

打开 `http://127.0.0.1:5173`，点击「检查后端连接」验证真实接口。前端会�?`/api/*`
代理�?`BACKEND_URL`（默�?`http://127.0.0.1:8080`）；`FRONTEND_HOST` �?`FRONTEND_PORT` 可调整监听地址与端口�?
## 质量检�?
```powershell
npm --prefix frontend run check
```

该命令对 Node 服务端与浏览器脚本执行语法检查�?