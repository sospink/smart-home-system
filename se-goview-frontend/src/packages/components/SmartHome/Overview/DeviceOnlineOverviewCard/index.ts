import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const DeviceOnlineOverviewCardConfig: ConfigType = {
  key: 'DeviceOnlineOverviewCard',
  chartKey: 'SHDeviceOnlineOverviewCard',
  conKey: 'CSHDeviceOnlineOverviewCard',
  title: '设备在线总览卡',
  category: ChatCategoryEnum.OVERVIEW,
  categoryName: ChatCategoryEnumName.OVERVIEW,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'number.png'
}
