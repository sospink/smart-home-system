import cloneDeep from 'lodash/cloneDeep'
import { echartOptionProfixHandle, PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { RoomDeviceRankingChartConfig } from './index'

export const includes = ['legend', 'xAxis', 'yAxis', 'grid']

const option = {
  title: {
    text: '房间设备排行',
    subtext: '按房间统计设备数量',
    left: 'center',
    top: 8,
    textStyle: {
      color: '#F4F8FF',
      fontSize: 16,
      fontWeight: 600
    },
    subtextStyle: {
      color: 'rgba(194, 216, 255, 0.72)',
      fontSize: 11
    }
  },
  tooltip: {
    show: true,
    trigger: 'axis',
    axisPointer: {
      type: 'shadow'
    }
  },
  grid: {
    top: 62,
    left: 56,
    right: 24,
    bottom: 20
  },
  xAxis: {
    type: 'value'
  },
  yAxis: {
    type: 'category'
  },
  dataset: {
    dimensions: ['房间', '设备数量'],
    source: [
      ['客厅', 12],
      ['卧室', 9],
      ['厨房', 7],
      ['书房', 6],
      ['阳台', 4]
    ]
  },
  series: [
    {
      type: 'bar',
      name: '设备数量',
      barWidth: 18,
      label: {
        show: true,
        position: 'right',
        color: '#E8F3FF'
      },
      itemStyle: {
        color: '#57C6FF',
        borderRadius: [0, 10, 10, 0]
      }
    }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = RoomDeviceRankingChartConfig.key
  public chartConfig = cloneDeep(RoomDeviceRankingChartConfig)
  public option = echartOptionProfixHandle(option, includes)

  constructor() {
    super()
    this.attr.w = 460
    this.attr.h = 260
  }
}
