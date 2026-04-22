import { AmisSubsystemHostPage } from "./amis-subsystem-host-page";

// 合同第28条：页面修改后需提供独立实时预览入口，并保持与项目绑定的页面内容一致。
export function PreviewPage() {
  return <AmisSubsystemHostPage mode="preview" />;
}
