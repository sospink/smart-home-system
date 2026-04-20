<template>
  <div class="goview-sso-page">
    <n-card title="正在进入 GoView 设计器" class="goview-sso-page__card">
      <n-space vertical size="medium">
        <n-spin size="large" />
        <n-text depth="3">{{ statusText }}</n-text>
      </n-space>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { PageEnum } from '@/enums/pageEnum'
import { ResultEnum } from '@/enums/httpEnum'
import { ssoLoginApi } from '@/api/path'
import { applyGoviewLoginResult, routerTurnByName } from '@/utils'
import router from '@/router'

const route = useRoute()
const loading = ref(true)
const failedReason = ref('')

const statusText = computed(() => {
  if (loading.value) {
    return '正在校验主平台登录票据并恢复 GoView 会话，请稍候...'
  }

  return failedReason.value || '当前票据不可用，请返回主平台后重新打开 GoView。'
})

// goHome 负责在单点登录完成后跳转目标页面。
const goHome = async () => {
  const redirect = typeof route.query.redirect === 'string' && route.query.redirect
    ? route.query.redirect
    : PageEnum.BASE_HOME_ITEMS

  await router.replace(redirect)
}

onMounted(async () => {
  const ticket = typeof route.query.ticket === 'string' ? route.query.ticket : ''
  if (!ticket) {
    loading.value = false
    failedReason.value = '缺少 GoView 单点登录票据，请返回主平台后重新打开。'
    setTimeout(() => {
      routerTurnByName(PageEnum.BASE_LOGIN_NAME, true)
    }, 1200)
    return
  }

  const res = await ssoLoginApi({ ticket })
  if (!res || res.code !== ResultEnum.SUCCESS || !res.data) {
    loading.value = false
    failedReason.value = res?.message || 'GoView 单点登录失败，请返回主平台后重新打开。'
    setTimeout(() => {
      routerTurnByName(PageEnum.BASE_LOGIN_NAME, true)
    }, 1200)
    return
  }

  applyGoviewLoginResult(res.data)
  await goHome()
})
</script>

<style lang="scss" scoped>
.goview-sso-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #0a0f1f;

  &__card {
    width: 420px;
  }
}
</style>
