<!doctype html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ .ProjectName }}</title>
    <link rel="stylesheet" href="/styles.css">
</head>
<body>
    <main class="shell">
        <p class="eyebrow">zerok fullstack baseline</p>
        <h1>{{ .ProjectName }}</h1>
        <p class="lead">这个页面来自 frontend 工程，接口响应来自独立的 backend 工程。</p>
        <button id="health-button" type="button">检查后端连接</button>
        <output id="health-result" aria-live="polite">尚未检查</output>
    </main>
    <script type="module" src="/app.js"></script>
</body>
</html>
