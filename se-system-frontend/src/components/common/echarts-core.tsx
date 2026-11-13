import * as echarts from "echarts/core";
import type { EChartsCoreOption, EChartsType } from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { useEffect, useRef, type CSSProperties } from "react";

echarts.use([CanvasRenderer]);

interface EChartsCoreProps {
  ariaLabel?: string;
  className?: string;
  option: unknown;
  style?: CSSProperties;
}

export { echarts };

export function EChartsCore({ ariaLabel = "数据图表", className, option, style }: EChartsCoreProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<EChartsType | null>(null);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) {
      return undefined;
    }

    const chart = echarts.init(container);
    const resizeObserver = new ResizeObserver(() => chart.resize());
    chartRef.current = chart;
    resizeObserver.observe(container);

    return () => {
      resizeObserver.disconnect();
      chart.dispose();
      chartRef.current = null;
    };
  }, []);

  useEffect(() => {
    chartRef.current?.setOption(option as EChartsCoreOption, {
      lazyUpdate: true,
      notMerge: true,
    });
  }, [option]);

  return (
    <div
      ref={containerRef}
      aria-label={ariaLabel}
      className={className}
      role="img"
      style={{ height: 300, ...style }}
    />
  );
}
