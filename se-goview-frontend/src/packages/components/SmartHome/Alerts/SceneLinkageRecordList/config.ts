import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { SceneLinkageRecordListConfig } from './index'

export const option = {
  title: '场景联动记录',
  subtitle: '最近 6 条场景触发结果',
  dataset: [
    { time: '08:10', scene: '离家布防', trigger: '门锁上锁', status: '成功' },
    { time: '12:35', scene: '午休模式', trigger: '一键场景面板', status: '成功' },
    { time: '18:42', scene: '回家模式', trigger: '门锁解锁', status: '成功' },
    { time: '21:15', scene: '观影模式', trigger: '语音指令', status: '成功' },
    { time: '22:40', scene: '安防巡检', trigger: '定时任务', status: '处理中' },
    { time: '23:05', scene: '睡眠模式', trigger: '卧室人体感应', status: '成功' }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = SceneLinkageRecordListConfig.key
  public chartConfig = cloneDeep(SceneLinkageRecordListConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 500
    this.attr.h = 260
  }
}
