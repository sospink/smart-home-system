import axiosInstance from './axios'
import {
  RequestHttpEnum,
  ContentTypeEnum,
  RequestBodyEnum,
  RequestDataTypeEnum,
  RequestContentTypeEnum,
  RequestParamsObjType
} from '@/enums/httpEnum'
import type { RequestGlobalConfigType, RequestConfigType } from '@/store/modules/chartEditStore/chartEditStore.d'
import { fetchRouteParamsLocation, isPreview } from '@/utils'

export const get = <T = any>(url: string, params?: object) => {
  return axiosInstance<T>({
    url: url,
    method: RequestHttpEnum.GET,
    params: params,
  })
}

export const post = <T = any>(url: string, data?: object, headersType?: string) => {
  return axiosInstance<T>({
    url: url,
    method: RequestHttpEnum.POST,
    data: data,
    headers: {
      'Content-Type': headersType || ContentTypeEnum.JSON
    }
  })
}

export const patch = <T = any>(url: string, data?: object, headersType?: string) => {
  return axiosInstance<T>({
    url: url,
    method: RequestHttpEnum.PATCH,
    data: data,
    headers: {
      'Content-Type': headersType || ContentTypeEnum.JSON
    }
  })
}

export const put = <T = any>(url: string, data?: object, headersType?: ContentTypeEnum) => {
  return axiosInstance<T>({
    url: url,
    method: RequestHttpEnum.PUT,
    data: data,
    headers: {
      'Content-Type': headersType || ContentTypeEnum.JSON
    }
  })
}

export const del = <T = any>(url: string, params?: object) => {
  return axiosInstance<T>({
    url: url,
    method: RequestHttpEnum.DELETE,
    params
  })
}

// 获取请求函数，默认get
export const http = (type?: RequestHttpEnum) => {
  switch (type) {
    case RequestHttpEnum.GET:
      return get

    case RequestHttpEnum.POST:
      return post

    case RequestHttpEnum.PATCH:
      return patch

    case RequestHttpEnum.PUT:
      return put

    case RequestHttpEnum.DELETE:
      return del

    default:
      return get
  }
}
const prefix = 'javascript:'
// 对输入字符进行转义处理
export const translateStr = (target: string | Record<any, any>) => {
  if (typeof target === 'string') {
    if (target.startsWith(prefix)) {
      const funcStr = target.split(prefix)[1]
      let result
      try {
        result = new Function(`${funcStr}`)()
      } catch (error) {
        console.log(error)
        window['$message'].error('js内容解析有误！')
      }
      return result
    } else {
      return target
    }
  }
  for (const key in target) {
    if (Object.prototype.hasOwnProperty.call(target, key)) {
      const subTarget = target[key]
      target[key] = translateStr(subTarget)
    }
  }
  return target
}

type CustomizeHttpRuntime = {
  projectId?: string
  componentId?: string
}

type PlatformDataSourceCacheEntry = {
  expiresAt: number
  response: any
}

const platformDataSourceCache = new Map<string, PlatformDataSourceCacheEntry>()
const platformDataSourcePending = new Map<string, Promise<any>>()
const invalidProjectIds = new Set<string>()
const expiredEditSessionProjectIds = new Set<string>()
export const GOVIEW_PROJECT_INVALID_EVENT = 'goview-project-invalid'
export const GOVIEW_PLATFORM_DATA_STATUS_EVENT = 'goview-platform-data-status'

export class PlatformDataSourceSessionExpiredError extends Error {
  readonly code = 'GOVIEW_EDIT_SESSION_EXPIRED'

  constructor() {
    super('编辑会话已失效，请从主平台重新进入设计器')
    this.name = 'PlatformDataSourceSessionExpiredError'
  }
}

export const isPlatformDataSourceSessionExpiredError = (error: unknown) => {
  return error instanceof PlatformDataSourceSessionExpiredError
}

const platformPreviewCacheDuration: Record<string, number> = {
  'devices-list': 900,
  'devices-status-overview': 900,
  'environment-trend': 900,
  'energy-analytics': 900,
  'alert-events': 900,
  'scene-linkage': 900,
  'data-analytics': 900,
  'timeseries-query': 900,
  'visualization-catalog': 900,
  'collection-logs': 900
}

const platformEditCacheDuration: Record<string, number> = {
  'devices-list': 14500,
  'devices-status-overview': 9500,
  'environment-trend': 14500,
  'energy-analytics': 14500,
  'alert-events': 14500,
  'scene-linkage': 14500,
  'data-analytics': 14500,
  'timeseries-query': 14500,
  'visualization-catalog': 59500,
  'collection-logs': 14500
}

const isPlatformDataSourceEnabled = (targetParams: RequestConfigType) => {
  return Boolean(targetParams.platformDataSource?.enabled && targetParams.platformDataSource?.sourceCode)
}

