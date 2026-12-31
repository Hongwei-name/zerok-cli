<template>
    <view class="content">
        <text>后端连接</text>
        <button :disabled="pending" @click="checkConnection">检查连接</button>
        <text v-if="status">{{ status }}</text>
    </view>
</template>

<script setup>
import { ref } from 'vue'

const pending = ref(false)
const status = ref('')
const apiBase = (import.meta.env.VITE_API_BASE_URL ?? '').trim().replace(/\/+$/, '')

function checkConnection() {
    // #ifndef H5
    if (!apiBase) {
        status.value = '请配置 VITE_API_BASE_URL'
        return
    }
    // #endif

    pending.value = true
    status.value = ''
    uni.request({
        url: apiBase + '/api/health',
        success(response) {
            status.value = response.statusCode === 200 ? '后端已连接' : '后端返回 HTTP ' + response.statusCode
        },
        fail() {
            status.value = '无法连接后端'
        },
        complete() {
            pending.value = false
        },
    })
}
</script>

<style scoped>
.content {
    display: grid;
    gap: 16px;
    padding: 24px;
}
</style>
