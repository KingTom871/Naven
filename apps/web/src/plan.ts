import type { Family, Slot, Upload } from './api'

export type Mode = 'all' | 'partial' | 'blankAll'

export interface Entry {
  key: string
  action: 'material' | 'blank' | 'keep'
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

/**
 * 把勾选、覆盖动作、素材顺序折算成每个文件要做什么。
 *
 * all       整族每个变体都填素材，素材循环用
 * partial   勾中的填素材，同族其余留白
 * blankAll  勾中的留白，同族其余不动
 */
export function buildPlan(
  families: Family[],
  selected: Set<string>,
  overrides: Map<string, 'material' | 'blank' | 'keep'>,
  materials: Upload[],
  mode: Mode
): Plan {
  const entries: Entry[] = []
  const counts = { material: 0, blank: 0, keep: 0 }
  const touched: Plan['touched'] = []
  let matIndex = 0
  let error: string | null = null

  for (const fam of families) {
    const anySelected = fam.slots.some((s) => selected.has(s.key))
    if (!anySelected) continue

    const rows: Slot[] = []
    for (const slot of fam.slots) {
      const isSel = selected.has(slot.key)
      let action = overrides.get(slot.key)
      if (!action) {
        if (mode === 'all') action = 'material'
        else if (mode === 'blankAll') action = isSel ? 'blank' : 'keep'
        else action = isSel ? 'material' : 'blank'
      }

      let material: Upload | null = null
      if (action === 'material') {
        if (materials.length === 0 && mode !== 'blankAll') {
          error = '素材池是空的'
        } else if (materials.length > 0) {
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
    touched.push({ tag: fam.tag, family: fam.family, rows })
  }

  return {
    entries,
    counts,
    touched,
    total: entries.length,
    families: touched.length,
    error: error && entries.some((e) => e.action === 'material') ? error : null
  }
}
