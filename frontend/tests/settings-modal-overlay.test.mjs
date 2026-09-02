import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'

const settingsModalSource = fs.readFileSync(
  new URL('../src/components/SettingsModal.vue', import.meta.url),
  'utf8'
)

const modalRule = settingsModalSource.match(/\.modal\s*\{([\s\S]*?)\n\}/)?.[1]

test('keeps the main window visible outside the settings panel', () => {
  assert.ok(modalRule, 'Settings modal overlay rule should exist')
  assert.match(modalRule, /pointer-events:\s*auto/)
  assert.doesNotMatch(modalRule, /background\s*:/)
  assert.doesNotMatch(modalRule, /backdrop-filter\s*:/)
  assert.doesNotMatch(modalRule, /-webkit-backdrop-filter\s*:/)
})
