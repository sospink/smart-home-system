import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { RoomEnvironmentMetricsCardConfig } from './index'

export const option = {
  title: '房间环境指标',
  subtitle: '客厅与公共区域实时环境',
  dataset: [
    { label: '温度', value: 24.6, unit: '°C', trend: '舒适' },
    { label: '湿度', value: 51, unit: '%', trend: '稳定' },
    { label: 'PM2.5', value: 18, unit: 'μg/m³', trend: '优' },
    { label: 'CO₂', value: 562, unit: 'ppm', trend: '正常' }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = RoomEnvironmentMetricsCardConfig.key
  public chartConfig = cloneDeep(RoomEnvironmentMetricsCardConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 420
    this.attr.h = 220
  }
}
