import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const SceneLinkageRecordListConfig: ConfigType = {
  key: 'SceneLinkageRecordList',
  chartKey: 'SHSceneLinkageRecordList',
  conKey: 'CSHSceneLinkageRecordList',
  title: '场景联动记录列表',
  category: ChatCategoryEnum.ALERTS,
  categoryName: ChatCategoryEnumName.ALERTS,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'table_scrollboard.png'
}
