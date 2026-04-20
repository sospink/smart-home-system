import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { DeviceOnlineOverviewCardConfig } from './index'

export const option = {
  title: '设备在线总览',
  subtitle: '当前家庭设备运行概况',
  dataset: [
    { label: '在线设备', value: 28, unit: '台', tone: 'success' },
    { label: '离线设备', value: 4, unit: '台', tone: 'warning' },
    { label: '告警设备', value: 2, unit: '台', tone: 'danger' },
    { label: '设备总数', value: 32, unit: '台', tone: 'info' }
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
