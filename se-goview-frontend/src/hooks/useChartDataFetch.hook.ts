import { onBeforeUnmount, ref, toRefs, toRaw, watch } from 'vue'
import type VChart from 'vue-echarts'
import {
  customizeHttp,
  GOVIEW_PLATFORM_DATA_STATUS_EVENT,
  isPlatformDataSourceSessionExpiredError
} from '@/api/http'
import { useChartDataPondFetch } from '@/hooks/'
import { CreateComponentType, ChartFrameEnum } from '@/packages/index.d'
import { useChartEditStore } from '@/store/modules/chartEditStore/chartEditStore'
import { RequestDataTypeEnum } from '@/enums/httpEnum'
import { isPreview, newFunctionHandle, intervalUnitHandle } from '@/utils'
import { setOption } from '@/packages/public/chart'
import { isNil } from 'lodash'
import { ProjectInfoEnum } from '@/store/modules/chartEditStore/chartEditStore.d'

// 获取类型
type ChartEditStoreType = typeof useChartEditStore

type PlatformStatusBucket = {
  label?: string
  total?: number
  online?: number
  offline?: number
  warning?: number
}

const platformPreviewRefreshMinimum: Record<string, number> = {
  'devices-list': 1,
  'devices-status-overview': 1,
  'environment-trend': 1,
  'energy-analytics': 1,
  'alert-events': 1,
  'scene-linkage': 1,
  'data-analytics': 1,
  'timeseries-query': 1,
  'visualization-catalog': 1,
  'collection-logs': 1
}

const platformEditRefreshMinimum: Record<string, number> = {
  'devices-list': 15,
  'devices-status-overview': 10,
  'environment-trend': 15,
  'energy-analytics': 15,
  'alert-events': 15,
  'scene-linkage': 15,
  'data-analytics': 15,
  'timeseries-query': 15,
  'visualization-catalog': 60,
  'collection-logs': 15
}

const platformErrorNoticeInterval = 15000
let lastPlatformErrorNoticeAt = 0
let lastPlatformErrorNotice = ''
const reportPlatformDataStatus = (sourceId: string, available: boolean) => {
  window.dispatchEvent(new CustomEvent(GOVIEW_PLATFORM_DATA_STATUS_EVENT, {
    detail: { sourceId, available }
  }))
}

const resolvePlatformDataSourceError = (error: any) => {
  const responseMessage = error?.response?.data?.message || error?.response?.data?.msg
  if (responseMessage) return String(responseMessage)
  if (error?.code === 'ECONNABORTED') return '平台数据请求超时，正在自动重试'
  if (!error?.response) return '平台数据服务暂时不可达，正在自动重试'
  return `平台数据请求失败（HTTP ${error.response.status}），正在自动重试`
}

const notifyPlatformDataSourceError = (message: string) => {
  const now = Date.now()
  if (message === lastPlatformErrorNotice && now - lastPlatformErrorNoticeAt < platformErrorNoticeInterval) return

  lastPlatformErrorNotice = message
  lastPlatformErrorNoticeAt = now
  window['$message']?.error(message)
}

const categoryLabelMap: Record<string, string> = {
  light: '智能照明',
  lighting: '智能照明',
  sensor: '环境监测',
  security: '安防监控',
  door_lock: '智能门锁',
  air_conditioner: '环境调节',
  curtain: '智能窗帘',
  gateway: '接入网关'
}

const categoryLabel = (value: unknown) => {
  const key = String(value ?? '').trim()
  return categoryLabelMap[key] || key || '未分类'
}

const asList = (value: any) => Array.isArray(value) ? value : []

const normalizeStatusBuckets = (dataset: any): PlatformStatusBucket[] => {
  if (Array.isArray(dataset?.category_statuses)) return dataset.category_statuses
  return Object.entries(dataset?.categories || {}).map(([label, total]) => ({
    label,
    total: Number(total || 0),
    online: Number(total || 0),
    offline: 0,
    warning: 0
  }))
}

const normalizeRoomBuckets = (dataset: any): PlatformStatusBucket[] => {
  if (Array.isArray(dataset?.rooms)) return dataset.rooms
  return []
}

const normalizeTimeLabel = (value: unknown) => {
  const text = String(value ?? '').trim()
  if (!text) return '-'
  // 后端聚合序列可能已经返回“月-日 时:分”，不再交给 Date 做宽松解析。
  if (!/^\d{4}-\d{2}-\d{2}(?:T|\s)/.test(text)) return text
  const parsed = new Date(text)
  if (Number.isNaN(parsed.getTime())) return text
  return parsed.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
}

