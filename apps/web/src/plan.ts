import type { Family, Slot, Upload } from './api'

export type Tone = 'material' | 'blank' | 'keep'

/** 自定义不是动作，是"当前选择里的动作不一致"这个状态。 */
export type Mode = 'custom' | 'all' | 'blank' | 'keep'

export const MODE_TONE: Record<Exclude<Mode, 'custom'>, Tone> = {
  all: 'material',
  blank: 'blank',
  keep: 'keep'
}

export interface Entry {
  key: string
  action: Tone
  material: string | null
  materialName: string | null
}

export interface Plan {
  entries: Entry[]
  counts: { material: number; blank: number; keep: number }
  touched: { tag: string; family: string; rows: Slot[] }[]
  total: number
  families: number
  error: string | null
}

/** 已选中的槽位当前用什么动作，没显式设过就是替换。 */
export function toneOf(key: string, overrides: Map<string, Tone>): Tone {
  return overrides.get(key) ?? 'material'
}

/** 处理模式由选择里的动作汇总出来：全一致就是对应模式，否则自定义。 */
export function modeOf(selected: Set<string>, overrides: Map<string, Tone>): Mode {
  if (selected.size === 0) return 'custom'
  let first: Tone | null = null
  for (const key of selected) {
    const tone = toneOf(key, overrides)
    if (first === null) first = tone
    else if (first !== tone) return 'custom'
  }
  if (first === 'material') return 'all'
  if (first === 'blank') return 'blank'
  return 'keep'
}

/**
 * 把选中的槽位折算成写入计划。没选中的文件一律不动。
 * 替换动作按素材顺序循环分配。
 */
export function buildPlan(
  families: Family[],
  selected: Set<string>,
  overrides: Map<string, Tone>,
  materials: Upload[]
): Plan {
  const entries: Entry[] = []
  const counts = { material: 0, blank: 0, keep: 0 }
  const touched: Plan['touched'] = []
  let matIndex = 0
  let needsMaterial = false

  for (const fam of families) {
    const rows: Slot[] = []
    for (const slot of fam.slots) {
      if (!selected.has(slot.key)) continue

      const action = toneOf(slot.key, overrides)
      let material: Upload | null = null
      if (action === 'material') {
        needsMaterial = true
        if (materials.length > 0) {
          material = materials[matIndex % materials.length]
          matIndex++
        }
      }

      counts[action]++
      rows.push(slot)
      entries.push({
        key: slot.key,
        action,
        material: material ? material.id : null,
        materialName: material ? material.name : null
      })
    }
    if (rows.length) touched.push({ tag: fam.tag, family: fam.family, rows })
  }

  return {
    entries,
    counts,
    touched,
    total: entries.length,
    families: touched.length,
    error: needsMaterial && materials.length === 0 ? 'noMaterial' : null
  }
}
