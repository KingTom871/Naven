import { defineStore } from 'pinia'
import { api, type Data, type Family, type Prefs, type Slot, type Upload } from './api'
import { buildPlan, modeOf, MODE_TONE, type Mode, type Tone } from './plan'
import { i18n } from './i18n'

export type { Tone }

export const useApp = defineStore('app', {
  state: () => ({
    data: null as Data | null,
    materials: [] as Upload[],
    selected: new Set<string>(),
    overrides: new Map<string, Tone>(),
    expanded: new Set<string>(),
    filter: { q: '', tag: 'ALL', hideDone: false, onlySel: false },

    prefs: {
      theme: 'dark',
      layout: 'classic',
      primary: '#7C8CF8',
      lang: 'zh'
    } as Prefs,

    loaded: false,
    panel: true,
    narrow: false,
    activeFamily: '' as string,
    busy: false,
    toast: '',
    toastKind: 'info' as 'info' | 'error'
  }),

  getters: {
    families: (s): Family[] => s.data?.families ?? [],
    totals: (s) => s.data?.totals,
    csv: (s) => s.data?.csv ?? {},
    history: (s) => s.data?.history ?? { count: 0, builds: [] },
    editStats: (s) => s.data?.editStats ?? { total: 0, zh: 0, en: 0 },

    plan: (s) => buildPlan(s.data?.families ?? [], s.selected, s.overrides, s.materials),

    // 处理模式是选择状态的汇总，不是独立开关
    mode: (s): Mode => modeOf(s.selected, s.overrides),
    currentTone(): Tone {
      const m = this.mode
      return m === 'custom' ? 'material' : MODE_TONE[m]
    },

    visible: (s) => {
      const q = s.filter.q.trim().toLowerCase()
      const out: { fam: Family; slots: Slot[] }[] = []
      for (const fam of s.data?.families ?? []) {
        if (s.filter.tag !== 'ALL' && fam.tag !== s.filter.tag) continue
        if (s.filter.onlySel && !fam.slots.some((x) => s.selected.has(x.key))) continue
        const nameHit = q !== '' && (fam.family + ' ' + fam.tag).toLowerCase().includes(q)
        let slots = fam.slots
        if (q && !nameHit) {
          slots = slots.filter(
            (x) =>
              x.zh.toLowerCase().includes(q) ||
              x.en.toLowerCase().includes(q) ||
              x.key.toLowerCase().includes(q) ||
              (x.ctx || '').toLowerCase().includes(q)
          )
        }
        if (s.filter.hideDone) slots = slots.filter((x) => !x.mark)
        if (slots.length === 0) continue
        out.push({ fam, slots })
      }
      return out
    }
  },

  actions: {
    async init() {
      const res = await api.prefs()
      this.prefs = res.prefs
      await this.load()
      this.loaded = true
    },

    async load() {
      this.data = await api.data()
      this.materials = (await api.state()).uploads ?? []
    },

    async patchPrefs(patch: Partial<Prefs>) {
      this.prefs = { ...this.prefs, ...patch }
      try {
        const res = await api.savePrefs(patch)
        this.prefs = res.prefs
      } catch {
        // 保存失败不影响当前会话
      }
    },
    setTheme(theme: 'dark' | 'light') {
      this.patchPrefs({ theme })
    },
    toggleTheme() {
      this.setTheme(this.prefs.theme === 'dark' ? 'light' : 'dark')
    },
    setLayout(layout: Prefs['layout']) {
      this.patchPrefs({ layout })
    },
    setPrimary(color: string) {
      // 只接受 #RRGGBB，避免取色器初始化时把奇怪的值写进配置
      if (!/^#[0-9a-fA-F]{6}$/.test(color)) return
      this.patchPrefs({ primary: color })
    },
    setLang(lang: 'zh' | 'en') {
      this.patchPrefs({ lang })
    },

    notify(msg: string, kind: 'info' | 'error' = 'info') {
      this.toast = msg
      this.toastKind = kind
      window.setTimeout(() => {
        if (this.toast === msg) this.toast = ''
      }, 3200)
    },

    toggleSlot(key: string) {
      if (this.selected.has(key)) {
        this.selected.delete(key)
        this.overrides.delete(key)
      } else {
        this.selected.add(key)
        this.overrides.set(key, this.currentTone)
      }
    },
    setFamily(fam: Family, on: boolean) {
      const tone = this.currentTone
      for (const s of fam.slots) {
        if (on) {
          this.selected.add(s.key)
          this.overrides.set(s.key, tone)
        } else {
          this.selected.delete(s.key)
          this.overrides.delete(s.key)
        }
      }
    },
    // 选一个模式 = 把当前选中的全部改成这个动作
    setMode(mode: Mode) {
      if (mode === 'custom') return
      const tone = MODE_TONE[mode]
      for (const key of this.selected) this.overrides.set(key, tone)
    },
    setOverride(key: string, tone: Tone) {
      this.selected.add(key)
      this.overrides.set(key, tone)
    },
    clearSelection() {
      this.selected.clear()
      this.overrides.clear()
    },
    toggleExpand(key: string) {
      if (this.expanded.has(key)) this.expanded.delete(key)
      else this.expanded.add(key)
    },

    async selectLib(id: string) {
      await api.selectLib(id)
      this.selected.clear()
      this.overrides.clear()
      this.expanded.clear()
      await this.load()
    },
    async addLib(path: string) {
      const res = await api.addLib(path)
      this.selected.clear()
      this.overrides.clear()
      await this.load()
      this.notify(i18n.global.t('notify.libAdded', { name: res.lib.name, n: res.ogg }))
    },
    async removeLib() {
      const lib = this.data?.lib
      if (!lib) return
      await api.removeLib(lib.id, false)
      await this.load()
      this.notify(i18n.global.t('notify.libRemoved', { name: lib.name }))
    },

    async uploadFiles(files: File[]) {
      const ogg = files.filter((f) => /\.ogg$/i.test(f.name))
      if (ogg.length !== files.length) this.notify(i18n.global.t('notify.onlyOgg'), 'error')
      for (const f of ogg) {
        try {
          const res = await api.upload(f)
          this.materials = res.items
        } catch (e) {
          this.notify((e as Error).message, 'error')
        }
      }
    },
    async removeMaterial(id: string) {
      const res = await api.deleteUpload(id)
      this.materials = res.items
    },
    async moveMaterial(index: number, delta: number) {
      const list = [...this.materials]
      const j = index + delta
      if (j < 0 || j >= list.length) return
      ;[list[index], list[j]] = [list[j], list[index]]
      this.materials = list
      await api.reorder(list.map((m) => m.id))
    },
    async clearMaterials() {
      const res = await api.clearUploads()
      this.materials = res.items
    },

    async saveEdit(key: string, field: 'zh' | 'en', text: string) {
      await api.setEdit(key, field, text)
      await this.load()
    },
    async revertEdit(key: string, field: 'zh' | 'en') {
      await api.revertEdit(key, field)
      await this.load()
    },
    async clearEdits() {
      await api.clearEdits()
      await this.load()
    },

    async runBuild() {
      const plan = this.plan
      if (plan.error) {
        this.notify(i18n.global.t('build.noMaterial'), 'error')
        return null
      }
      this.busy = true
      try {
        const res = await api.build(this.mode, plan.entries)
        await this.load()
        return res
      } finally {
        this.busy = false
      }
    },

    async revertBuild(id: number, restore: boolean) {
      const res = await api.deleteBuild(id, restore)
      await this.load()
      return res
    }
  }
})
