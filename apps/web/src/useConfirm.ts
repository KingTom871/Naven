import { useDialog } from 'naive-ui'

export interface ConfirmOptions {
  title: string
  content?: string
  positive?: string
  negative?: string
  danger?: boolean
}

/**
 * 用 Naive 的确认框替代 window.confirm。
 * 必须在 setup 里调用（依赖 NDialogProvider）。
 */
export function useConfirm() {
  const dialog = useDialog()

  return (opts: ConfirmOptions) =>
    new Promise<boolean>((resolve) => {
      let settled = false
      const done = (v: boolean) => {
        if (settled) return
        settled = true
        resolve(v)
      }
      dialog.warning({
        title: opts.title,
        content: opts.content,
        positiveText: opts.positive,
        negativeText: opts.negative,
        positiveButtonProps: opts.danger ? { type: 'error' } : undefined,
        onPositiveClick: () => done(true),
        onNegativeClick: () => done(false),
        onMaskClick: () => done(false),
        onClose: () => done(false)
      })
    })
}
