<template>
  <UCard v-if="rows.length">
    <div class="mb-4 flex items-baseline justify-between gap-4">
      <h2 class="text-lg font-semibold">
        Averages by provider
      </h2>
      <p
        v-if="plan.download || plan.upload"
        class="text-muted text-sm"
      >
        Plan: {{ formatMbit(plan.download) }} down / {{ formatMbit(plan.upload) }} up
      </p>
    </div>

    <UTable
      :data="rows"
      :columns="columns"
      class="w-full"
    />
  </UCard>
</template>

<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type { ResultsStat } from '~/client'

const props = defineProps<{
  data: ResultsStat[]
}>()

const { providerLabel, providerColors } = useProviders()
const config = useConfigStore()
const plan = computed(() => ({
  download: config.config?.plan?.download ?? 0,
  upload: config.config?.plan?.upload ?? 0
}))

type Row = {
  provider: string
  tests: number
  download: number
  upload: number
  ping: number
  worstDownload: number
}

const toMbit = (bytesPerSecond: number) => (bytesPerSecond * 8) / 1_000_000
const mean = (values: number[]) => values.reduce((a, b) => a + b, 0) / values.length

// failed tests carry no numbers and are left out rather than counted as zero
const rows = computed<Row[]>(() => {
  const byProvider = new Map<string, ResultsStat[]>()
  for (const s of props.data) {
    if (s.download == null || s.upload == null) {
      continue
    }
    const key = s.provider ?? 'ookla'
    byProvider.set(key, [...(byProvider.get(key) ?? []), s])
  }

  return [...byProvider.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([provider, samples]) => ({
      provider,
      tests: samples.length,
      download: mean(samples.map(s => toMbit(s.download ?? 0))),
      upload: mean(samples.map(s => toMbit(s.upload ?? 0))),
      ping: mean(samples.map(s => s.ping ?? 0)),
      worstDownload: Math.min(...samples.map(s => toMbit(s.download ?? 0)))
    }))
})

const formatMbit = (value: number) => `${new Intl.NumberFormat('en-GB', { maximumFractionDigits: 0 }).format(value)} Mbit/s`

const ofPlan = (value: number, planned: number) => {
  if (!planned) {
    return ''
  }
  return ` (${Math.round((value / planned) * 100)}%)`
}

const columns: TableColumn<Row>[] = [
  {
    accessorKey: 'provider',
    header: 'Provider',
    cell: ({ row }) => h('span', { class: 'flex items-center gap-2' }, [
      h('span', {
        class: 'size-2 rounded-full',
        style: { backgroundColor: providerColors(row.original.provider).download }
      }),
      providerLabel(row.original.provider)
    ])
  },
  {
    accessorKey: 'download',
    header: 'Avg download',
    cell: ({ row }) => formatMbit(row.original.download) + ofPlan(row.original.download, plan.value.download)
  },
  {
    accessorKey: 'upload',
    header: 'Avg upload',
    cell: ({ row }) => formatMbit(row.original.upload) + ofPlan(row.original.upload, plan.value.upload)
  },
  {
    accessorKey: 'ping',
    header: 'Avg ping',
    cell: ({ row }) => `${row.original.ping.toFixed(1)} ms`
  },
  {
    accessorKey: 'worstDownload',
    header: 'Slowest download',
    cell: ({ row }) => formatMbit(row.original.worstDownload)
  },
  {
    accessorKey: 'tests',
    header: 'Tests'
  }
]
</script>
