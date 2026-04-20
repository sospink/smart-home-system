import { CopyOutlined } from '@ant-design/icons'
import Editor from '@monaco-editor/react'
import { App, Button, Space, Tag, Typography } from 'antd'
import { useMemo } from 'react'

interface CodePreviewProps {
  code?: string | null
  language?: 'json' | 'javascript' | 'typescript' | 'html' | 'css' | 'markdown' | 'shell' | 'plaintext'
  title?: string
  minHeight?: number
  maxHeight?: number
  copyable?: boolean
}

function inferLanguage(code: string) {
  const trimmedCode = code.trim()
  if (!trimmedCode) {
    return 'plaintext'
  }

  if (trimmedCode.startsWith('{') || trimmedCode.startsWith('[')) {
    return 'json'
  }

  if (trimmedCode.startsWith('<')) {
    return 'html'
  }

  if (trimmedCode.includes('curl ') || trimmedCode.includes('POST /api/') || trimmedCode.includes('GET /api/')) {
    return 'shell'
  }

  if (trimmedCode.includes('const ') || trimmedCode.includes('function ') || trimmedCode.includes('=>')) {
    return 'javascript'
  }

  return 'plaintext'
}

function normalizeLanguage(language: string) {
  if (language === 'shell') {
    return 'shell'
  }

  return language
}

// 代码预览组件：统一提供高对比度、只读、可复制的代码展示，并尽量启用语法高亮。
export function CodePreview(props: CodePreviewProps) {
  const {
    code,
    language,
    title = '代码示例',
    minHeight = 180,
    maxHeight = 520,
    copyable = true,
  } = props
  const { message } = App.useApp()

  const displayCode = code?.trim() ? code : '// 暂无代码内容'
  const resolvedLanguage = useMemo(() => normalizeLanguage(language ?? inferLanguage(displayCode)), [displayCode, language])
  const editorHeight = useMemo(() => {
    const lineCount = displayCode.split('\n').length
    const nextHeight = lineCount * 22 + 56
    return Math.min(Math.max(nextHeight, minHeight), maxHeight)
  }, [displayCode, maxHeight, minHeight])

  return (
    <div className="code-preview">
      <div className="code-preview__toolbar">
        <Space size={8} wrap>
          <Typography.Text strong>{title}</Typography.Text>
          <Tag color="processing">{resolvedLanguage}</Tag>
          <Tag>只读预览</Tag>
        </Space>
        {copyable ? (
          <Button
            size="small"
            icon={<CopyOutlined />}
            onClick={() => {
              navigator.clipboard.writeText(displayCode)
              message.success('代码内容已复制')
            }}
          >
            复制代码
          </Button>
        ) : null}
      </div>
      <div className="code-preview__editor">
        <Editor
          height={editorHeight}
          defaultLanguage={resolvedLanguage}
          value={displayCode}
          theme="vs-dark"
          options={{
            readOnly: true,
            domReadOnly: true,
            minimap: { enabled: false },
            lineNumbers: 'on',
            wordWrap: 'on',
            scrollBeyondLastLine: false,
            automaticLayout: true,
            fontSize: 13,
            fontFamily: 'SFMono-Regular, SF Mono, Monaco, Consolas, Liberation Mono, monospace',
            padding: { top: 16, bottom: 16 },
            renderLineHighlight: 'none',
            overviewRulerBorder: false,
            folding: true,
            contextmenu: true,
          }}
        />
      </div>
    </div>
  )
}
