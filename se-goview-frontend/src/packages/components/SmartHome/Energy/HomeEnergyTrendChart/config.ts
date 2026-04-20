import cloneDeep from 'lodash/cloneDeep'
import { echartOptionProfixHandle, PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { HomeEnergyTrendChartConfig } from './index'

export const includes = ['legend', 'xAxis', 'yAxis', 'grid']

const option = {
  title: {
    text: '家庭能耗趋势',
    subtext: '最近 7 天用电与峰谷时段对比',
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
    dimensions: ['日期', '总用电', '峰时用电', '谷时用电'],
    source: [
      ['周一', 18.4, 11.2, 7.2],
      ['周二', 19.1, 11.6, 7.5],
      ['周三', 17.8, 10.8, 7.0],
      ['周四', 20.3, 12.5, 7.8],
      ['周五', 22.6, 14.2, 8.4],
      ['周六', 24.1, 15.6, 8.5],
      ['周日', 21.4, 13.4, 8.0]
    ]
  },
  series: [
    {
      type: 'line',
      name: '总用电',
      smooth: true,
      showSymbol: true,
      symbolSize: 6,
      areaStyle: {
        color: 'rgba(87, 198, 255, 0.16)'
      },
      lineStyle: { width: 3, color: '#57C6FF' },
      itemStyle: { color: '#57C6FF' }
    },
    {
      type: 'line',
      name: '峰时用电',
      smooth: true,
      showSymbol: true,
      symbolSize: 6,
      lineStyle: { width: 3, color: '#FFB84D' },
      itemStyle: { color: '#FFB84D' }
    },
    {
      type: 'line',
      name: '谷时用电',
      smooth: true,
      showSymbol: true,
      symbolSize: 6,
      lineStyle: { width: 3, color: '#5FE3B2' },
      itemStyle: { color: '#5FE3B2' }
    }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = HomeEnergyTrendChartConfig.key
  public chartConfig = cloneDeep(HomeEnergyTrendChartConfig)
  public option = echartOptionProfixHandle(option, includes)

  constructor() {
    super()
    this.attr.w = 480
    this.attr.h = 280
  }
}
