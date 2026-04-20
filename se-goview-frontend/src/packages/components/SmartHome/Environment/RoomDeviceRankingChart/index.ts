import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const RoomDeviceRankingChartConfig: ConfigType = {
  key: 'RoomDeviceRankingChart',
  chartKey: 'SHRoomDeviceRankingChart',
  conKey: 'CSHRoomDeviceRankingChart',
  title: '房间设备排行图',
  category: ChatCategoryEnum.ENVIRONMENT,
  categoryName: ChatCategoryEnumName.ENVIRONMENT,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.ECHARTS,
  image: 'bar_x.png'
}
