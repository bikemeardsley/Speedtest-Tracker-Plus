<template>
  <UCard>
    <div class="flex items-center justify-between gap-4">
      <div>
        <h2 class="text-lg font-semibold">
          Stats
        </h2>
      </div>

      <div class="flex gap-2">
        <USelect
          v-if="providerItems.length > 2"
          v-model="provider"
          :items="providerItems"
          aria-label="Chart provider"
          class="w-36"
        />
        <ResultsGraphSettings v-model="showWeather" />
        <USelect
          v-model="range"
          :items="ranges"
          aria-label="Chart time range"
          class="w-28"
        />
      </div>
    </div>
  </UCard>
</template>

<script setup lang="ts">
const range = defineModel<PickerPeriod>({ required: true })
const showWeather = defineModel<boolean>('showWeather', { required: true })
const provider = defineModel<string>('provider', { required: true })

const { enabled, providerLabel } = useProviders()
const providerItems = computed(() => [
  { label: 'All providers', value: ALL_PROVIDERS },
  ...enabled.value.map(name => ({ label: providerLabel(name), value: name }))
])

const ranges = [
  { label: '24 hours', value: '24h' },
  { label: '7 days', value: '7d' },
  { label: '30 days', value: '30d' }
]
</script>
