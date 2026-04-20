import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const DeviceOnlineCapsuleMatrixConfig: ConfigType = {
  key: 'DeviceOnlineCapsuleMatrix',
  chartKey: 'SHDeviceOnlineCapsuleMatrix',
  conKey: 'CSHDeviceOnlineCapsuleMatrix',
  title: '设备在线率胶囊矩阵',
  category: ChatCategoryEnum.OVERVIEW,
  categoryName: ChatCategoryEnumName.OVERVIEW,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'smart-home-capsule-matrix.svg'
}
