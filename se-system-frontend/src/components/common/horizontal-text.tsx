import { Tooltip, Typography } from "antd";

interface HorizontalTextProps {
  value?: string | number | null;
  maxWidth?: number | string;
  strong?: boolean;
  copyable?: boolean;
  type?: "secondary" | "success" | "warning" | "danger";
}

// 横向文本组件：统一约束表格、描述区和操作区的长文本展示，避免字符被挤成竖排。
export function HorizontalText(props: HorizontalTextProps) {
  const {
    value,
    maxWidth = "100%",
    strong = false,
    copyable = false,
    type,
  } = props;

  const displayValue =
    value === undefined || value === null || value === "" ? "-" : String(value);

  return (
    <Tooltip title={displayValue}>
      <Typography.Text
        strong={strong}
        type={type}
        copyable={copyable}
        className="horizontal-text"
        style={{ maxWidth }}
      >
        {displayValue}
      </Typography.Text>
    </Tooltip>
  );
}