const formatStatusUpdatedAt = (value: unknown) => {
  const text = String(value ?? '').trim()
  if (!text) return '-'
  const parsed = new Date(text)
  if (Number.isNaN(parsed.getTime())) return text
  return parsed.toLocaleString('zh-CN', { hour12: false })
}

const normalizePlatformCommonData = (componentKey: string, dataset: any) => {
  const total = Number(dataset?.total || 0)
  const online = Number(dataset?.online || 0)
  const offline = Number(dataset?.offline || 0)
  const warning = Number(dataset?.warning || 0)
  const categoryBuckets = normalizeStatusBuckets(dataset)
  const roomBuckets = normalizeRoomBuckets(dataset)
  const items = asList(dataset?.items)
  const snapshotFresh = dataset?.snapshot_fresh === true
  const snapshotTimestamp = dataset?.status_updated_at
    ? formatStatusUpdatedAt(dataset.status_updated_at)
    : '暂无同步时间'
  const snapshotSubtitle = snapshotFresh
    ? `平台状态快照 ${snapshotTimestamp}`
    : `历史状态快照 ${snapshotTimestamp} · 当前状态未知`

  switch (componentKey) {
    case 'DeviceOnlineOverviewCard':
      return {
        title: '设备最近同步总览',
        subtitle: snapshotSubtitle,
        dataset: [
          { label: '可控硬件', value: Number(dataset?.real_controllable_total || 0), unit: '台', tone: 'info' },
          { label: '只读实体', value: Number(dataset?.real_readonly_total || 0), unit: '条', tone: 'info' },
          { label: snapshotFresh ? '最近同步在线' : '历史快照在线', value: online, unit: '条', tone: snapshotFresh ? 'success' : 'muted' },
          { label: '设备记录', value: total, unit: '条', tone: 'info' }
        ]
      }
    case 'DeviceOnlineCapsuleMatrix':
      return {
        title: '设备最近同步在线率',
        subtitle: snapshotFresh ? '按设备类型统计平台状态快照' : '历史状态快照，当前在线率未知',
        dataset: categoryBuckets.map(item => {
          const itemTotal = Number(item.total || 0)
          const itemOnline = Number(item.online || 0)
          return {
            label: categoryLabel(item.label),
            online: itemOnline,
            offline: Number(item.offline || 0),
            warning: Number(item.warning || 0),
            rate: snapshotFresh && itemTotal > 0 ? Math.round(itemOnline / itemTotal * 100) : null,
            snapshotFresh
          }
        })
      }
    case 'DeviceStatusIndicatorLights':
      return {
        title: '设备快照状态指示灯',
        subtitle: snapshotFresh ? '按设备类型展示最近同步状态' : '历史状态快照，指示灯已降级',
        dataset: categoryBuckets.map(item => ({
          label: categoryLabel(item.label),
          description: `${snapshotFresh ? '最近同步在线' : '历史快照在线'} ${Number(item.online || 0)} / 共 ${Number(item.total || 0)}`,
          count: Number(item.total || 0),
          status: snapshotFresh
            ? Number(item.warning || 0) > 0 ? 'warning' : Number(item.offline || 0) > 0 ? 'offline' : 'online'
            : 'historical',
          statusText: snapshotFresh ? undefined : '历史值'
        }))
      }
    case 'RoomStatusCabin':
      return {
        title: '房间最近同步状态',
        subtitle: snapshotFresh ? '按设备分组展示平台状态快照' : '历史状态快照，当前房间状态未知',
        dataset: roomBuckets.map(item => ({
          room: item.label || '未分组',
          status: snapshotFresh
            ? Number(item.offline || 0) > 0 ? '最近同步需关注' : '最近同步正常'
            : '历史快照',
          temp: '-',
          humidity: '-',
          devices: `${Number(item.online || 0)}/${Number(item.total || 0)} ${snapshotFresh ? '最近同步在线' : '历史快照在线'}`,
          scene: snapshotFresh
            ? Number(item.warning || 0) > 0 ? `${Number(item.warning || 0)} 条异常` : '无活动告警'
            : '当前告警状态未知',
          snapshotFresh
        }))
      }
    case 'RoomEnvironmentMetricsCard': {
      const summary = dataset?.summary || {}
      return {
        title: '环境与遥测指标',
        subtitle: total > 0 || summary.count > 0 ? '来自当前工作空间已采集数据' : '当前暂无已采集环境数据',
        dataset: [
          { label: '最新值', value: Number(summary.latest_value || 0), unit: '', trend: '最近上报' },
          { label: '平均值', value: Number(summary.average || 0), unit: '', trend: '当前筛选范围' },
          { label: '数据点', value: Number(summary.count || 0), unit: '条', trend: '真实落库记录' },
          { label: '指标类型', value: Number(summary.metric_count || 0), unit: '种', trend: '当前筛选范围' }
        ]
      }
    }
    case 'SecurityAlertPulsePanel':
      return {
        title: '安防告警态势',
        subtitle: items.length > 0 ? '来自当前工作空间告警记录' : '当前筛选范围没有告警记录',
        dataset: [
          { label: '告警记录', value: items.length, note: items.length > 0 ? '请核对记录详情' : '暂无记录', tone: items.length > 0 ? 'danger' : 'info' },
          {
            label: snapshotFresh ? '最近同步离线' : '历史快照离线',
            value: Number(dataset?.offline || 0),
            note: snapshotFresh ? '设备状态快照' : '不能代表当前状态',
            tone: snapshotFresh ? Number(dataset?.offline || 0) > 0 ? 'warning' : 'success' : 'info'
          }
        ]
      }
    case 'SceneLinkageTimeline':
      return {
        title: '场景联动时间轴',
        subtitle: items.length > 0 ? '最近场景执行记录' : '当前没有场景执行记录',
        dataset: items.map(item => ({
          time: normalizeTimeLabel(item.executed_at || item.created_at),
          scene: item.scene_name || item.scene || '未命名场景',
          trigger: item.trigger_source || item.trigger || '-',
          action: item.action || item.message || item.result_message || '-',
          result: item.status || item.result_status || '未知'
        }))
      }
    case 'SceneLinkageRecordList':
      return {
        title: '场景联动记录',
        subtitle: items.length > 0 ? '最近真实执行结果' : '当前没有场景执行记录',
        dataset: items.map(item => ({
          time: normalizeTimeLabel(item.executed_at || item.created_at),
          scene: item.scene_name || item.scene || '未命名场景',
          trigger: item.trigger_source || item.trigger || '-',
          status: item.status || item.result_status || '未知'
        }))
      }
    default:
      return dataset
  }
}

