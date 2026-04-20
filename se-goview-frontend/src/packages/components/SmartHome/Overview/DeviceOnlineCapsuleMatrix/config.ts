import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { DeviceOnlineCapsuleMatrixConfig } from './index'

export const option = {
  title: '设备在线率矩阵',
  subtitle: '按设备类型展示在线率、离线数与异常数',
  dataset: [
    { label: '智能照明', online: 12, offline: 1, warning: 0, rate: 92 },
    { label: '环境监测', online: 8, offline: 1, warning: 1, rate: 80 },
    { label: '安防监控', online: 6, offline: 0, warning: 1, rate: 86 },
    { label: '智能家电', online: 5, offline: 1, warning: 0, rate: 83 }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = DeviceOnlineCapsuleMatrixConfig.key
  public chartConfig = cloneDeep(DeviceOnlineCapsuleMatrixConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 500
    this.attr.h = 280
  }
}
