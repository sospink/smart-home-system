<template>
  <main class="app-shell">
    <section class="status-panel">
      <p class="eyebrow">Web IDE 示例</p>
      <h1>{{ title }}</h1>
      <p class="summary">{{ summary }}</p>
      <ul class="feature-list">
        <li v-for="item in features" :key="item.name">
          <span class="feature-dot" :class="{ online: item.online }"></span>
          <span>{{ item.name }}</span>
          <strong>{{ item.value }}</strong>
        </li>
      </ul>
      <button type="button" @click="refreshStatus">刷新状态</button>
    </section>
  </main>
</template>

<script setup>
import { ref } from 'vue'

const title = '全屋智能中枢控制台'
const summary = '该示例用于展示 HTML、CSS、JavaScript、Vue.js 在线编码能力。'
const features = ref([
  { name: 'HTML 页面入口', value: 'index.html', online: true },
  { name: 'CSS 样式配置', value: 'styles.css', online: true },
  { name: 'JavaScript 逻辑', value: 'main.js', online: true },
  { name: 'Vue 单文件组件', value: 'App.vue', online: true },
])

function refreshStatus() {
  features.value = features.value.map((item) => ({
    ...item,
    online: true,
  }))
}
</script>
