export type ProjectItem = {
  /**
   * 项目 id
   */
  id: string
  /**
   * 项目名称
   */
  projectName: string
  /**
   * 项目状态:\
   * -1: 未发布\
   * 1: 已发布
   */
  state: number
  /**
   * 创建时间
   */
  createTime: string
  /**
   * 预览图片url
   */
  indexImage: string
  /**
   * 创建者 id
   */
  createUserId: string
  /**
   * 项目备注
   */
  remarks: string
  /**
   * 是否已经保存画布内容
   */
  hasContent: boolean
}

export interface ProjectListResult {
  list: ProjectItem[]
  total: number
}

export interface ProjectDetail extends ProjectItem {
  /**
   * 项目参数
   */
   content: string
}
