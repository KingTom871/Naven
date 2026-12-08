import { defineStore } from 'pinia'
import {
  api,
  type Data,
  type Family,
  type PakInfo,
  type PackOptions,
  type Prefs,
  type Slot,
  type UpdatePrefs,
  type UpdateState,
  type Upload
} from './api'
import { buildPlan, modeOf, MODE_TONE, type Mode, type Tone } from './plan'
import { i18n } from './i18n'
import { reportError } from './errors'

export type { Tone }

// 下载进度轮询的定时器；模块级，避免多个弹窗各开一个
let updateTimer: number | null = null

export const useApp = defineStore('app', {
  state: () => ({
    data: null as Data | null,
    materials: [] as Upload[],
    pakInfo: null as PakInfo | null,
    lastPak: '',
    selected: new Set<string>(),
    overrides: new Map<string, Tone>(),
    hay: new Map<string, string>(),
    expanded: new Set<string>(),
    filter: { q: '', tag: 'ALL', hideDone: false, onlySel: false },

    prefs: {
      theme: 'dark',
      layout: 'classic',
      primary: '#7C8CF8',
      lang: 'zh',
      update: { autoCheck: true, autoDownload: true, proxy: '' },
      tourSeen: false
    } as Prefs,

    version: '',
    update: null as UpdateState | null,

    tourActive: false,
    tourStep: 0,
    tourSavedLayout: '' as Prefs['layout'] | '',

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
    pak: (s) => s.pakInfo,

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
          slots = slots.filter((x) => s.hay.get(x.key)?.includes(q) ?? false)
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
      // 更新检查可能要在网络上等很久，不能挡住首屏
      void this.initUpdate()
    },

    // 更新不是主流程：任何失败都只影响更新弹窗，不打扰正常使用
    async initUpdate() {
      try {
        const st = await api.updateState()
        this.update = st
        this.version = st.current

        const notice = st.notice
        if (notice) {
          if (notice.kind === 'updated') {
            this.notify(i18n.global.t('update.installed', { v: notice.version ?? st.current }))
          } else {
            this.notify(`${i18n.global.t('update.failed')}：${notice.message ?? ''}`, 'error')
          }
          try {
            this.update = await api.dismissUpdateNotice()
          } catch {
            // 删不掉提示不影响使用
          }
        }

        if (st.prefs?.autoCheck) await this.checkUpdates(false).catch(() => {})
      } catch {
        // 后端更新模块不可用时静默跳过
      }
    },

    async refreshUpdate() {
      const st = await api.updateState()
      this.update = st
      this.version = st.current
      return st
    },

    async checkUpdates(force = false, proxy?: string) {
      const st = await api.checkUpdate({ force, proxy })
      this.update = st
      this.version = st.current
      // 自动下载：只在新版本还没开始下载时触发
      if (
        st.updatable &&
        st.check.available &&
        !st.check.skipped &&
        st.prefs.autoDownload &&
        st.download.state === 'idle' &&
        !st.pending
      ) {
        await this.startUpdateDownload().catch(() => {})
      }
      return st
    },

    async startUpdateDownload() {
      const st = await api.downloadUpdate()
      this.update = st
      this.pollUpdate()
      return st
    },

    pollUpdate() {
      if (updateTimer !== null) return
      updateTimer = window.setInterval(async () => {
        try {
          const st = await api.updateState()
          this.update = st
          this.version = st.current
          if (st.download.state !== 'downloading' && updateTimer !== null) {
            window.clearInterval(updateTimer)
            updateTimer = null
          }
        } catch {
          // 轮询失败不弹错，下一轮再试
        }
      }, 1000)
    },

    async cancelUpdate() {
      const st = await api.cancelUpdate()
      this.update = st
    },

    async applyUpdate() {
      const st = await api.applyUpdate()
      this.update = st
      this.version = st.current
      return st
    },

    async skipUpdate(version: string) {
      const st = await api.skipUpdate(version)
      this.update = st
      return st
    },

    async saveUpdatePrefs(patch: Partial<UpdatePrefs>) {
      const cur = this.update?.prefs ?? this.prefs.update
      const next: UpdatePrefs = { ...cur, ...patch }
      const res = await api.savePrefs({ update: next })
      this.prefs = res.prefs
      if (this.update) this.update = { ...this.update, prefs: next }
      return next
    },

    // 引导期间临时切回经典布局，让所有侧栏区块都露出来；结束后恢复，不写进配置。
    startTour() {
      if (this.tourActive) return
      this.tourSavedLayout = this.prefs.layout
      this.prefs.layout = 'classic'
      this.panel = true
      this.tourStep = 0
      this.tourActive = true
    },

    async endTour(seen = true) {
      if (!this.tourActive) return
      this.tourActive = false
      if (this.tourSavedLayout) {
        this.prefs.layout = this.tourSavedLayout
        this.tourSavedLayout = ''
      }
      if (!seen || this.prefs.tourSeen) return
      this.prefs.tourSeen = true
      try {
        await api.savePrefs({ tourSeen: true })
      } catch {
        // 记不住就下次再展示一次，不影响使用
      }
    },

    async load() {
      this.data = await api.data()
      const state = await api.state()
      this.materials = state.uploads ?? []
      this.pakInfo = state.pak ?? null
      // 搜索用的合并小写串，避免每次输入都对四个字段做 toLowerCase
      const hay = new Map<string, string>()
      for (const fam of this.data?.families ?? []) {
        for (const slot of fam.slots) {
          hay.set(
            slot.key.toLowerCase(),
            (slot.zh + '\u0000' + slot.en + '\u0000' + slot.key + '\u0000' + (slot.ctx || '')).toLowerCase()
          )
        }
      }
      this.hay = hay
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
    // 全选当前筛选出来的列表
    selectVisible() {
      const tone = this.currentTone
      for (const item of this.visible) {
        for (const slot of item.slots) {
          this.selected.add(slot.key)
          this.overrides.set(slot.key, tone)
        }
      }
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
          reportError(e)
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
    },

    // 打包不动素材库，不刷新界面；结果由弹窗自己显示
    async runPack(opts: PackOptions) {
      const res = await api.pack(opts)
      this.lastPak = res.path
      return res
    },

    // 解包纯本地展开，不碰素材库
    async runUnpack(path: string) {
      return api.unpackPak(path)
    }
  }
})
