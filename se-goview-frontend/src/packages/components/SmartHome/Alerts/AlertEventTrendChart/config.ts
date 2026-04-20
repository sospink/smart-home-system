import cloneDeep from 'lodash/cloneDeep'
import { echartOptionProfixHandle, PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { AlertEventTrendChartConfig } from './index'

export const includes = ['legend', 'xAxis', 'yAxis', 'grid']

const option = {
  title: {
    text: '告警事件趋势',
    subtext: '最近 7 天安防与异常联动概览',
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
    dimensions: ['日期', '烟雾告警', '门磁异常', '漏水告警', '离线设备'],
    source: [
      ['周一', 1, 2, 0, 3],
      ['周二', 0, 1, 1, 2],
      ['周三', 2, 1, 0, 1],
      ['周四', 1, 3, 1, 2],
      ['周五', 2, 2, 1, 4],
      ['周六', 1, 1, 2, 3],
      ['周日', 0, 2, 1, 2]
    ]
  },
  series: [
    {
      type: 'bar',
      name: '烟雾告警',
      stack: '告警',
      itemStyle: { color: '#FF7D7D', borderRadius: [4, 4, 0, 0] }
    },
    {
      type: 'bar',
      name: '门磁异常',
      stack: '告警',
      itemStyle: { color: '#FFB84D', borderRadius: [4, 4, 0, 0] }
    },
    {
      type: 'bar',
      name: '漏水告警',
      stack: '告警',
      itemStyle: { color: '#57C6FF', borderRadius: [4, 4, 0, 0] }
    },
    {
      type: 'bar',
      name: '离线设备',
      stack: '告警',
      itemStyle: { color: '#8B9CFF', borderRadius: [4, 4, 0, 0] }
    }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = AlertEventTrendChartConfig.key
  public chartConfig = cloneDeep(AlertEventTrendChartConfig)
  public option = echartOptionProfixHandle(option, includes)

  constructor() {
    super()
    this.attr.w = 500
    this.attr.h = 280
  }
}
