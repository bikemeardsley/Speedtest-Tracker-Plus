const labels: Record<string, string> = {
  ookla: 'Ookla',
  cloudflare: 'Cloudflare',
  librespeed: 'LibreSpeed',
  iperf3: 'iperf3'
}

// One hue per provider, download darker than upload; ookla keeps the original chart colours
const colors: Record<string, { download: string, upload: string, ping: string }> = {
  ookla: { download: '#fca503', upload: '#3e95cd', ping: '#fca503' },
  cloudflare: { download: '#e11d48', upload: '#fb7185', ping: '#e11d48' },
  librespeed: { download: '#16a34a', upload: '#86efac', ping: '#16a34a' },
  iperf3: { download: '#7c3aed', upload: '#c4b5fd', ping: '#7c3aed' }
}
const fallback = { download: '#6b7280', upload: '#9ca3af', ping: '#6b7280' }

export const ALL_PROVIDERS = 'all'

export const useProviders = () => {
  const config = useConfigStore()

  const enabled = computed(() => config.config?.providers?.map(p => p.name ?? '').filter(Boolean) ?? ['ookla'])

  const providerLabel = (name?: string) => labels[name ?? 'ookla'] ?? name ?? 'Ookla'
  const providerColors = (name?: string) => colors[name ?? 'ookla'] ?? fallback

  return { enabled, providerLabel, providerColors }
}
