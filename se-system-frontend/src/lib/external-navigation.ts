interface NavigationModal {
  confirm: (config: {
    title: string
    content: string
    okText: string
    cancelText: string
    closable: boolean
    maskClosable: boolean
    onOk: () => void
    onCancel: () => void
  }) => unknown
}

export function openExternalWindow(url = 'about:blank') {
  if (typeof window === 'undefined' || typeof window.open !== 'function') {
    return null
  }

  try {
    const targetWindow = window.open(url, '_blank')
    if (targetWindow) {
      targetWindow.opener = null
    }
    return targetWindow
  } catch {
    return null
  }
}

export function chooseExternalNavigation(modal: NavigationModal, url: string, targetLabel: string) {
  modal.confirm({
    title: `打开${targetLabel}`,
    content: '请选择打开方式。严格弹窗策略下可使用当前页打开，避免操作被浏览器静默拦截。',
    okText: '新标签页打开',
    cancelText: '当前页打开',
    closable: false,
    maskClosable: false,
    onOk: () => {
      if (!openExternalWindow(url)) {
        window.location.assign(url)
      }
    },
    onCancel: () => window.location.assign(url),
  })
}
