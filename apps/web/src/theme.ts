// 配色：午夜紫底 + 可切换主色。主色由用户选，其余色阶自动推导。
import type { GlobalThemeOverrides } from 'naive-ui'

export const surface = {
  base: '#100D19',
  panel: '#171224',
  elevated: '#1F1830',
  border: '#2A2340',
  text: '#E9E4F5',
  muted: '#928AA8',
  ok: '#35C98A',
  warn: '#F0B429',
  danger: '#F2545B'
}

export const presets = [
  { key: 'aurora', label: '极光紫', color: '#A78BFA' },
  { key: 'amber', label: '琥珀', color: '#E8A33D' },
  { key: 'teal', label: '青碧', color: '#2DD4BF' },
  { key: 'azure', label: '星河蓝', color: '#60A5FA' },
  { key: 'rose', label: '玫红', color: '#F472B6' }
] as const

export const defaultPrimary = presets[0].color

function hexToRgb(hex: string) {
  const v = hex.replace('#', '')
  const n = parseInt(v.length === 3 ? v.split('').map((c) => c + c).join('') : v, 16)
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255 }
}

function rgbToHex(r: number, g: number, b: number) {
  const f = (x: number) => Math.max(0, Math.min(255, Math.round(x))).toString(16).padStart(2, '0')
  return `#${f(r)}${f(g)}${f(b)}`
}

/** 往白或黑的方向调一点，用来生成 hover / pressed。 */
export function shift(hex: string, ratio: number) {
  const { r, g, b } = hexToRgb(hex)
  const target = ratio > 0 ? 255 : 0
  const t = Math.abs(ratio)
  return rgbToHex(r + (target - r) * t, g + (target - g) * t, b + (target - b) * t)
}

export function themeOverrides(primary: string): GlobalThemeOverrides {
  return {
    common: {
      primaryColor: primary,
      primaryColorHover: shift(primary, 0.18),
      primaryColorPressed: shift(primary, -0.18),
      primaryColorSuppl: shift(primary, 0.1),
      bodyColor: surface.base,
      cardColor: surface.panel,
      modalColor: surface.elevated,
      popoverColor: surface.elevated,
      tableColor: surface.panel,
      inputColor: surface.base,
      borderColor: surface.border,
      dividerColor: surface.border,
      textColorBase: surface.text,
      textColor1: surface.text,
      textColor2: '#C9C2DC',
      textColor3: surface.muted,
      textColorDisabled: '#5C5470',
      placeholderColor: '#6C6583',
      borderRadius: '8px',
      borderRadiusSmall: '6px',
      fontFamily: '"Inter", "Segoe UI", "Microsoft YaHei UI", system-ui, sans-serif',
      fontSize: '13px',
      successColor: surface.ok,
      warningColor: surface.warn,
      errorColor: surface.danger
    },
    Card: {
      color: surface.panel,
      borderColor: surface.border,
      borderRadius: '12px'
    },
    Button: { borderRadiusMedium: '8px' },
    Input: { color: surface.base, colorFocus: surface.base },
    Modal: { color: surface.elevated }
  }
}

/** 主色同时写到 CSS 变量，供自定义样式（状态条、选中态）使用。 */
export function applyCssVars(primary: string) {
  const root = document.documentElement.style
  root.setProperty('--nv-primary', primary)
  root.setProperty('--nv-primary-soft', shift(primary, 0.72))
  root.setProperty('--nv-bg', surface.base)
  root.setProperty('--nv-panel', surface.panel)
  root.setProperty('--nv-elevated', surface.elevated)
  root.setProperty('--nv-border', surface.border)
  root.setProperty('--nv-text', surface.text)
  root.setProperty('--nv-muted', surface.muted)
  root.setProperty('--nv-ok', surface.ok)
  root.setProperty('--nv-warn', surface.warn)
  root.setProperty('--nv-danger', surface.danger)
}
