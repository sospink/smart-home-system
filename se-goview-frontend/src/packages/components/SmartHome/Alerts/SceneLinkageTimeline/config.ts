import cloneDeep from 'lodash/cloneDeep'
import { PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { SceneLinkageTimelineConfig } from './index'

export const option = {
  title: '场景联动时间轴',
  subtitle: '触发条件、执行动作与结果串联展示',
  dataset: [
    { time: '07:30', scene: '晨起模式', trigger: '卧室人体感应', action: '窗帘开启 + 新风启动', result: '成功' },
    { time: '18:42', scene: '回家模式', trigger: '门锁解锁', action: '灯光开启 + 空调预冷', result: '成功' },
    { time: '21:15', scene: '观影模式', trigger: '语音指令', action: '主灯关闭 + 幕布落下', result: '成功' },
    { time: '23:05', scene: '睡眠模式', trigger: '卧室场景面板', action: '空调静音 + 安防布防', result: '处理中' }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = SceneLinkageTimelineConfig.key
  public chartConfig = cloneDeep(SceneLinkageTimelineConfig)
  public option = cloneDeep(option)

  constructor() {
    super()
    this.attr.w = 560
    this.attr.h = 300
  }
}
