<template>
  <!-- 组件配置 -->
  <n-divider class="go-my-3" title-placement="left"></n-divider>
  <setting-item-box
    v-if="!isPlatformMode"
    name="高级请求地址"
    :itemRightStyle="{
      gridTemplateColumns: '6fr 2fr'
    }"
    style="padding-right: 25px"
  >
    <setting-item name="请求方式 & URL 地址">
      <n-input-group>
        <n-select class="select-type-options" v-model:value="requestHttpType" :options="selectTypeOptions" :disabled="!canEditAdvancedExternal" />
        <n-input v-model:value.trim="requestUrl" :min="1" placeholder="请输入外部服务 URL" :disabled="!canEditAdvancedExternal">
          <template #prefix>
            <n-text>{{ requestOriginUrl }}</n-text>
            <n-divider vertical />
          </template>
        </n-input>
      </n-input-group>
    </setting-item>
    <setting-item name="更新间隔，为 0 只会初始化">
      <n-input-group>
        <n-input-number
          v-model:value.trim="requestInterval"
          class="select-time-number"
          min="0"
          :show-button="false"
          placeholder="默认使用全局数据"
        >
        </n-input-number>
        <!-- 单位 -->
        <n-select class="select-time-options" v-model:value="requestIntervalUnit" :options="selectTimeOptions" />
      </n-input-group>
    </setting-item>
  </setting-item-box>
  <setting-item-box name="平台数据源" class="go-mt-0">
    <n-space vertical>
      <n-switch v-model:value="isPlatformMode" :disabled="!advancedExternalAllow && isPlatformMode">
        <template #checked>启用主平台数据源</template>
        <template #unchecked>使用高级 HTTP 配置</template>
      </n-switch>
      <n-alert type="info" :bordered="false">
        普通用户默认通过主平台托管数据源读取数据，不需要填写 Token、Header 或内部接口地址。
      </n-alert>
      <n-select
        v-model:value="platformDataSource.sourceCode"
        :options="platformSourceOptions"
        :loading="catalogLoading"
        :disabled="!isPlatformMode"
        filterable
        placeholder="请选择设备、数据分析、时序查询等平台数据源"
      />
      <n-input-group v-if="isPlatformMode">
        <n-input-group-label>刷新间隔</n-input-group-label>
        <n-input-number
          v-model:value="requestInterval"
          :min="0"
          :show-button="false"
          placeholder="使用平台默认值"
          style="width: 100%"
        />
        <n-select class="select-time-options" v-model:value="requestIntervalUnit" :options="selectTimeOptions" />
      </n-input-group>
      <n-grid :cols="2" :x-gap="8" :y-gap="8">
        <n-gi>
          <n-input v-model:value.trim="platformParams.metricType" :disabled="!isPlatformMode" placeholder="指标类型，如 temperature / energy_kwh" />
        </n-gi>
        <n-gi>
          <n-input v-model:value.trim="platformParams.sourceType" :disabled="!isPlatformMode" placeholder="来源类型，如 telemetry / alert" />
        </n-gi>
        <n-gi>
          <n-input v-model:value.trim="platformParams.category" :disabled="!isPlatformMode" placeholder="设备分类，如 智能照明" />
        </n-gi>
        <n-gi>
          <n-input-number v-model:value="platformParams.pageSize" :disabled="!isPlatformMode" :min="1" :max="200" placeholder="返回数量" style="width: 100%" />
        </n-gi>
      </n-grid>
      <n-input
        v-model:value.trim="platformDataSource.mapping"
        :disabled="!isPlatformMode"
        type="textarea"
        placeholder="字段映射 JSON，可按组件需要填写"
      />
    </n-space>
  </setting-item-box>
  <setting-item-box v-if="canEditAdvancedExternal" name="高级 HTTP / SQL" class="go-mt-0">
    <request-header :targetDataRequest="targetDataRequest"></request-header>
  </setting-item-box>
  <setting-item-box v-else-if="!isPlatformMode" name="高级 HTTP / SQL" class="go-mt-0">
    <n-alert type="warning" :bordered="false">
      {{ legacyExternalReviewRequired ? '历史外部 URL 配置需要管理员复核后才能继续使用。' : '任意 URL、Header、Body 和 SQL 配置仅管理员可用，普通用户请使用平台数据源。' }}
    </n-alert>
  </setting-item-box>
</template>

