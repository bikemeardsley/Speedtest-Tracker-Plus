<template>
  <UCard>
    <template #header>
      <h2 class="text-lg font-semibold">
        Internet plan
      </h2>
      <p class="text-muted text-sm">
        The speeds your plan promises. The averages table shows each provider as a percentage of them, and the bandwidth chart draws them as goal lines. Set 0 to leave one out.
      </p>
    </template>

    <form
      class="flex flex-wrap items-end gap-4"
      @submit.prevent="save"
    >
      <UFormField label="Download (Mbit/s)">
        <UInputNumber
          v-model="download"
          :min="0"
          :step="10"
          class="w-40"
        />
      </UFormField>
      <UFormField label="Upload (Mbit/s)">
        <UInputNumber
          v-model="upload"
          :min="0"
          :step="10"
          class="w-40"
        />
      </UFormField>
      <UButton
        type="submit"
        label="Save"
        icon="i-lucide-save"
        :loading="saving"
      />
    </form>
  </UCard>
</template>

<script setup lang="ts">
import { setPlan } from '~/client'
import { useRefreshData } from '~/events/speedtest'

const config = useConfigStore()
const toast = useToast()
const { emit: refresh } = useRefreshData()

const download = ref(config.config?.plan?.download ?? 0)
const upload = ref(config.config?.plan?.upload ?? 0)
const saving = ref(false)

watch(() => config.config?.plan, (plan) => {
  download.value = plan?.download ?? 0
  upload.value = plan?.upload ?? 0
})

const save = async () => {
  saving.value = true
  try {
    const resp = await setPlan({ body: { download: download.value ?? 0, upload: upload.value ?? 0 } })
    if (resp.error) {
      toast.add({ title: 'Plan not saved', color: 'error' })
      return
    }
    await config.load()
    refresh()
    toast.add({ title: 'Plan saved', color: 'success' })
  } finally {
    saving.value = false
  }
}
</script>
