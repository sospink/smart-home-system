import cloneDeep from 'lodash/cloneDeep'
import { echartOptionProfixHandle, PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { EnvironmentTrendLineConfig } from './index'

export const includes = ['legend', 'xAxis', 'yAxis', 'grid']

const option = {
  title: {
    text: '环境趋势',
    subtext: '温度 / 湿度 / PM2.5 最近 7 个时间点',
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
    trigger: 'axis'
  },
  legend: {
    show: true,
    bottom: 0,
    textStyle: {
      color: '#C7D8FF'
    }
  },
  grid: {
    top: 62,
    left: 44,
    right: 18,
    bottom: 46
  },
  xAxis: {
    type: 'category'
  },
  yAxis: {
    type: 'value'
  },
  dataset: {
    dimensions: ['时间', '温度', '湿度', 'PM2.5'],
    source: [
      ['06:00', 22.8, 58, 22],
      ['09:00', 23.6, 55, 19],
      ['12:00', 24.9, 50, 16],
      ['15:00', 25.5, 48, 14],
      ['18:00', 24.4, 52, 15],
      ['21:00', 23.5, 56, 17],
      ['24:00', 22.9, 59, 20]
    ]
  },
  series: [
    {
      type: 'line',
      name: '温度',
      smooth: true,
      showSymbol: true,
      symbolSize: 6,
      lineStyle: { width: 3, color: '#57C6FF' },
      itemStyle: { color: '#57C6FF' }
    },
    {
      type: 'line',
      name: '湿度',
      smooth: true,
      showSymbol: true,
      symbolSize: 6,
      lineStyle: { width: 3, color: '#5FE3B2' },
      itemStyle: { color: '#5FE3B2' }
    },
    {
      type: 'line',
      name: 'PM2.5',
      smooth: true,
      showSymbol: true,
      symbolSize: 6,
      lineStyle: { width: 3, color: '#FFC96B' },
      itemStyle: { color: '#FFC96B' }
    }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = EnvironmentTrendLineConfig.key
  public chartConfig = cloneDeep(EnvironmentTrendLineConfig)
  public option = echartOptionProfixHandle(option, includes)

  constructor() {
    super()
    this.attr.w = 480
    this.attr.h = 280
  }
}
