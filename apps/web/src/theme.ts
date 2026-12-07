// 主题：深浅两套变量 + 主色可调。主色同时写进 CSS 变量和 Naive 的 overrides。
import type { GlobalThemeOverrides } from 'naive-ui'

export type Mode = 'dark' | 'light'

export const presets = [
  { key: 'indigo', label: '靛蓝', color: '#7C8CF8' },
  { key: 'teal', label: '青碧', color: '#2DD4BF' },
  { key: 'amber', label: '琥珀', color: '#E8A33D' },
  { key: 'azure', label: '天蓝', color: '#4EA8F5' },
  { key: 'rose', label: '玫红', color: '#F06CA8' }
] as const

export const defaultPrimary = presets[0].color

const dark = {
  bg: '#151A22',
  panel: '#1B212B',
  elevated: '#232B36',
  border: '#2A3341',
  text: '#E6EBF2',
  text2: '#C3CCD9',
  muted: '#8C99AB',
  hover: '#1F262F',
  ok: '#35C98A',
  warn: '#E8B44A',
  danger: '#EF5F6B'
}

const light = {
  bg: '#F3F6FA',
  panel: '#FFFFFF',
  elevated: '#FFFFFF',
  border: '#E1E7F0',
  text: '#182030',
  text2: '#3B4759',
  muted: '#68758A',
  hover: '#EEF2F8',
  ok: '#1E9E6A',
  warn: '#B4741A',
  danger: '#CE3B49'
}

export const palettes = { dark, light }
export type Palette = typeof dark

export function palette(mode: Mode): Palette {
  return mode === 'light' ? light : dark
}

function hexToRgb(hex: string) {
  const v = hex.replace('#', '')
  const n = parseInt(v.length === 3 ? v.split('').map((c) => c + c).join('') : v, 16)
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255 }
}

function rgbToHex(r: number, g: number, b: number) {
  const f = (x: number) => Math.max(0, Math.min(255, Math.round(x))).toString(16).padStart(2, '0')
  return `#${f(r)}${f(g)}${f(b)}`
}

export function shift(hex: string, ratio: number) {
  const { r, g, b } = hexToRgb(hex)
  const target = ratio > 0 ? 255 : 0
  const t = Math.abs(ratio)
  return rgbToHex(r + (target - r) * t, g + (target - g) * t, b + (target - b) * t)
}

export function mix(a: string, b: string, ratio: number) {
  const x = hexToRgb(a)
  const y = hexToRgb(b)
  return rgbToHex(x.r + (y.r - x.r) * ratio, x.g + (y.g - x.g) * ratio, x.b + (y.b - x.b) * ratio)
}

export function themeOverrides(mode: Mode, primary: string): GlobalThemeOverrides {
  const p = palette(mode)
  return {
    common: {
      primaryColor: primary,
      primaryColorHover: shift(primary, 0.16),
      primaryColorPressed: shift(primary, -0.16),
      primaryColorSuppl: shift(primary, 0.08),
      bodyColor: p.bg,
      cardColor: p.panel,
      modalColor: p.panel,
      popoverColor: p.elevated,
      tableColor: p.panel,
      inputColor: mode === 'light' ? '#FFFFFF' : p.bg,
      borderColor: p.border,
      dividerColor: p.border,
      textColorBase: p.text,
      textColor1: p.text,
      textColor2: p.text2,
      textColor3: p.muted,
      textColorDisabled: mix(p.text, p.bg, 0.6),
      placeholderColor: p.muted,
      borderRadius: '9px',
      borderRadiusSmall: '7px',
      fontFamily: '"Inter", "Segoe UI", "Microsoft YaHei UI", system-ui, sans-serif',
      fontSize: '13px',
      successColor: p.ok,
      warningColor: p.warn,
      errorColor: p.danger
    },
    Card: { color: p.panel, borderColor: p.border, borderRadius: '14px' },
    Button: { borderRadiusMedium: '9px' },
    Input: { borderRadius: '9px' },
    Modal: { color: p.panel },
    Message: { color: p.elevated }
  }
}

export function applyCssVars(mode: Mode, primary: string) {
  const p = palette(mode)
  const el = document.documentElement
  el.dataset.theme = mode
  const v = el.style
  v.setProperty('--nv-primary', primary)
  v.setProperty('--nv-primary-weak', mix(primary, p.bg, 0.78))
  v.setProperty('--nv-primary-line', mix(primary, p.bg, 0.45))
  v.setProperty('--nv-bg', p.bg)
  v.setProperty('--nv-panel', p.panel)
  v.setProperty('--nv-elevated', p.elevated)
  v.setProperty('--nv-border', p.border)
  v.setProperty('--nv-text', p.text)
  v.setProperty('--nv-text2', p.text2)
  v.setProperty('--nv-muted', p.muted)
  v.setProperty('--nv-hover', p.hover)
  v.setProperty('--nv-ok', p.ok)
  v.setProperty('--nv-warn', p.warn)
  v.setProperty('--nv-danger', p.danger)
}

/**
 * 从点击处向外扩散的主题切换。
 *
 * 用 View Transition 揭示新界面：圆外是旧界面，圆内是新界面。
 * 过渡期间先关掉元素自身的 color/background 过渡，否则两套动画会打架。
 */
export function themeTransition(x: number, y: number, apply: () => void | Promise<void>) {
  const doc = document as Document & {
    startViewTransition?: (cb: () => void | Promise<void>) => {
      ready: Promise<void>
      finished: Promise<void>
    }
  }
  if (!doc.startViewTransition || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    apply()
    return
  }

  const root = document.documentElement
  root.classList.add('vt-running')
  const cleanup = () => root.classList.remove('vt-running')

  const transition = doc.startViewTransition(apply)
  transition.finished.then(cleanup).catch(cleanup)

  const radius = Math.hypot(Math.max(x, window.innerWidth - x), Math.max(y, window.innerHeight - y))
  transition.ready
    .then(() => {
      root.animate(
        { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
        {
          duration: 480,
          easing: 'cubic-bezier(.22,.61,.36,1)',
          pseudoElement: '::view-transition-new(root)'
        }
      )
    })
    .catch(cleanup)
}
