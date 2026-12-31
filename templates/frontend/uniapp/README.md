# uni-app 前端

需要 Node.js 22.18+（22 系列）或 24.12+。运行 `npm ci` 安装依赖。

- `npm run dev:h5` 启动 H5。开发服务器将 `/api` 代理到 `BACKEND_URL`。
- `npm run build:h5` 构建 H5。部署端需将 `/api` 转发到后端。
- `npm run dev:mp-weixin` 持续编译微信小程序。
- `npm run build:mp-weixin` 生成 `dist/build/mp-weixin`。

微信小程序直接请求后端。在 `.env.local` 设置 `VITE_API_BASE_URL` 为设备可访问的接口根地址，
并在 `src/manifest.json` 配置微信 AppID。真机和发布环境使用符合微信要求的 HTTPS 请求域名。
首页的「检查连接」按钮调用真实的 `/api/health`。