const platformDataSourceHttp = (targetParams: RequestConfigType, runtime?: CustomizeHttpRuntime) => {
  const platformDataSource = targetParams.platformDataSource
  if (!platformDataSource?.sourceCode) return

  const projectId = runtime?.projectId || `${fetchRouteParamsLocation() || ''}`
  if (invalidProjectIds.has(projectId)) {
    return Promise.reject(new Error('大屏项目不存在或已被删除'))
  }
  const mode = isPreview() ? 'published' : 'edit'
  if (mode === 'edit' && expiredEditSessionProjectIds.has(projectId)) {
    return Promise.reject(new PlatformDataSourceSessionExpiredError())
  }
  const cacheKey = JSON.stringify({
    projectId,
    sourceCode: platformDataSource.sourceCode,
    mode,
    params: platformDataSource.params || {}
  })
  const cached = platformDataSourceCache.get(cacheKey)
  if (cached && cached.expiresAt > Date.now()) {
    return Promise.resolve(cached.response)
  }

  const pending = platformDataSourcePending.get(cacheKey)
  if (pending) return pending

  // 同一项目内多个组件经常共享数据源，短时间合并请求可避免首屏和轮询阶段重复访问后端。
  const request = axiosInstance({
    url: 'datasources/query',
    method: RequestHttpEnum.POST,
    data: {
      projectId,
      componentId: runtime?.componentId || '',
      sourceCode: platformDataSource.sourceCode,
      mode,
      params: platformDataSource.params || {}
    },
    headers: {
      'Content-Type': ContentTypeEnum.JSON
    }
  }).then(res => {
    if (typeof res?.code === 'number' && res.code !== 200) {
      const message = res.message || '读取平台数据源失败'
      if (mode === 'edit' && res.code === 401) {
        // 编辑会话失效后暂停本页后续轮询，避免每个组件持续向后端发送无效请求。
        expiredEditSessionProjectIds.add(projectId)
        throw new PlatformDataSourceSessionExpiredError()
      }
      if (message.includes('GoView 项目不存在')) {
        invalidProjectIds.add(projectId)
        window.dispatchEvent(new CustomEvent(GOVIEW_PROJECT_INVALID_EVENT, {
          detail: { projectId, message }
        }))
      }
      throw new Error(message)
    }
    const dataset = res?.data && typeof res.data === 'object' && 'dataset' in res.data ? res.data.dataset : res?.data
    return {
      ...res,
      data: dataset
    }
  }).then(res => {
    const cacheDuration = mode === 'published'
      ? platformPreviewCacheDuration[platformDataSource.sourceCode || ''] || 900
      : platformEditCacheDuration[platformDataSource.sourceCode || ''] || 9500
    platformDataSourceCache.set(cacheKey, {
      expiresAt: Date.now() + cacheDuration,
      response: res
    })
    return res
  }).finally(() => {
    platformDataSourcePending.delete(cacheKey)
  })

  platformDataSourcePending.set(cacheKey, request)
  return request
}

/**
 * * 自定义请求
 * @param targetParams 当前组件参数
 * @param globalParams 全局参数
 */
export const customizeHttp = (
  targetParams: RequestConfigType,
  globalParams: RequestGlobalConfigType,
  runtime?: CustomizeHttpRuntime
) => {
  if (!targetParams || !globalParams) {
    return
  }
  if (isPlatformDataSourceEnabled(targetParams)) {
    return platformDataSourceHttp(targetParams, runtime)
  }
  // 全局
  const {
    // 全局请求源地址
    requestOriginUrl,
    // 全局请求内容
    requestParams: globalRequestParams
  } = globalParams

  // 目标组件（优先级 > 全局组件）
  const {
    // 请求地址
    requestUrl,
    // 普通 / sql
    requestContentType,
    // 获取数据的方式
    requestDataType,
    // 请求方式 get/post/del/put/patch
    requestHttpType,
    // 请求体类型 none / form-data / x-www-form-urlencoded / json /xml
    requestParamsBodyType,
    // SQL 请求对象
    requestSQLContent,
    // 请求内容 params / cookie / header / body: 同 requestParamsBodyType
    requestParams: targetRequestParams
  } = targetParams

  // 静态排除
  if (requestDataType === RequestDataTypeEnum.STATIC) return

  if (!requestUrl) {
    return
  }

  // 处理头部
  let headers: RequestParamsObjType = {
    ...globalRequestParams.Header,
    ...targetRequestParams.Header
  }
  headers = translateStr(headers)

  // data 参数
  let data: RequestParamsObjType | FormData | string = {}
  // params 参数
  let params: RequestParamsObjType = { ...targetRequestParams.Params }
  params = translateStr(params)
  // form 类型处理
  let formData: FormData = new FormData()
  // 类型处理

  switch (requestParamsBodyType) {
    case RequestBodyEnum.NONE:
      break

    case RequestBodyEnum.JSON:
      headers['Content-Type'] = ContentTypeEnum.JSON
      //json对象也能使用'javasctipt:'来动态拼接参数
      data = translateStr(targetRequestParams.Body['json'])
      if(typeof data === 'string')  data = JSON.parse(data)
      // json 赋值给 data
      break

    case RequestBodyEnum.XML:
      headers['Content-Type'] = ContentTypeEnum.XML
      // xml 字符串赋值给 data
      data = translateStr(targetRequestParams.Body['xml'])
      break

    case RequestBodyEnum.X_WWW_FORM_URLENCODED: {
      headers['Content-Type'] = ContentTypeEnum.FORM_URLENCODED
      const bodyFormData = targetRequestParams.Body['x-www-form-urlencoded']
      for (const i in bodyFormData) formData.set(i, translateStr(bodyFormData[i]))
      // FormData 赋值给 data
      data = formData
      break
    }

    case RequestBodyEnum.FORM_DATA: {
      headers['Content-Type'] = ContentTypeEnum.FORM_DATA
      const bodyFormUrlencoded = targetRequestParams.Body['form-data']
      for (const i in bodyFormUrlencoded) {
        formData.set(i, translateStr(bodyFormUrlencoded[i]))
      }
      // FormData 赋值给 data
      data = formData
      break
    }
  }

  // sql 处理
  if (requestContentType === RequestContentTypeEnum.SQL) {
    headers['Content-Type'] = ContentTypeEnum.JSON
    data = requestSQLContent
  }

  try {
    const url =  (new Function("return `" + `${requestOriginUrl}${requestUrl}`.trim() + "`"))();
    return axiosInstance({
        url,
        method: requestHttpType,
        data,
        params,
        headers
    })
  } catch (error) {
    console.log(error)
    window['$message'].error('URL地址格式有误！')
  }
}
