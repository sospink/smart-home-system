import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const EnvironmentTrendLineConfig: ConfigType = {
  key: 'EnvironmentTrendLine',
  chartKey: 'SHEnvironmentTrendLine',
  conKey: 'CSHEnvironmentTrendLine',
  title: '环境趋势折线图',
  category: ChatCategoryEnum.ENVIRONMENT,
  categoryName: ChatCategoryEnumName.ENVIRONMENT,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.ECHARTS,
  image: 'line_gradient.png'
}
