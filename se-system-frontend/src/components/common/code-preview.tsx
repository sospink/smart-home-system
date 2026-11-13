import { CopyOutlined } from '@ant-design/icons'
import Editor from '@monaco-editor/react'
import { App, Button, Space, Tag, Typography } from 'antd'
import { type ReactNode, useId, useMemo } from 'react'

import { copyTextToClipboard } from '../../lib/clipboard'

interface CodePreviewProps {
  code?: string | null
  language?: 'json' | 'javascript' | 'typescript' | 'python' | 'html' | 'css' | 'markdown' | 'shell' | 'plaintext'
  title?: string
  minHeight?: number
  maxHeight?: number
  copyable?: boolean
  theme?: 'dark' | 'light'
  renderMode?: 'editor' | 'static'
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

type StaticTokenType = 'plain' | 'comment' | 'keyword' | 'string' | 'number' | 'function' | 'property' | 'operator'

const PYTHON_KEYWORDS = new Set([
  'False',
  'None',
  'True',
  'and',
  'as',
  'assert',
  'async',
  'await',
  'break',
  'class',
  'continue',
  'def',
  'del',
  'elif',
  'else',
  'except',
  'finally',
  'for',
  'from',
  'global',
  'if',
  'import',
  'in',
  'is',
  'lambda',
  'nonlocal',
  'not',
  'or',
  'pass',
  'raise',
  'return',
  'try',
  'while',
  'with',
  'yield',
])

const JAVASCRIPT_KEYWORDS = new Set([
  'async',
  'await',
  'break',
  'case',
  'catch',
  'class',
  'const',
  'continue',
  'default',
  'else',
  'export',
  'extends',
  'false',
  'finally',
  'for',
  'from',
  'function',
  'if',
  'import',
  'interface',
  'let',
  'new',
  'null',
  'return',
  'throw',
  'true',
  'try',
  'type',
  'undefined',
  'while',
])

function tokenClassName(type: StaticTokenType) {
  return type === 'plain' ? undefined : `code-preview-token code-preview-token--${type}`
}

function pushToken(tokens: ReactNode[], text: string, type: StaticTokenType, key: string) {
  if (!text) {
    return
  }

  tokens.push(
    <span key={key} className={tokenClassName(type)}>
      {text}
    </span>,
  )
}

function highlightPythonLine(line: string, lineIndex: number) {
  const tokens: ReactNode[] = []
  const tokenPattern = /(#.*$)|("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|(\b\d+(?:\.\d+)?\b)|(\b[A-Za-z_]\w*(?=\s*\())|(\b[A-Za-z_]\w*\b)|([=+\-*/%<>!&|:.,()[\]{}]+)/g
  let cursor = 0
  let match: RegExpExecArray | null

  while ((match = tokenPattern.exec(line))) {
    pushToken(tokens, line.slice(cursor, match.index), 'plain', `${lineIndex}-${cursor}-plain`)

    const [value, comment, stringLiteral, numberLiteral, functionName, word, operator] = match
    if (comment) {
      pushToken(tokens, value, 'comment', `${lineIndex}-${match.index}-comment`)
    } else if (stringLiteral) {
      pushToken(tokens, value, 'string', `${lineIndex}-${match.index}-string`)
    } else if (numberLiteral) {
      pushToken(tokens, value, 'number', `${lineIndex}-${match.index}-number`)
    } else if (functionName) {
      pushToken(tokens, value, PYTHON_KEYWORDS.has(value) ? 'keyword' : 'function', `${lineIndex}-${match.index}-function`)
    } else if (word) {
      pushToken(tokens, value, PYTHON_KEYWORDS.has(value) ? 'keyword' : 'plain', `${lineIndex}-${match.index}-word`)
    } else if (operator) {
      pushToken(tokens, value, 'operator', `${lineIndex}-${match.index}-operator`)
    }

    cursor = match.index + value.length
  }

  pushToken(tokens, line.slice(cursor), 'plain', `${lineIndex}-${cursor}-tail`)
  return tokens
}

function highlightJavaScriptLine(line: string, lineIndex: number) {
  const tokens: ReactNode[] = []
  const tokenPattern = /(\/\/.*$)|("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|`(?:\\.|[^`\\])*`)|(\b\d+(?:\.\d+)?\b)|(\b[A-Za-z_$][\w$]*(?=\s*\())|(\b[A-Za-z_$][\w$]*\b)|([=+\-*/%<>!&|?:.,()[\]{}]+)/g
  let cursor = 0
  let match: RegExpExecArray | null

  while ((match = tokenPattern.exec(line))) {
    pushToken(tokens, line.slice(cursor, match.index), 'plain', `${lineIndex}-${cursor}-plain`)

    const [value, comment, stringLiteral, numberLiteral, functionName, word, operator] = match
    if (comment) {
      pushToken(tokens, value, 'comment', `${lineIndex}-${match.index}-comment`)
    } else if (stringLiteral) {
      pushToken(tokens, value, 'string', `${lineIndex}-${match.index}-string`)
    } else if (numberLiteral) {
      pushToken(tokens, value, 'number', `${lineIndex}-${match.index}-number`)
    } else if (functionName) {
      pushToken(tokens, value, JAVASCRIPT_KEYWORDS.has(value) ? 'keyword' : 'function', `${lineIndex}-${match.index}-function`)
    } else if (word) {
      pushToken(tokens, value, JAVASCRIPT_KEYWORDS.has(value) ? 'keyword' : 'plain', `${lineIndex}-${match.index}-word`)
    } else if (operator) {
      pushToken(tokens, value, 'operator', `${lineIndex}-${match.index}-operator`)
    }

    cursor = match.index + value.length
  }

  pushToken(tokens, line.slice(cursor), 'plain', `${lineIndex}-${cursor}-tail`)
  return tokens
}

function highlightJsonLine(line: string, lineIndex: number) {
  const tokens: ReactNode[] = []
  const tokenPattern = /("(?:\\.|[^"\\])*"(?=\s*:))|("(?:\\.|[^"\\])*")|(\b\d+(?:\.\d+)?\b)|(\btrue\b|\bfalse\b|\bnull\b)|([{}[\]:,])/g
  let cursor = 0
  let match: RegExpExecArray | null

  while ((match = tokenPattern.exec(line))) {
    pushToken(tokens, line.slice(cursor, match.index), 'plain', `${lineIndex}-${cursor}-plain`)

    const [value, property, stringLiteral, numberLiteral, keyword, operator] = match
    if (property) {
      pushToken(tokens, value, 'property', `${lineIndex}-${match.index}-property`)
    } else if (stringLiteral) {
      pushToken(tokens, value, 'string', `${lineIndex}-${match.index}-string`)
    } else if (numberLiteral) {
      pushToken(tokens, value, 'number', `${lineIndex}-${match.index}-number`)
    } else if (keyword) {
      pushToken(tokens, value, 'keyword', `${lineIndex}-${match.index}-keyword`)
    } else if (operator) {
      pushToken(tokens, value, 'operator', `${lineIndex}-${match.index}-operator`)
    }

    cursor = match.index + value.length
  }

  pushToken(tokens, line.slice(cursor), 'plain', `${lineIndex}-${cursor}-tail`)
  return tokens
}

function highlightShellLine(line: string, lineIndex: number) {
  const tokens: ReactNode[] = []
  const tokenPattern = /(#.*$)|("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|(\b(?:curl|pnpm|go|cd|GET|POST|PUT|DELETE|Authorization|Bearer)\b)|(--?[A-Za-z][\w-]*)/g
  let cursor = 0
  let match: RegExpExecArray | null

  while ((match = tokenPattern.exec(line))) {
    pushToken(tokens, line.slice(cursor, match.index), 'plain', `${lineIndex}-${cursor}-plain`)

    const [value, comment, stringLiteral, keyword, option] = match
    if (comment) {
      pushToken(tokens, value, 'comment', `${lineIndex}-${match.index}-comment`)
    } else if (stringLiteral) {
      pushToken(tokens, value, 'string', `${lineIndex}-${match.index}-string`)
    } else if (keyword) {
      pushToken(tokens, value, 'keyword', `${lineIndex}-${match.index}-keyword`)
    } else if (option) {
      pushToken(tokens, value, 'property', `${lineIndex}-${match.index}-option`)
    }

    cursor = match.index + value.length
  }

  pushToken(tokens, line.slice(cursor), 'plain', `${lineIndex}-${cursor}-tail`)
  return tokens
}

function highlightStaticCode(code: string, language: string) {
  const lines = code.split('\n')
  return lines.flatMap((line, index) => {
    const highlightedLine =
      language === 'python'
        ? highlightPythonLine(line, index)
        : language === 'javascript' || language === 'typescript'
          ? highlightJavaScriptLine(line, index)
          : language === 'json'
            ? highlightJsonLine(line, index)
            : language === 'shell'
              ? highlightShellLine(line, index)
              : [line]

    return index === lines.length - 1 ? highlightedLine : [...highlightedLine, '\n']
  })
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
    theme = 'dark',
    renderMode = 'editor',
  } = props
  const { message } = App.useApp()
  const editorId = useId().replace(/:/g, '')

  const displayCode = code?.trim() ? code : '// 暂无代码内容'
  const resolvedLanguage = useMemo(() => normalizeLanguage(language ?? inferLanguage(displayCode)), [displayCode, language])
  const editorHeight = useMemo(() => {
    const lineCount = displayCode.split('\n').length
    const nextHeight = lineCount * 22 + 56
    return Math.min(Math.max(nextHeight, minHeight), maxHeight)
  }, [displayCode, maxHeight, minHeight])
  const highlightedStaticCode = useMemo(
    () => highlightStaticCode(displayCode, resolvedLanguage),
    [displayCode, resolvedLanguage],
  )

  return (
    <div className={`code-preview code-preview--${theme}`}>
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
              void copyTextToClipboard(displayCode).then((copied) => {
                if (copied) {
                  message.success('代码内容已复制')
                  return
                }

                message.error('代码复制失败，请手动选择内容')
              })
            }}
          >
            复制代码
          </Button>
        ) : null}
      </div>
      <div className="code-preview__editor">
        {renderMode === 'static' ? (
          <pre className="code-preview__static-code" style={{ minHeight, maxHeight }}>
            <code>{highlightedStaticCode}</code>
          </pre>
        ) : (
          <Editor
            path={`code-preview-${editorId}-${resolvedLanguage}`}
            height={editorHeight}
            language={resolvedLanguage}
            value={displayCode}
            theme={theme === 'light' ? 'light' : 'vs-dark'}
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
        )}
      </div>
    </div>
  )
}
