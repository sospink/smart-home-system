import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const DeviceStatusIndicatorLightsConfig: ConfigType = {
  key: 'DeviceStatusIndicatorLights',
  chartKey: 'SHDeviceStatusIndicatorLights',
  conKey: 'CSHDeviceStatusIndicatorLights',
  title: '设备状态指示灯',
  category: ChatCategoryEnum.OVERVIEW,
  categoryName: ChatCategoryEnumName.OVERVIEW,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'smart-home-capsule-matrix.svg'
}
