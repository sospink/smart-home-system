import { sessionApi } from '@/api/path'
import { ResultEnum } from '@/enums/httpEnum'
import { StorageEnum } from '@/enums/storageEnum'
import { useSystemStore } from '@/store/modules/systemStore/systemStore'
import { SystemStoreEnum, SystemStoreUserInfoEnum } from '@/store/modules/systemStore/systemStore.d'
import { clearLocalStorage, getLocalStorage } from '@/utils/storage'
import type { LoginResult } from '@/api/path/system.d'

// applyGoviewLoginResult 负责把 GoView 登录返回同步到本地状态，兼容原生设计器读写逻辑。
export const applyGoviewLoginResult = (data: LoginResult) => {
  const systemStore = useSystemStore()
  const { tokenValue, tokenName } = data.token
  const { nickname, username, id } = data.userinfo

  systemStore.setItem(SystemStoreEnum.USER_INFO, {
    [SystemStoreUserInfoEnum.USER_TOKEN]: tokenValue,
    [SystemStoreUserInfoEnum.TOKEN_NAME]: tokenName,
    [SystemStoreUserInfoEnum.USER_ID]: id,
    [SystemStoreUserInfoEnum.USER_NAME]: username,
    [SystemStoreUserInfoEnum.NICK_NAME]: nickname,
  })
}

// hasGoviewLocalSession 负责判断本地是否已存在可直接使用的 GoView 登录态。
export const hasGoviewLocalSession = () => {
  const info = getLocalStorage(StorageEnum.GO_SYSTEM_STORE)
  if (!info) {
    return false
  }

  const token = info[SystemStoreEnum.USER_INFO]?.[SystemStoreUserInfoEnum.USER_TOKEN]
  return Boolean(token)
}

// clearGoviewLocalSession 负责在会话失效时清理本地缓存。
export const clearGoviewLocalSession = () => {
  clearLocalStorage(StorageEnum.GO_SYSTEM_STORE)
}

// restoreGoviewSession 负责在本地无 token 时尝试通过 Cookie 恢复 GoView 会话。
export const restoreGoviewSession = async () => {
  if (hasGoviewLocalSession()) {
    return true
  }

  const res = await sessionApi()
  if (!res || res.code !== ResultEnum.SUCCESS || !res.data) {
    return false
  }

  applyGoviewLoginResult(res.data)
  return true
}
