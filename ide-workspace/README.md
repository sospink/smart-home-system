# 在线 IDE 示例工作区

本目录用于在线 IDE 示例演示。通过 `/ide/code-editor` 打开在线 IDE 后，默认进入该工作区，可直接查看 HTML、CSS、JavaScript、Vue.js 文件。

## 演示文件

- `index.html`：HTML 页面入口。
- `src/styles.css`：CSS 样式表。
- `src/main.js`：JavaScript 启动脚本。
- `src/App.vue`：Vue.js 单文件组件。
- `src/error-demo.js`：错误提示演示文件，不参与运行入口。

## 使用动作

1. 打开 `index.html`、`src/styles.css`、`src/main.js`、`src/App.vue`，确认语法高亮。
2. 在 `src/main.js` 输入 `document.`，确认代码补全。
3. 在 `src/App.vue` 修改模板或脚本，执行格式化命令确认缩进变化。
4. 打开 `src/error-demo.js`，确认编辑器显示错误提示。
