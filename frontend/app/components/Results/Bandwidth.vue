<template>
  <UCard class="w-full">
    <div class="mb-6 flex items-start justify-between gap-4">
      <div>
        <h2 class="text-lg font-semibold">
          Bandwidth
        </h2>
      </div>
      <p
        v-if="goals.length"
        class="text-muted text-sm"
      >
        Dashed: your plan ({{ goals.join(' / ') }} Mbit/s)
      </p>
    </div>

    <UChart
      class="h-64 w-full"
      :definition="definition"
      :ui="{ center: 'pointer-events-none' }"
      :height="256"
      aria-label="Bandwidth over time"
      aria-description="A line graph showing download/upload bandwidth in mbps"
    >
      <template #center>
        <ResultsWeatherOverlay
          v-if="showWeather"
          :data="data"
          :time-domain="timeDomain"
        />
      </template>
      <template #tooltip="{ title, rows, primaryPoint }">
        <p
          v-if="title"
          class="text-muted mb-1 text-xs"
        >
          {{ title }}
        </p>
        <div
          v-for="row in rows"
          :key="row.label"
          class="flex items-center gap-2 text-sm"
        >
          <span
            class="size-2 rounded-full"
            :style="{ backgroundColor: row.color }"
          />
          <span class="text-muted">{{ row.label }}</span>
          <span class="ml-auto font-medium">{{ formatMbitPerSecond(Number(row.value)) }}</span>
        </div>
        <ResultsWeatherTooltip
          :data="data"
          :time="primaryPoint?.xValue"
        />
      </template>
    </UChart>
  </UCard>
</template>

<script setup lang="ts">
import { colorLegend, colorLegendItems, defineChart, lineY, ruleY } from '@tanstack/charts'
import { crosshair } from '@tanstack/charts/crosshair'
import { d3Curve } from '@tanstack/charts/d3/shape'
import { scaleLinear } from '@tanstack/charts/scales/linear'
import { scaleOrdinal } from '@tanstack/charts/scales/ordinal'
import type { ResultsStat } from '~/client'
import { scaleTime } from 'd3-scale'
import { curveMonotoneX } from 'd3-shape'

const props = defineProps<{
  data: ResultsStat[]
  showWeather: boolean
  timeDomain?: readonly [Date, Date]
  splitProviders?: boolean
}>()

const { providerLabel, providerColors } = useProviders()

const seriesName = (provider: string | undefined, direction: 'Download' | 'Upload') => {
  return props.splitProviders ? `${providerLabel(provider)} ${direction.toLowerCase()}` : direction
}

// colour domain for the series present, in a stable order
const series = computed(() => {
  if (!props.splitProviders) {
    return { names: ['Download', 'Upload'], colors: ['#fca503', '#3e95cd'] }
  }
  const providers = [...new Set(props.data.map(s => s.provider ?? 'ookla'))].sort()
  return {
    names: providers.flatMap(p => [seriesName(p, 'Download'), seriesName(p, 'Upload')]),
    colors: providers.flatMap(p => [providerColors(p).download, providerColors(p).upload])
  }
})

// the plan's promised speeds as dashed goal lines; one line when download and upload match
const config = useConfigStore()
const goals = computed(() => {
  const down = config.config?.plan?.download ?? 0
  const up = config.config?.plan?.upload ?? 0
  return [...new Set([down, up].filter(v => v > 0))]
})

const bytesPerSecondToMbitPerSecond = (bytesPerSecond: number) => {
  return (bytesPerSecond * 8) / 1_000_000
}

const chartData = computed(() => {
  return props.data.flatMap((sample) => {
    if (!sample.created_at) {
      return []
    }

    const createdAt = new Date(sample.created_at)

    if (Number.isNaN(createdAt.getTime())) {
      return []
    }

    return [
      {
        created_at: createdAt,
        direction: seriesName(sample.provider, 'Download'),
        megabitsPerSecond: bytesPerSecondToMbitPerSecond(sample.download ?? 0)
      },
      {
        created_at: createdAt,
        direction: seriesName(sample.provider, 'Upload'),
        megabitsPerSecond: bytesPerSecondToMbitPerSecond(sample.upload ?? 0)
      }
    ]
  })
})

const formatMbitPerSecond = (value: number) => {
  return `${new Intl.NumberFormat('en-GB', { maximumFractionDigits: 1 }).format(value)} Mbit/s`
}

const { formatTimestamp } = useDate()

const definition = computed(() => {
  return defineChart({
    margin: props.showWeather ? { top: 60 } : undefined,
    marks: [
      lineY(chartData.value, {
        x: 'created_at',
        y: 'megabitsPerSecond',
        z: 'direction',
        color: 'direction',
        points: false,
        curve: d3Curve(curveMonotoneX),
        strokeWidth: 2
      }),
      ruleY(goals.value, {
        stroke: 'var(--ui-primary)',
        strokeWidth: 1.5,
        strokeDasharray: '6 4',
        strokeOpacity: 0.8
      }),
      crosshair({ x: true, y: false })
    ],
    scales: {
      x: {
        scale: props.timeDomain ? scaleTime().domain(props.timeDomain) : scaleTime,
        axis: {
          label: 'Time',
          ticks: { format: formatTimestamp }
        }
      },
      y: {
        scale: scaleLinear,
        nice: true,
        grid: true,
        axis: {
          label: 'Bandwidth',
          ticks: { format: formatMbitPerSecond }
        }
      }
    },
    color: {
      scale: scaleOrdinal(series.value.names, series.value.colors),
      legend: colorLegend({
        items: colorLegendItems({ justify: 'center', gap: 16 })
      })
    },
    focus: 'group-x',
    maxFocusDistance: Number.POSITIVE_INFINITY
  })
})
</script>