const normalizeAnalyticsSeries = (dataset: any) => {
  const source = asList(dataset?.trend_series).map(item => [String(item.label ?? '-'), Number(item.value || 0)])
  return source
}

const normalizePlatformEchartsOption = (
  componentKey: string,
  dataset: any,
  currentOption: any = {},
  failureText = ''
) => {
  const categoryBuckets = normalizeStatusBuckets(dataset)
  const roomBuckets = normalizeRoomBuckets(dataset)
  const items = asList(dataset?.items)

  const buildOption = (
    hasData: boolean,
    emptyText: string,
    successText: string,
    nextOption: Record<string, any>
  ) => ({
    title: {
      ...currentOption?.title,
      subtext: hasData ? successText : failureText || emptyText,
      textStyle: {
        ...currentOption?.title?.textStyle,
        color: '#dceaff',
        fontSize: 18,
        fontWeight: 600
      },
      subtextStyle: {
        ...currentOption?.title?.subtextStyle,
        color: 'rgba(194, 216, 255, 0.68)',
        fontSize: 12
      }
    },
    legend: currentOption?.legend ? { ...currentOption.legend, show: hasData } : undefined,
    xAxis: currentOption?.xAxis ? { ...currentOption.xAxis, show: hasData } : undefined,
    yAxis: currentOption?.yAxis ? { ...currentOption.yAxis, show: hasData } : undefined,
    graphic: hasData ? [] : [{
      type: 'text',
      left: 'center',
      top: 'middle',
      style: {
        text: emptyText,
        fill: 'rgba(194, 216, 255, 0.72)',
        fontSize: 14
      }
    }],
    ...nextOption
  })

  switch (componentKey) {
    case 'EnvironmentTrendLine': {
      const source = normalizeAnalyticsSeries(dataset)
      return buildOption(source.length > 0, '当前没有 Home Assistant 环境采集数据', '当前工作空间环境采集趋势', {
        dataset: { dimensions: ['时间', '指标值'], source: normalizeAnalyticsSeries(dataset) },
        series: [{ type: 'line', name: '已采集指标', smooth: true, showSymbol: true }]
      })
    }
    case 'HomeEnergyTrendChart': {
      const source = normalizeAnalyticsSeries(dataset)
      return buildOption(source.length > 0, '当前没有 Home Assistant 能耗采集数据', '当前工作空间能耗采集趋势', {
        dataset: { dimensions: ['时间', '能耗'], source: normalizeAnalyticsSeries(dataset) },
        series: [{ type: 'line', name: '已采集能耗', smooth: true, showSymbol: true, areaStyle: {} }]
      })
    }
    case 'RoomDeviceRankingChart':
      return buildOption(roomBuckets.length > 0, '当前没有真实设备分组数据', '按房间统计真实接入设备', {
        dataset: {
          dimensions: ['房间', '设备数量'],
          source: roomBuckets.map(item => [item.label || '未分组', Number(item.total || 0)])
        },
        series: [{ type: 'bar', name: '设备数量' }]
      })
    case 'DeviceTypeDonutChart':
      return buildOption(categoryBuckets.length > 0, '当前没有真实设备分类数据', '当前工作空间真实设备分类', {
        dataset: {
          dimensions: ['类型', '数量'],
          source: categoryBuckets.map(item => [categoryLabel(item.label), Number(item.total || 0)])
        },
        series: [{ type: 'pie', name: '设备数量', radius: ['42%', '66%'], center: ['50%', '58%'], encode: { itemName: '类型', value: '数量' } }]
      })
    case 'AlertEventTrendChart': {
      const counts = new Map<string, number>()
      items.forEach(item => {
        const label = normalizeTimeLabel(item.reported_at || item.created_at)
        counts.set(label, (counts.get(label) || 0) + 1)
      })
      return buildOption(counts.size > 0, '当前没有真实告警记录', '当前工作空间告警趋势', {
        dataset: { dimensions: ['时间', '告警数'], source: Array.from(counts.entries()) },
        series: [{ type: 'bar', name: '告警记录' }]
      })
    }
    default:
      return { dataset }
  }
}

