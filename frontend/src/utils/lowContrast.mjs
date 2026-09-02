export const LOW_CONTRAST_ATTRIBUTE = 'data-low-contrast'

export function setLowContrastMode(root, enabled) {
  if (!root) return

  if (enabled) root.setAttribute(LOW_CONTRAST_ATTRIBUTE, 'true')
  else root.removeAttribute(LOW_CONTRAST_ATTRIBUTE)
}
