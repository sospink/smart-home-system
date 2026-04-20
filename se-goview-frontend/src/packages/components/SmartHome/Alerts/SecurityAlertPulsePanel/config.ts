import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { SecurityAlertPulsePanelConfig } from './index'

export const option = {
  title: '安防告警脉冲面板',
  subtitle: '烟雾、门磁、漏水与离线设备告警态势',
  dataset: [
    { label: '烟雾告警', value: 1, tone: 'danger', note: '厨房探测器触发' },
    { label: '门磁异常', value: 2, tone: 'warning', note: '玄关窗磁离线' },
    { label: '漏水告警', value: 0, tone: 'success', note: '卫生间状态正常' },
    { label: '离线设备', value: 3, tone: 'warning', note: '环境探头待恢复' }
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
