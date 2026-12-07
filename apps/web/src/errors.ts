import { ApiError } from './api'

export interface ErrorInfo {
  code: string
  message: string
  hint?: string
  technical?: string
  status?: number
  url?: string
  time: string
}

let sink: ((info: ErrorInfo) => void) | null = null
let appVersion = ''

export function setErrorSink(fn: (info: ErrorInfo) => void) {
  sink = fn
}

export function setAppVersion(v: string) {
  appVersion = v
}

/** 任何异常都转成同一种形状，方便日志和复制。 */
export function toErrorInfo(e: unknown): ErrorInfo {
  const time = new Date().toLocaleString('zh-CN', { hour12: false })

  if (e instanceof ApiError) {
    return {
      code: e.code || 'NAV-0000',
      message: e.message,
      hint: e.hint,
      technical: e.technical,
      status: e.status,
      url: e.url,
      time
    }
  }

  if (e instanceof Error) {
    return { code: 'NAV-0000', message: e.message, technical: e.stack || String(e), time }
  }

  return { code: 'NAV-0000', message: String(e), time }
}

/** 统一的错误出口：控制台留痕 + 弹出通知。 */
export function reportError(e: unknown) {
  const info = toErrorInfo(e)
  // eslint-disable-next-line no-console
  console.error(`[Naven ${info.code}] ${info.message}`, {
    hint: info.hint,
    technical: info.technical,
    url: info.url,
    status: info.status
  })
  sink?.(info)
}

/** 给开发者看的完整报告，用户一键复制。 */
export function buildReport(info: ErrorInfo): string {
  const lines = [
    '[Naven 错误报告]',
    `错误码: ${info.code}`,
    `信息: ${info.message}`,
    info.hint ? `可能原因: ${info.hint}` : '',
    info.technical ? `详情: ${info.technical}` : '',
    `时间: ${info.time}`,
    `版本: ${appVersion || '未知'}`,
    `地址: ${info.url || location.href}`,
    `浏览器: ${navigator.userAgent}`
  ]
  return lines.filter(Boolean).join('\n')
}

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    // 剪贴板 API 被拒时退回旧办法
    try {
      const area = document.createElement('textarea')
      area.value = text
      area.style.position = 'fixed'
      area.style.opacity = '0'
      document.body.appendChild(area)
      area.select()
      const ok = document.execCommand('copy')
      area.remove()
      return ok
    } catch {
      return false
    }
  }
}

/**
 * 检查页面是不是旧版本：比对服务端 index.html 引用的脚本与当前运行的是否一致。
 * 改了前端没刷新时，这里会返回 true。
 */
export async function isPageStale(): Promise<boolean> {
  try {
    const html = await fetch('/index.html', { cache: 'no-store' }).then((r) => r.text())
    const match = html.match(/src="(\/assets\/[^"]+\.js)"/)
    if (!match) return false
    const running = Array.from(document.querySelectorAll('script[src]')).map((s) =>
      s.getAttribute('src')
    )
    return !running.includes(match[1])
  } catch {
    return false
  }
}
