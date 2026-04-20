import cloneDeep from 'lodash/cloneDeep'
import { echartOptionProfixHandle, PublicConfigClass } from '@/packages/public'
import { CreateComponentType } from '@/packages/index.d'
import { DeviceTypeDonutChartConfig } from './index'

export const includes = ['legend']

const option = {
  title: {
    text: '设备类型占比',
    subtext: '照明 / 环境 / 安防 / 家电 / 网关',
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
    trigger: 'item'
  },
  legend: {
    show: true,
    bottom: 0,
    textStyle: {
      color: '#C7D8FF'
    }
  },
  dataset: {
    dimensions: ['类型', '数量'],
    source: [
      ['智能照明', 12],
      ['环境监测', 8],
      ['安防监控', 5],
      ['智能家电', 4],
      ['接入网关', 3]
    ]
  },
  series: [
    {
      type: 'pie',
      radius: ['42%', '66%'],
      center: ['50%', '58%'],
      encode: {
        itemName: '类型',
        value: '数量'
      },
      itemStyle: {
        borderRadius: 8,
        borderColor: '#081223',
        borderWidth: 2
      },
      label: {
        color: '#E8F3FF',
        formatter: '{b}\n{d}%'
      }
    }
  ]
}

export default class Config extends PublicConfigClass implements CreateComponentType {
  public key = DeviceTypeDonutChartConfig.key
  public chartConfig = cloneDeep(DeviceTypeDonutChartConfig)
  public option = echartOptionProfixHandle(option, includes)

  constructor() {
    super()
    this.attr.w = 420
    this.attr.h = 280
  }
}
