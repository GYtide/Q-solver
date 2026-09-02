import test from 'node:test'
import assert from 'node:assert/strict'

import { getSettingsSurfaceAlphas } from '../src/utils/transparency.mjs'

function assertClose(actual, expected, message) {
  assert.ok(Math.abs(actual - expected) < 1e-12, message)
}

test('keeps the settings panel readable at full window transparency', () => {
  const alphas = getSettingsSurfaceAlphas(0, false)

  assert.deepEqual(alphas, {
    popover: 0.15,
    elevated: 0.15,
    card: 0.15,
    cardHover: 0.15,
    input: 0.15,
  })
})

test('preserves light-theme surface layering at the current window opacity', () => {
  const alphas = getSettingsSurfaceAlphas(0.5, true)

  assert.deepEqual(alphas, {
    popover: 0.5,
    elevated: 0.48,
    card: 0.39,
    cardHover: 0.43,
    input: 0.36,
  })
})

test('clamps opacity values to the supported range', () => {
  assert.equal(getSettingsSurfaceAlphas(-1, false).popover, 0.15)
  assert.equal(getSettingsSurfaceAlphas(2, false).popover, 1)
  assert.equal(getSettingsSurfaceAlphas(Number.NaN, false).popover, 0.15)
})
