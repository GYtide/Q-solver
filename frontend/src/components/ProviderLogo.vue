<template>
  <span class="provider-logo-content" :aria-label="alt" role="img">
    <svg v-if="useNeutralLogo" class="neutral-logo" viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <rect x="4" y="4" width="16" height="16" rx="2" stroke="currentColor" stroke-width="1.5" />
    </svg>
    <template v-else-if="logo && logo.trim().startsWith('<svg')">
      <span v-html="logo"></span>
    </template>
    <img v-else-if="logo" :src="logo" :alt="alt" />
  </span>
</template>

<script setup>
import { computed } from 'vue'
import { useSettingsStore } from '../stores/settings'

defineProps({
  logo: { type: String, default: '' },
  alt: { type: String, default: 'Logo' },
})

const settingsStore = useSettingsStore()
const useNeutralLogo = computed(() => settingsStore.tempSettings.lowContrastMode)
</script>

<style scoped>
.provider-logo-content {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.provider-logo-content :deep(svg),
.provider-logo-content img {
  width: 100%;
  height: 100%;
  display: block;
  object-fit: contain;
}

.neutral-logo {
  color: var(--text-secondary);
}
</style>
