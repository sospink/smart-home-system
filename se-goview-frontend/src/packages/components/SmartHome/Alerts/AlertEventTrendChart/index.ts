import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const AlertEventTrendChartConfig: ConfigType = {
  key: 'AlertEventTrendChart',
  chartKey: 'SHAlertEventTrendChart',
  conKey: 'CSHAlertEventTrendChart',
  title: '告警事件趋势图',
  category: ChatCategoryEnum.ALERTS,
  categoryName: ChatCategoryEnumName.ALERTS,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.ECHARTS,
  image: 'bar_line.png'
}
