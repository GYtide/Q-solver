<template>
  <div class="loading-container">
    <div class="loading-text">
      <span class="timer">{{ formattedTime }}</span>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'

const startTime = ref(Date.now())
const currentTime = ref(Date.now())
let timerInterval = null

const formattedTime = computed(() => {
  const diff = currentTime.value - startTime.value
  const seconds = Math.floor(diff / 1000)
  const ms = Math.floor((diff % 1000) / 10)
  return `${seconds}.${ms.toString().padStart(2, '0')}s`
})

onMounted(() => {
  timerInterval = setInterval(() => { currentTime.value = Date.now() }, 30)
})

onUnmounted(() => { if (timerInterval) clearInterval(timerInterval) })
</script>

<style scoped>
.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  width: 100%;
  background: transparent;
  animation: containerFadeIn 0.4s var(--ease-out);
  --thinking-gray-light: rgba(229, 231, 235, 0.62);
}

.loading-text {
  display: flex;
  align-items: center;
}

.timer {
  font-family: var(--font-mono);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--thinking-gray-light);
}

@keyframes containerFadeIn {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