<script setup lang="ts">
import { PropType, toRefs, ref, computed, onMounted } from 'vue'
import { SettingItemBox, SettingItem } from '@/components/Pages/ChartItemSetting'
import { useTargetData } from '@/views/chart/ContentConfigurations/components/hooks/useTargetData.hook'
import { selectTypeOptions, selectTimeOptions } from '@/views/chart/ContentConfigurations/components/ChartData/index.d'
import { RequestConfigType } from '@/store/modules/chartEditStore/chartEditStore.d'
import { RequestHeader } from '../RequestHeader'
import { http } from '@/api/http'
import { RequestContentTypeEnum, RequestDataTypeEnum, RequestHttpEnum, ResultEnum } from '@/enums/httpEnum'

const props = defineProps({
  targetDataRequest: Object as PropType<RequestConfigType>
})

const { chartEditStore } = useTargetData()
const { requestOriginUrl } = toRefs(chartEditStore.getRequestGlobalConfig)
const targetRequest = props.targetDataRequest as RequestConfigType
if (!targetRequest.platformDataSource) {
  targetRequest.platformDataSource = {
    enabled: false,
    sourceCode: '',
    params: {},
    mapping: '',
    refreshInterval: undefined
  }
}
if (!targetRequest.platformDataSource.params) {
  targetRequest.platformDataSource.params = {}
}
const { requestInterval, requestIntervalUnit, requestHttpType, requestUrl } = toRefs(targetRequest)
const platformDataSource = targetRequest.platformDataSource
const platformParams = platformDataSource.params as Record<string, any>
const platformSourceOptions = ref<{ label: string; value: string }[]>([])
const catalogLoading = ref(false)
const advancedExternalAllow = ref(false)
const legacyExternalReviewRequired = ref(false)

const isPlatformMode = computed({
  get: () => Boolean(platformDataSource.enabled),
  set: value => {
    platformDataSource.enabled = value
    if (value) {
      targetRequest.requestDataType = RequestDataTypeEnum.AJAX
      targetRequest.requestHttpType = RequestHttpEnum.POST
      targetRequest.requestContentType = RequestContentTypeEnum.DEFAULT
      targetRequest.requestUrl = ''
      if (!platformParams.pageSize) {
        platformParams.pageSize = 20
      }
    }
  }
})
const canEditAdvancedExternal = computed(() => advancedExternalAllow.value && !isPlatformMode.value)

const fetchPlatformCatalog = async () => {
  catalogLoading.value = true
  try {
    const res = await http(RequestHttpEnum.GET)<{
      items: { sourceCode: string; name: string; category: string; description: string }[]
      advancedExternalAllow: boolean
    }>('datasources/catalog')
    if (res?.code === ResultEnum.SUCCESS) {
      platformSourceOptions.value = (res.data.items || []).map(item => ({
        label: `${item.category} / ${item.name}`,
        value: item.sourceCode
      }))
      advancedExternalAllow.value = Boolean(res.data.advancedExternalAllow)
      if (isPlatformMode.value && !platformDataSource.sourceCode && platformSourceOptions.value.length) {
        platformDataSource.sourceCode = platformSourceOptions.value[0].value
      }
      if (!advancedExternalAllow.value && !isPlatformMode.value) {
        if (targetRequest.requestUrl) {
          legacyExternalReviewRequired.value = true
          return
        }
        isPlatformMode.value = true
        platformDataSource.sourceCode = platformDataSource.sourceCode || platformSourceOptions.value[0]?.value || ''
      }
    }
  } finally {
    catalogLoading.value = false
  }
}

const migrateLegacyPlatformUrl = () => {
  if (platformDataSource.enabled) return
  const requestPath = `${targetRequest.requestUrl || ''}`
  const legacySourceMap: Record<string, string> = {
    '/api/v1/devices': 'devices-list',
    '/devices': 'devices-list',
    '/api/v1/data/query': 'timeseries-query',
    '/data/query': 'timeseries-query',
    '/api/v1/data/analytics': 'data-analytics',
    '/data/analytics': 'data-analytics',
    '/api/v1/data/visualization': 'visualization-catalog',
    '/data/visualization': 'visualization-catalog'
  }
  const matched = Object.keys(legacySourceMap).find(path => requestPath.includes(path))
  if (!matched) return
  platformDataSource.enabled = true
  platformDataSource.sourceCode = legacySourceMap[matched]
  platformParams.page = platformParams.page || 1
  platformParams.pageSize = platformParams.pageSize || 20
  targetRequest.requestUrl = ''
  targetRequest.requestHttpType = RequestHttpEnum.POST
  targetRequest.requestContentType = RequestContentTypeEnum.DEFAULT
  window['$message']?.info('已将旧主平台接口配置迁移为 GoView 平台数据源')
}

onMounted(() => {
  migrateLegacyPlatformUrl()
  fetchPlatformCatalog()
})
</script>

<style lang="scss" scoped>
.select-time-number {
  width: 100%;
}
.select-time-options {
  width: 100px;
}
.select-type-options {
  width: 120px;
}
</style>
