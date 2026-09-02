import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'

const providerLogoSource = fs.readFileSync(
  new URL('../src/components/ProviderLogo.vue', import.meta.url),
  'utf8'
)

test('uses one neutral outline logo for provider UI in low contrast mode', () => {
  assert.match(providerLogoSource, /tempSettings\.lowContrastMode/)
  assert.match(providerLogoSource, /<rect[^>]+stroke="currentColor"/)
  assert.match(providerLogoSource, /v-else-if="logo"/)
})
