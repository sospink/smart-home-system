// 该文件用于现场演示编辑器错误提示能力，不参与应用运行入口。
const roomName = '客厅'

function buildStatusMessage(status) {
  if (status === 'online') {
    return `${roomName}设备在线`
  }

  return `${roomName}设备离线`
}

console.log(buildStatusMessage(deviceStatus))

function brokenFormatterExample() {
  return {
    name: '格式化演示',
    status: '请修复下方语法错误后再格式化',
  }
