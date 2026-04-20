import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { RoomStatusCabinConfig } from './index'

export const option = {
  title: '房间状态舱',
  subtitle: '按空间查看环境与场景运行状态',
  dataset: [
    { room: '客厅', status: '舒适', temp: '24.6°C', humidity: '51%', devices: 12, scene: '回家模式' },
    { room: '主卧', status: '睡眠', temp: '23.4°C', humidity: '55%', devices: 8, scene: '睡眠模式' },
    { room: '厨房', status: '待机', temp: '25.1°C', humidity: '48%', devices: 6, scene: '无人值守' },
    { room: '书房', status: '工作', temp: '24.1°C', humidity: '50%', devices: 5, scene: '阅读模式' }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = RoomStatusCabinConfig.key
  public chartConfig = cloneDeep(RoomStatusCabinConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 520
    this.attr.h = 300
  }
}
