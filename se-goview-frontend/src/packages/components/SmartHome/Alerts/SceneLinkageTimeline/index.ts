import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const SceneLinkageTimelineConfig: ConfigType = {
  key: 'SceneLinkageTimeline',
  chartKey: 'SHSceneLinkageTimeline',
  conKey: 'CSHSceneLinkageTimeline',
  title: '场景联动时间轴',
  category: ChatCategoryEnum.ALERTS,
  categoryName: ChatCategoryEnumName.ALERTS,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'smart-home-scene-timeline.svg'
}
