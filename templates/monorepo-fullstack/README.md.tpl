# {{ .ProjectName }}

- `backend/` 提供 Java {{ .JavaVersion }} Spring Boot 服务和 `/api/health`，使用 Maven 构建。
- `frontend/` 使用 `{{ .Frontend }}` 模板。

## 启动后端

```sh
mvn -f backend/pom.xml clean package
java -jar backend/target/{{ .ProjectSlug }}-backend.jar
```

后端默认监听 `127.0.0.1:8080`。可用环境变量 `BACKEND_HOST` 和 `BACKEND_PORT` 调整监听地址和端口。

## 启动前端

{{ if eq .Frontend "static" }}
```sh
npm --prefix frontend run dev
npm --prefix frontend run check
```
{{ else if eq .Frontend "uniapp" }}
```sh
npm --prefix frontend ci
npm --prefix frontend run dev:h5
npm --prefix frontend run build:mp-weixin
```

微信构建和接口地址见 [uni-app 前端说明](frontend/README.md)。
{{ else }}
```sh
npm --prefix frontend ci
npm --prefix frontend run dev
npm --prefix frontend run build
```
{{ end }}

Web 开发服务可通过 `/api/health` 验证代理。代理默认指向
`http://127.0.0.1:8080`，可用环境变量 `BACKEND_URL` 覆盖。
