<template>
  <ResultsRangePicker
    v-model="period"
    v-model:show-weather="showWeather"
    v-model:provider="provider"
  />

  <UCard v-if="!stats">
    <LoadingTable :count="7" />
  </UCard>
  <UCard v-if="!stats">
    <LoadingTable :count="7" />
  </UCard>

  <ResultsSummary
    v-if="stats"
    :data="stats"
  />

  <ResultsPing
    v-if="stats"
    :data="stats"
    :show-weather="showWeather"
    :time-domain="timeDomain"
    :split-providers="splitProviders"
  />
  <ResultsBandwidth
    v-if="stats"
    :data="stats"
    :show-weather="showWeather"
    :time-domain="timeDomain"
    :split-providers="splitProviders"
  />
</template>

<script setup lang="ts">
import { timeseries, type ResultsStat } from '~/client'
import { useRefreshData } from '~/events/speedtest'
import { useLocalStorage } from '@vueuse/core'

const stats = ref<ResultsStat[]>()

const showWeather = useLocalStorage('speedtest-tracker:chart-weather', true)
const period = useLocalStorage<PickerPeriod>('speedtest-tracker:chart-range', '24h')
const provider = useLocalStorage<string>('speedtest-tracker:chart-provider', ALL_PROVIDERS)
// with every provider shown, each gets its own lines rather than one line hopping between them
const splitProviders = computed(() => provider.value === ALL_PROVIDERS)
const fetchedAt = ref(new Date())

const rangeDurations = {
  '24h': 24 * 60 * 60 * 1000,
  '7d': 7 * 24 * 60 * 60 * 1000,
  '30d': 30 * 24 * 60 * 60 * 1000
} as const

const timeDomain = computed(() => {
  const rangeEnd = fetchedAt.value.getTime()
  return [new Date(rangeEnd - rangeDurations[period.value]), new Date(rangeEnd)] as const
})

const refresh = async () => {
  fetchedAt.value = new Date()

  const resp = await timeseries({
    query: {
      period: period.value,
      provider: provider.value === ALL_PROVIDERS ? undefined : provider.value
    }
  })
  stats.value = resp.data
  fetchedAt.value = new Date()
}

onMounted(() => {
  void refresh()
})

watch([period, provider], () => {
  void refresh()
})

const { on: onRefresh } = useRefreshData()
onRefresh(() => {
  void refresh()
})
</script>
