const healthButton = document.querySelector("#health-button");
const healthResult = document.querySelector("#health-result");

async function checkHealth() {
    healthButton.disabled = true;
    healthResult.textContent = "正在检查…";
    try {
        const response = await fetch("/api/health", {
            headers: { Accept: "application/json" },
        });
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`);
        }
        const payload = await response.json();
        healthResult.textContent = `后端状态：${payload.status}，项目：${payload.project}`;
    } catch (error) {
        const message = error instanceof Error ? error.message : "未知错误";
        healthResult.textContent = `后端连接失败：${message}`;
    } finally {
        healthButton.disabled = false;
    }
}

healthButton.addEventListener("click", checkHealth);
