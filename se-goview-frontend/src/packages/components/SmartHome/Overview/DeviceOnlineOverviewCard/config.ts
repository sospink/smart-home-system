import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { DeviceOnlineOverviewCardConfig } from './index'

export const option = {
  title: '设备最近同步总览',
  subtitle: '等待平台状态快照',
  dataset: [
    { label: '可控硬件', value: 0, unit: '台', tone: 'success' },
    { label: '只读实体', value: 0, unit: '条', tone: 'info' },
    { label: '最近同步在线', value: 0, unit: '条', tone: 'success' },
    { label: '设备记录', value: 0, unit: '条', tone: 'info' }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = DeviceOnlineOverviewCardConfig.key
  public chartConfig = cloneDeep(DeviceOnlineOverviewCardConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 420
    this.attr.h = 200
  }
}
