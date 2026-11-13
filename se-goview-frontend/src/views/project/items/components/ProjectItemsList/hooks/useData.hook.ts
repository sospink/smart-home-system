import { ref, reactive } from 'vue'
import { goDialog, httpErrorHandle } from '@/utils'
import { DialogEnum } from '@/enums/pluginEnum'
import { projectListApi, deleteProjectApi, changeProjectReleaseApi } from '@/api/path'
import { Chartype, ChartList } from '../../../index.d'
import { ResultEnum } from '@/enums/httpEnum'

// 数据初始化
export const useDataListInit = () => {
  const loading = ref(true)
  const errorMessage = ref('')

  const paginat = reactive({
    // 当前页数
    page: 1,
    // 每页值
    limit: 12,
    // 总数
    count: 0
  })

  const list = ref<ChartList>([])

  // 数据请求
  const fetchList = async () => {
    loading.value = true
    errorMessage.value = ''
    try {
      const res = await projectListApi({
        page: paginat.page,
        limit: paginat.limit
      })
      if (!res || !res.data) {
        errorMessage.value = '项目列表加载失败，请稍后重试'
        return
      }

      const projectList = Array.isArray((res.data as any).list) ? (res.data as any).list : res.data
      const total = (res.data as any).total ?? (res as any).count ?? 0
      paginat.count = total
      list.value = projectList.map(e => {
        const { id, projectName, state, createTime, indexImage, createUserId } = e
        return {
          id,
          title: projectName,
          createId: createUserId,
          time: createTime,
          image: indexImage,
          release: state !== -1
        }
      })
    } finally {
      loading.value = false
    }
  }

  // 修改页数
  const changePage = (_page: number) => {
    paginat.page = _page
    void fetchList()
  }

  // 修改大小
  const changeSize = (_size: number) => {
    paginat.limit = _size
    paginat.page = 1
    void fetchList()
  }

  // 删除处理
  const deleteHandle = (cardData: Chartype) => {
    goDialog({
      type: DialogEnum.DELETE,
      promise: true,
      onPositiveCallback: () =>
        new Promise(res => {
          res(
            deleteProjectApi({
              ids: cardData.id
            })
          )
        }),
      promiseResCallback: (res: any) => {
        if (res.code === ResultEnum.SUCCESS) {
          window['$message'].success(window['$t']('global.r_delete_success'))
          if (list.value.length === 1 && paginat.page > 1) {
            paginat.page -= 1
          }
          void fetchList()
          return
        }
        httpErrorHandle()
      }
    })
  }

  // 发布处理
  const releaseHandle = async (cardData: Chartype) => {
    const { id, release } = cardData
    const res = await changeProjectReleaseApi({
      id: id,
      // [-1未发布, 1发布]
      state: !release ? 1 : -1
    })
    if (res && res.code === ResultEnum.SUCCESS) {
      list.value = []
      void fetchList()
      // 发布 -> 未发布
      if (release) {
        window['$message'].success(window['$t']('global.r_unpublish_success'))
        return
      }
      // 未发布 -> 发布
      window['$message'].success(window['$t']('global.r_publish_success'))
      return
    }
    httpErrorHandle()
  }

  // 立即请求
  void fetchList()

  return {
    loading,
    errorMessage,
    paginat,
    list,
    fetchList,
    releaseHandle,
    changeSize,
    changePage,
    deleteHandle
  }
}
