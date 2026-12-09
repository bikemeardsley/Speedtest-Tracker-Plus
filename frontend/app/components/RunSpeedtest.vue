<template>
  <UDropdownMenu
    v-if="enabled.length > 1 && !isRunning"
    :items="providerItems"
    :content="{ align: 'end' }"
  >
    <UButton
      color="primary"
      variant="outline"
      class="cursor-pointer"
      :disabled="disabled"
      trailing-icon="i-lucide-chevron-down"
    >
      <UIcon
        class="size-5"
        name="i-ic-round-speed"
      />
      Speedtest
    </UButton>
  </UDropdownMenu>
  <UButton
    v-else
    color="primary"
    variant="outline"
    class="cursor-pointer"
    :disabled="disabled"
    @click="runTest()"
  >
    <UIcon
      v-if="isRunning"
      class="size-5 animate-spin"
      name="i-lucide-loader-circle"
    />
    <UIcon
      v-else
      class="size-5"
      name="i-ic-round-speed"
    />
    Speedtest
  </UButton>
</template>

<script setup lang="ts">
import { run } from '~/client'
import { useSpeedtestCompleted, useSpeedtestStarted } from '~/events/speedtest'

const { emit } = useSpeedtestStarted()
const { on: onCompleted } = useSpeedtestCompleted()
const toast = useToast()
const isRunning = ref(false)

const config = useConfigStore()
const auth = useAuthStore()

const runningID = ref<string>()

const { enabled, providerLabel } = useProviders()
// all providers run one after another on the server, never at once
const providerItems = computed(() => [
  [{ label: 'All providers', icon: 'i-lucide-list-checks', onSelect: () => runTest(ALL_PROVIDERS) }],
  enabled.value.map(name => ({
    label: providerLabel(name),
    onSelect: () => runTest(name)
  }))
])

const disabled = computed(() => {
  if (isRunning.value) {
    return !runningID.value
  }

  if (config.authEnabled()) {
    return !auth.authenticated
  }
  return false
})

const runTest = async (provider?: string) => {
  if (isRunning.value) {
    if (runningID.value) {
      return navigateTo(`/results/${runningID.value}`)
    }
    return
  }

  isRunning.value = true

  try {
    const resp = await run({ body: { provider } })
    if (resp.data) {
      emit({
        id: resp.data.id ?? ''
      })
      runningID.value = resp.data.id
      return
    }

    if (resp.response?.status === 429) {
      toast.add({
        title: 'Too many speedtests',
        description: 'You can run up to three speedtests per minute. Please try again shortly.',
        color: 'warning'
      })
    }

    isRunning.value = false
  } catch {
    isRunning.value = false
  }
}

onCompleted(() => {
  isRunning.value = false
  runningID.value = undefined
})
</script>
