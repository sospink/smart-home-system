import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const RoomStatusCabinConfig: ConfigType = {
  key: 'RoomStatusCabin',
  chartKey: 'SHRoomStatusCabin',
  conKey: 'CSHRoomStatusCabin',
  title: '房间状态舱',
  category: ChatCategoryEnum.ENVIRONMENT,
  categoryName: ChatCategoryEnumName.ENVIRONMENT,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'smart-home-room-cabin.svg'
}
