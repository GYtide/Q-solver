export const SETTINGS_SURFACE_MIN_ALPHA = 0.15

export function getSettingsSurfaceAlphas(opacity, isLight) {
  const numericOpacity = Number(opacity)
  const safeOpacity = Number.isFinite(numericOpacity) ? numericOpacity : 0
  const panelOpacity = Math.max(SETTINGS_SURFACE_MIN_ALPHA, Math.min(1, safeOpacity))
  const withMinimum = (factor) => Math.max(SETTINGS_SURFACE_MIN_ALPHA, panelOpacity * factor)

  return {
    popover: panelOpacity,
    elevated: withMinimum(isLight ? 0.96 : 0.92),
    card: withMinimum(isLight ? 0.78 : 0.80),
    cardHover: withMinimum(isLight ? 0.86 : 0.88),
    input: withMinimum(0.72),
  }
}
