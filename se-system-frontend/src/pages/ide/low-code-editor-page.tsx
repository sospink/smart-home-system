import { AmisSubsystemHostPage } from "./amis-subsystem-host-page";

// 合同第25条：低代码开发入口页需保留在 `/ide/editor`，并提供拖拽组件、属性配置与预览口径。
export function LowCodeEditorPage() {
  return <AmisSubsystemHostPage mode="editor" />;
}
