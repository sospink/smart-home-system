import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { SecurityAlertPulsePanelConfig } from './index'

export const option = {
  title: '安防告警态势',
  subtitle: '等待平台告警与设备状态快照',
  dataset: [
    { label: '活动告警', value: 0, tone: 'success', note: '等待告警记录' },
    { label: '最近同步离线', value: 0, tone: 'success', note: '等待设备状态快照' }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = SecurityAlertPulsePanelConfig.key
  public chartConfig = cloneDeep(SecurityAlertPulsePanelConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 500
    this.attr.h = 300
  }
}
