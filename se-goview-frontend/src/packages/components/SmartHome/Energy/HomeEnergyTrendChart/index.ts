import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const HomeEnergyTrendChartConfig: ConfigType = {
  key: 'HomeEnergyTrendChart',
  chartKey: 'SHHomeEnergyTrendChart',
  conKey: 'CSHHomeEnergyTrendChart',
  title: '家庭能耗趋势图',
  category: ChatCategoryEnum.ENERGY,
  categoryName: ChatCategoryEnumName.ENERGY,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.ECHARTS,
  image: 'line.png'
}
