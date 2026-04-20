import { ConfigType, PackagesCategoryEnum, ChartFrameEnum } from '@/packages/index.d'
import { ChatCategoryEnum, ChatCategoryEnumName } from '../../index.d'

export const SecurityAlertPulsePanelConfig: ConfigType = {
  key: 'SecurityAlertPulsePanel',
  chartKey: 'SHSecurityAlertPulsePanel',
  conKey: 'CSHSecurityAlertPulsePanel',
  title: '安防告警脉冲面板',
  category: ChatCategoryEnum.ALERTS,
  categoryName: ChatCategoryEnumName.ALERTS,
  package: PackagesCategoryEnum.SMARTHOME,
  chartFrame: ChartFrameEnum.COMMON,
  image: 'smart-home-security-pulse.svg'
}
