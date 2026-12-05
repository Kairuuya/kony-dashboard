import * as echarts from 'echarts'
import { useEffect, useRef } from 'react'

interface EChartsBoxProps {
  option: echarts.EChartsCoreOption
  height?: number
  onDataClick?: (name: string) => void
  onChartClick?: (params: {
    name?: unknown
    seriesName?: unknown
    data?: unknown
  }) => void
}

export function EChartsBox({
  option,
  height = 280,
  onDataClick,
  onChartClick,
}: EChartsBoxProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const chartRef = useRef<echarts.ECharts | null>(null)
  const clickHandlerRef = useRef(onDataClick)
  const chartClickHandlerRef = useRef(onChartClick)

  useEffect(() => {
    clickHandlerRef.current = onDataClick
  }, [onDataClick])

  useEffect(() => {
    chartClickHandlerRef.current = onChartClick
  }, [onChartClick])

  useEffect(() => {
    const el = containerRef.current
    if (!el) {
      return
    }
    const instance = echarts.init(el)
    chartRef.current = instance

    instance.on(
      'click',
      (params: { name?: unknown; seriesName?: unknown; data?: unknown }) => {
        if (chartClickHandlerRef.current) {
          chartClickHandlerRef.current(params)
        }
        if (typeof params.name === 'string' && clickHandlerRef.current) {
          clickHandlerRef.current(params.name)
        }
      },
    )

    const observer = new ResizeObserver(() => {
      instance.resize()
    })
    observer.observe(el)

    return () => {
      observer.disconnect()
      instance.dispose()
      chartRef.current = null
    }
  }, [])

  useEffect(() => {
    chartRef.current?.setOption(option, true)
  }, [option])

  return (
    <div
      ref={containerRef}
      style={{ height }}
      className={[
        'w-full min-w-0 overflow-hidden',
        onDataClick || onChartClick ? 'cursor-pointer' : '',
      ].join(' ')}
    />
  )
}
