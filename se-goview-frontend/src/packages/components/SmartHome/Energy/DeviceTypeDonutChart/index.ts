import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const DeviceTypeDonutChartConfig: ConfigType = {
  key: 'DeviceTypeDonutChart',
  chartKey: 'SHDeviceTypeDonutChart',
  conKey: 'CSHDeviceTypeDonutChart',
  title: '设备类型占比环图',
  category: ChatCategoryEnum.ENERGY,
  categoryName: ChatCategoryEnumName.ENERGY,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.ECHARTS,
  image: 'pie-circle.png'
}