/**
 * setdata 数据监听与更改
 * @param targetComponent
 * @param useChartEditStore 若直接引会报错，只能动态传递
 * @param updateCallback 自定义更新函数
 */
export const useChartDataFetch = (
  targetComponent: CreateComponentType,
  useChartEditStore: ChartEditStoreType,
  updateCallback?: (...args: any) => any
) => {
  const vChartRef = ref<typeof VChart | null>(null)
  let fetchInterval: ReturnType<typeof setInterval> | undefined
  let stopRequestWatch: (() => void) | undefined
  let echartsUpdateFrame: number | undefined
  let requestPending = false
  let disposed = false

  // 数据池
  const { addGlobalDataInterface } = useChartDataPondFetch()

  // 组件类型
  const { chartFrame } = targetComponent.chartConfig

  if (targetComponent.request.platformDataSource?.enabled) {
    if (chartFrame === ChartFrameEnum.ECHARTS) {
      Object.assign(targetComponent.option, normalizePlatformEchartsOption(targetComponent.key, {}, targetComponent.option))
    } else if (updateCallback) {
      // 平台数据源首屏从空态开始，避免模板默认值在真实请求返回前短暂冒充运行数据。
      updateCallback({
        title: targetComponent.option?.title || '平台数据',
        subtitle: '正在读取平台数据',
        dataset: []
      })
    }
  }

  // eCharts 组件配合 vChart 库更新方式
  const echartsUpdateHandle = (option: any) => {
    if (chartFrame === ChartFrameEnum.ECHARTS) {
      if (vChartRef.value) {
        if (echartsUpdateFrame) cancelAnimationFrame(echartsUpdateFrame)
        echartsUpdateFrame = requestAnimationFrame(() => {
          if (!disposed && vChartRef.value) setOption(vChartRef.value, option, false)
        })
      }
    }
  }

  const requestIntervalFn = () => {
    const chartEditStore = useChartEditStore()

    // 全局数据
    const {
      requestOriginUrl,
      requestIntervalUnit: globalUnit,
      requestInterval: globalRequestInterval
    } = toRefs(chartEditStore.getRequestGlobalConfig)

    // 目标组件
    const {
      requestDataType,
      requestIntervalUnit: targetUnit,
      requestInterval: targetInterval
    } = toRefs(targetComponent.request)

    // 非请求类型
    if (requestDataType.value !== RequestDataTypeEnum.AJAX) return

    try {
      // 处理地址
      // @ts-ignore
      if (targetComponent.request.requestUrl || targetComponent.request.platformDataSource?.enabled) {
        // requestOriginUrl 允许为空
        const completePath = requestOriginUrl && requestOriginUrl.value + targetComponent.request.requestUrl
        if (!completePath && !targetComponent.request.platformDataSource?.enabled) return

        if (fetchInterval) clearInterval(fetchInterval)

        const fetchFn = async () => {
          if (requestPending || disposed) return
          requestPending = true
          try {
            const res = await customizeHttp(toRaw(targetComponent.request), toRaw(chartEditStore.getRequestGlobalConfig), {
              projectId: chartEditStore.getProjectInfo[ProjectInfoEnum.PROJECT_ID],
              componentId: targetComponent.id
            })
            if (res && !disposed) {
              if (targetComponent.request.platformDataSource?.enabled) {
                reportPlatformDataStatus(targetComponent.id, true)
              }
              try {
                const filter = targetComponent.filter
                const responseData = newFunctionHandle(res.data, res, filter)
                const isPlatformSource = Boolean(targetComponent.request.platformDataSource?.enabled)
                if (chartFrame === ChartFrameEnum.ECHARTS && isPlatformSource) {
                  // 平台 ECharts 组件只修改响应式 option，由 vue-echarts 在稳定渲染阶段统一更新。
                  Object.assign(targetComponent.option, normalizePlatformEchartsOption(targetComponent.key, responseData, targetComponent.option))
                } else if (updateCallback) {
                  updateCallback(isPlatformSource
                    ? normalizePlatformCommonData(targetComponent.key, responseData)
                    : responseData)
                } else if (chartFrame === ChartFrameEnum.ECHARTS) {
                  echartsUpdateHandle({ dataset: responseData })
                }
              } catch (error) {
                console.error(error)
              }
            }
          } catch (error) {
            if (disposed || !targetComponent.request.platformDataSource?.enabled) return

            const sessionExpired = isPlatformDataSourceSessionExpiredError(error)
            const message = sessionExpired
              ? '编辑会话已失效，请从主平台重新进入设计器'
              : resolvePlatformDataSourceError(error)
            const componentMessage = sessionExpired
              ? message
              : ' '
            if (sessionExpired) {
              // 会话恢复前停止当前组件的定时器和参数监听，避免无效请求持续重试。
              if (fetchInterval) clearInterval(fetchInterval)
              fetchInterval = undefined
              stopRequestWatch?.()
              stopRequestWatch = undefined
            }
            if (!sessionExpired) reportPlatformDataStatus(targetComponent.id, false)
            if (!isPreview()) notifyPlatformDataSourceError(message)
            if (chartFrame === ChartFrameEnum.ECHARTS) {
              // 请求失败时清空旧序列，避免将模板示例或过期值冒充实时数据。
              Object.assign(targetComponent.option, normalizePlatformEchartsOption(targetComponent.key, {}, targetComponent.option, componentMessage))
            } else if (updateCallback) {
              updateCallback({
                title: targetComponent.option?.title || '平台数据',
                subtitle: componentMessage,
                dataset: []
              })
            }
          } finally {
            requestPending = false
          }
        }

        // 普通初始化与组件交互处理监听
        stopRequestWatch = watch(
          () => [targetComponent.request.requestParams, targetComponent.request.platformDataSource?.params],
          () => {
            void fetchFn()
          },
          {
            immediate: true,
            deep: true
          }
        )

        // 定时时间
        const configuredTime = targetInterval && !isNil(targetInterval.value) ? targetInterval.value : globalRequestInterval.value
        const sourceCode = targetComponent.request.platformDataSource?.sourceCode || ''
        const refreshMinimum = isPreview() ? platformPreviewRefreshMinimum : platformEditRefreshMinimum
        const time = sourceCode
          ? Math.max(Number(configuredTime || 0), refreshMinimum[sourceCode] || (isPreview() ? 1 : 10))
          : configuredTime
        // 单位
        const unit = targetInterval && !isNil(targetInterval.value) ? targetUnit.value : globalUnit.value
        // 开启轮询
        if (time) {
          fetchInterval = setInterval(fetchFn, intervalUnitHandle(time, unit))
        }
      }
      // eslint-disable-next-line no-empty
    } catch (error) {
      console.log(error)
    }
  }

  if (isPreview()) {
    targetComponent.request.requestDataType === RequestDataTypeEnum.Pond
      ? addGlobalDataInterface(targetComponent, useChartEditStore, (newData: any) => {
          echartsUpdateHandle(newData)
          if (updateCallback) updateCallback(newData)
        })
      : requestIntervalFn()
  } else {
    requestIntervalFn()
  }

  onBeforeUnmount(() => {
    disposed = true
    if (fetchInterval) clearInterval(fetchInterval)
    if (echartsUpdateFrame) cancelAnimationFrame(echartsUpdateFrame)
    stopRequestWatch?.()
  })

  return { vChartRef }
}
