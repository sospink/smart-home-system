import {
  ProCard,
  ProForm,
  ProFormSelect,
  ProFormSwitch,
  ProFormText,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Alert, App, Descriptions, Empty, List, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'

import {
  getRequestErrorDescription,
  getRequestErrorMessage,
} from '../../lib/request'
import { generateTemplateScaffold, getTemplateDetail, listTemplateScaffoldOptions } from '../../services/templates'

export function TemplateScaffoldPage() {
  const { message } = App.useApp()
  const optionsQuery = useQuery({
    queryKey: ['template-scaffold-options'],
    queryFn: listTemplateScaffoldOptions,
  })

  const initialTemplateCode = optionsQuery.data?.items[0]?.code
  const [selectedTemplateCode, setSelectedTemplateCode] = useState<string>('')
  const effectiveTemplateCode = selectedTemplateCode || initialTemplateCode || ''

  const detailQuery = useQuery({
    queryKey: ['template-scaffold-detail', effectiveTemplateCode],
    queryFn: () => getTemplateDetail(effectiveTemplateCode),
    enabled: Boolean(effectiveTemplateCode),
  })

  const activeTemplate = useMemo(() => detailQuery.data, [detailQuery.data])

  const generateMutation = useMutation({
    mutationFn: generateTemplateScaffold,
    onSuccess: (response) => {
      const contentDisposition = response.headers['content-disposition'] as string | undefined
      const matched = contentDisposition?.match(/filename="(.+)"/)?.[1]
      const fileName = matched || 'template-scaffold.zip'
      const blobUrl = window.URL.createObjectURL(response.data)
      const link = document.createElement('a')
      link.href = blobUrl
      link.download = fileName
      link.click()
      window.URL.revokeObjectURL(blobUrl)
      message.success('模板脚手架导出成功')
    },
    onError: (error) =>
      message.error(getRequestErrorMessage(error, '模板脚手架导出失败，请检查导出参数')),
  })

  if (!optionsQuery.isLoading && !optionsQuery.isError && !optionsQuery.data?.items.length) {
    return <Empty description="当前没有可导出的模板脚手架" />
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      {optionsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="脚手架模板加载失败"
          description={getRequestErrorDescription(
            optionsQuery.error,
            '当前无法获取脚手架模板列表，请稍后刷新重试。',
          )}
        />
      ) : null}

      {effectiveTemplateCode && detailQuery.isError ? (
        <Alert
          showIcon
          type="warning"
          message="脚手架内容预览加载失败"
          description={getRequestErrorDescription(
            detailQuery.error,
            '当前无法获取模板脚手架预览内容，请稍后重试。',
          )}
        />
      ) : null}

      <div className="table-summary">
        <StatisticCard statistic={{ title: '模板数量', value: optionsQuery.data?.total ?? 0, suffix: '个' }} />
        <StatisticCard statistic={{ title: '导出格式', value: 'ZIP' }} />
        <StatisticCard statistic={{ title: '脚手架范围', value: '页面 / 配置 / 组件目录' }} />
        <StatisticCard statistic={{ title: '脚手架能力', value: activeTemplate ? activeTemplate.scaffold_files.length : 0, suffix: '项' }} />
      </div>

      <ProCard title="脚手架工具说明">
        当前页面可基于模板导出项目结构、默认页面配置与演示数据，用于快速生成新项目骨架。
      </ProCard>

      <div className="template-detail-grid">
        <ProCard title="导出配置">
          <ProForm
            submitter={{ searchConfig: { submitText: '生成脚手架压缩包' } }}
            initialValues={{
              template_code: initialTemplateCode,
              target_type: optionsQuery.data?.items[0]?.target_types[0] ?? 'Web',
              package_manager: 'pnpm',
              include_readme: true,
              include_mock_data: true,
            }}
            onValuesChange={(values: { template_code?: string }) => {
              if (values.template_code) {
                setSelectedTemplateCode(values.template_code)
              }
            }}
            onFinish={async (values) => {
              await generateMutation.mutateAsync({
                template_code: values.template_code,
                project_name: values.project_name,
                project_code: values.project_code,
                target_type: values.target_type,
                package_manager: values.package_manager,
                include_readme: values.include_readme,
                include_mock_data: values.include_mock_data,
              })
              return true
            }}
          >
            <ProFormSelect
              name="template_code"
              label="模板"
              options={(optionsQuery.data?.items ?? []).map((item) => ({
                label: `${item.name}（${item.category}）`,
                value: item.code,
              }))}
            />
            <ProFormText name="project_name" label="项目名称" rules={[{ required: true }]} />
            <ProFormText name="project_code" label="项目编码" rules={[{ required: true }]} />
            <ProFormSelect
              name="target_type"
              label="目标端"
              options={[
                { label: 'Web', value: 'Web' },
                { label: 'H5', value: 'H5' },
              ]}
            />
            <ProFormSelect
              name="package_manager"
              label="包管理器"
              options={[
                { label: 'pnpm', value: 'pnpm' },
                { label: 'npm', value: 'npm' },
                { label: 'yarn', value: 'yarn' },
              ]}
            />
            <ProFormSwitch name="include_readme" label="包含 README" />
            <ProFormSwitch name="include_mock_data" label="包含演示数据" />
          </ProForm>
        </ProCard>

        <ProCard title="模板预览">
          {activeTemplate ? (
            <Space direction="vertical" size={16} style={{ width: '100%' }}>
              <Descriptions
                bordered
                size="small"
                column={1}
                items={[
                  { key: 'name', label: '模板名称', children: activeTemplate.name },
                  { key: 'category', label: '模板分类', children: activeTemplate.category },
                  { key: 'version', label: '默认版本', children: activeTemplate.default_version },
                  { key: 'targets', label: '适配端', children: activeTemplate.target_types.join(' / ') },
                ]}
              />
              <Space wrap>
                {activeTemplate.tags.map((tag) => (
                  <Tag key={tag}>{tag}</Tag>
                ))}
              </Space>
              <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                {activeTemplate.summary}
              </Typography.Paragraph>
            </Space>
          ) : (
            <Empty description="请选择模板后查看脚手架预览" />
          )}
        </ProCard>
      </div>

      <div className="template-detail-grid">
        <ProCard title="目录预览">
          <List
            dataSource={activeTemplate?.scaffold_files ?? []}
            locale={{ emptyText: detailQuery.isLoading ? '脚手架目录加载中' : '当前模板暂无目录预览' }}
            renderItem={(item) => (
              <List.Item>
                <Descriptions column={1} size="small" colon={false}>
                  <Descriptions.Item label="文件路径">{item.path}</Descriptions.Item>
                  <Descriptions.Item label="说明">{item.description}</Descriptions.Item>
                </Descriptions>
              </List.Item>
            )}
          />
        </ProCard>

        <ProCard title="使用建议">
          <List
            dataSource={activeTemplate?.usage_guide ?? []}
            locale={{ emptyText: detailQuery.isLoading ? '使用建议加载中' : '当前模板暂无使用建议' }}
            renderItem={(item) => <List.Item>{item}</List.Item>}
          />
        </ProCard>
      </div>
    </Space>
  )
}
