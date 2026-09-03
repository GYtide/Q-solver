import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'

import { LOW_CONTRAST_ATTRIBUTE, setLowContrastMode } from '../src/utils/lowContrast.mjs'

const settingsModalSource = fs.readFileSync(
  new URL('../src/components/SettingsModal.vue', import.meta.url),
  'utf8'
)
const designTokensSource = fs.readFileSync(
  new URL('../src/styles/design-tokens.css', import.meta.url),
  'utf8'
)
const globalStylesSource = fs.readFileSync(
  new URL('../src/styles/global.css', import.meta.url),
  'utf8'
)
const domainSelectorSource = fs.readFileSync(
  new URL('../src/components/DomainSelector.vue', import.meta.url),
  'utf8'
)
const settingsStoreSource = fs.readFileSync(
  new URL('../src/stores/settings.js', import.meta.url),
  'utf8'
)

function createRootStub() {
  const attributes = new Map()
  return {
    attributes,
    setAttribute(name, value) {
      attributes.set(name, value)
    },
    removeAttribute(name) {
      attributes.delete(name)
    },
  }
}

test('enables low contrast mode through a document root attribute', () => {
  const root = createRootStub()

  setLowContrastMode(root, true)

  assert.equal(root.attributes.get(LOW_CONTRAST_ATTRIBUTE), 'true')
})

test('removes low contrast mode from the document root when disabled', () => {
  const root = createRootStub()
  root.setAttribute(LOW_CONTRAST_ATTRIBUTE, 'true')

  setLowContrastMode(root, false)

  assert.equal(root.attributes.has(LOW_CONTRAST_ATTRIBUTE), false)
})

test('passes the document root whenever settings apply low contrast mode', () => {
  const calls = [...settingsStoreSource.matchAll(/setLowContrastMode\(([^)]*)\)/g)]
    .map((match) => match[1].replace(/\s+/g, ' ').trim())

  assert.ok(calls.length >= 3, 'Settings store should apply low contrast mode at each lifecycle boundary')
  assert.ok(
    calls.every((args) => args.startsWith('document.documentElement,')),
    `Every low contrast call must receive the document root: ${calls.join('; ')}`
  )
})

test('places the low contrast setting below the transparency control', () => {
  const opacityIndex = settingsModalSource.indexOf('id="opacity-slider"')
  const lowContrastIndex = settingsModalSource.indexOf('id="low-contrast-mode"')

  assert.ok(opacityIndex >= 0, 'Transparency control should exist')
  assert.ok(lowContrastIndex > opacityIndex, 'Low contrast setting should follow transparency')
  assert.match(settingsModalSource, /v-model="settingsStore\.tempSettings\.lowContrastMode"/)
  assert.match(settingsModalSource, /低对比度模式/)
  assert.match(settingsModalSource, /仅影响应用界面颜色，不影响截图和图片内容/)
})

test('provides neutral low contrast palettes for UI and syntax colors', () => {
  assert.match(designTokensSource, /\[data-theme="dark"\]\[data-low-contrast="true"\]/)
  assert.match(designTokensSource, /\[data-theme="light"\]\[data-low-contrast="true"\]/)

  const tokenNames = [
    '--accent', '--accent-hover', '--accent-secondary', '--scene-solve', '--scene-live',
    '--color-success', '--color-warning', '--color-error', '--color-info', '--color-purple',
    '--hljs-keyword', '--hljs-string', '--hljs-number', '--hljs-function', '--hljs-type',
    '--hljs-variable', '--hljs-operator', '--hljs-meta', '--hljs-params',
  ]

  for (const tokenName of tokenNames) {
    const values = [...designTokensSource.matchAll(new RegExp(`${tokenName}:\\s*(#[0-9a-fA-F]{6})`, 'g'))]
      .map((match) => match[1])
    assert.ok(values.length >= 3, `${tokenName} should include dark, light, and low contrast values`)
    for (const value of values.slice(-2)) {
      assert.equal(value.slice(1, 3), value.slice(3, 5), `${tokenName} red/green channels should match`)
      assert.equal(value.slice(3, 5), value.slice(5, 7), `${tokenName} green/blue channels should match`)
    }
  }

  assert.match(globalStylesSource, /--hljs-deletion-bg/)
  assert.match(globalStylesSource, /--hljs-addition-bg/)
  assert.doesNotMatch(globalStylesSource, /filter:\s*grayscale/)
})

test('replaces role and scene emoji icons with one neutral outline square', () => {
  assert.match(domainSelectorSource, /\[data-low-contrast="true"\][\s\S]*\.item-icon/)
  assert.match(domainSelectorSource, /\.item-icon::before/)
  assert.match(domainSelectorSource, /font-size:\s*0/)
  assert.match(domainSelectorSource, /border:\s*1px\s+solid\s+currentColor/)
})

test('uses visibly muted grayscale text values in both themes', () => {
  assert.match(designTokensSource, /--text-primary:\s*#c8c8c8/)
  assert.match(designTokensSource, /--text-secondary:\s*#9e9e9e/)
  assert.match(designTokensSource, /--text-muted:\s*#777777/)
  assert.match(designTokensSource, /--text-primary:\s*#4a4a4a/)
  assert.match(designTokensSource, /--text-secondary:\s*#666666/)
  assert.match(designTokensSource, /--text-muted:\s*#888888/)
})

function getCssRule(selector) {
  const escapedSelector = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const match = globalStylesSource.match(new RegExp(`${escapedSelector}\\s*\\{([^}]*)\\}`))
  assert.ok(match, `Expected CSS rule for ${selector}`)
  return match[1]
}

test('keeps markdown code blocks transparent while preserving their borders', () => {
  for (const selector of [
    '.md-body pre',
    '.md-body .code-block-container',
    '.md-body .code-block-header',
  ]) {
    const rule = getCssRule(selector)
    assert.match(rule, /background:\s*transparent;/, `${selector} should not paint a background`)
    assert.match(rule, /border(?:-[^:]+)?:\s*1px\s+solid\s+var\(--code-border\)/, `${selector} should retain its border`)
  }
})
