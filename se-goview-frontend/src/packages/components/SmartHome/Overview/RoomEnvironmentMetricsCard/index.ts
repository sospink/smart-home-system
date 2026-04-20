import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const RoomEnvironmentMetricsCardConfig: ConfigType = {
  key: 'RoomEnvironmentMetricsCard',
  chartKey: 'SHRoomEnvironmentMetricsCard',
  conKey: 'CSHRoomEnvironmentMetricsCard',
  title: '房间环境指标卡',
  category: ChatCategoryEnum.OVERVIEW,
  categoryName: ChatCategoryEnumName.OVERVIEW,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'process.png'
}
