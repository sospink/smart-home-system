import { ModuleTypeEnum } from '@/enums/httpEnum'

// 接口白名单（免登录）
export const fetchAllowList = [
  // 登录
  `${ModuleTypeEnum.SYSTEM}/login`,
  // 单点登录
  `${ModuleTypeEnum.SYSTEM}/sso-login`,
  // 当前会话
  `${ModuleTypeEnum.SYSTEM}/session`,
  // 获取 OSS 接口
  `${ModuleTypeEnum.SYSTEM}/getOssInfo`,
  // 预览获取数据
  `${ModuleTypeEnum.PROJECT}/getData`,
]

// 接口黑名单
export const fetchBlockList = []
