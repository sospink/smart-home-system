import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { DeviceStatusIndicatorLightsConfig } from './index'

export const option = {
  title: '设备状态指示灯',
  subtitle: '按设备类型展示在线、离线、告警和禁用状态',
  dataset: [
    { label: '智能照明', status: 'online', statusText: '在线', count: 12, description: '灯光回路运行正常' },
    { label: '环境监测', status: 'warning', statusText: '告警', count: 1, description: '客厅温湿度传感器需关注' },
    { label: '安防监控', status: 'online', statusText: '在线', count: 6, description: '门锁与摄像头在线' },
    { label: '智能家电', status: 'offline', statusText: '离线', count: 1, description: '扫地机器人离线' }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = DeviceStatusIndicatorLightsConfig.key
  public chartConfig = cloneDeep(DeviceStatusIndicatorLightsConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 460
    this.attr.h = 260
  }
}
