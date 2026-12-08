#!/usr/bin/env node
// 一键打包：前端构建 -> 拷进 Go 的 embed 目录 -> go build -> dist/naven.exe
//
//   node scripts/build.mjs          正常构建
//   node scripts/build.mjs --skip-web   只重编后端（前端产物已经就位时）
import { execFileSync, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const webDir = join(root, 'apps', 'web')
const apiDir = join(root, 'apps', 'api')
const webOut = join(root, 'dist', 'web')
const outDir = join(root, 'dist')
const skipWeb = process.argv.includes('--skip-web')

function fail(msg) {
  console.error(`\n✗ ${msg}`)
  process.exit(1)
}

function version() {
  try {
    return JSON.parse(readFileSync(join(webDir, 'package.json'), 'utf8')).version
  } catch {
    return '0.0.0'
  }
}

// 版本号以 package.json 为准；CI 用 tag 覆盖，但不允许两边对不上。
function resolveVersion() {
  const pkg = version()
  const fromEnv = (process.env.NAVEN_VERSION ?? '').replace(/^v/i, '')
  if (fromEnv && fromEnv !== pkg) {
    fail(`NAVEN_VERSION=${fromEnv} 和 apps/web/package.json (${pkg}) 不一致；先改版本号再打 tag`)
  }
  return fromEnv || pkg
}

function commitHash() {
  const fromEnv = process.env.GITHUB_SHA || process.env.NAVEN_COMMIT
  if (fromEnv) return fromEnv.slice(0, 7)
  const r = spawnSync('git', ['rev-parse', '--short', 'HEAD'], { cwd: root, encoding: 'utf8' })
  return r.status === 0 ? r.stdout.trim() : 'unknown'
}

function findGo() {
  const candidates = [
    process.env.GO_BIN,
    'go',
    join(root, '..', '.tools', 'go', 'bin', 'go.exe'),
    'C:\\Program Files\\Go\\bin\\go.exe'
  ].filter(Boolean)
  for (const c of candidates) {
    const r = spawnSync(c, ['version'], { encoding: 'utf8' })
    if (r.status === 0) return c
  }
  fail('找不到 Go 工具链。装一个 Go 1.23+，或把 go.exe 放到 .tools/go/bin/')
}

const ver = resolveVersion()
const commit = commitHash()
const built = new Date().toISOString()
const platform = process.platform === 'win32' ? 'windows' : process.platform === 'darwin' ? 'macos' : 'linux'
const arch = process.arch === 'x64' ? 'amd64' : process.arch
const zipName = `naven-${ver}-${platform}-${arch}.zip`
const go = findGo()
console.log(`Naven ${ver}`)
console.log(`Commit: ${commit}`)
console.log(`Go: ${go}`)

if (!skipWeb) {
  console.log('\n[1/3] 构建前端')
  // 直接调 vite，绕开 npm.cmd（Node 22 起不允许无 shell 执行 .cmd）
  const vite = join(webDir, 'node_modules', 'vite', 'bin', 'vite.js')
  if (!existsSync(vite)) fail('没装依赖，先在 apps/web 里 npm install')
  execFileSync(process.execPath, [vite, 'build'], { cwd: webDir, stdio: 'inherit' })
} else {
  console.log('\n[1/3] 跳过前端构建')
}

console.log('[2/3] 把前端产物放到 dist/web')
const webDist = join(webDir, 'dist')
if (!existsSync(join(webDist, 'index.html'))) fail('前端产物不存在，先跑一次完整构建')
rmSync(webOut, { recursive: true, force: true })
mkdirSync(webOut, { recursive: true })
cpSync(webDist, webOut, { recursive: true })
cpSync(join(root, 'assets'), join(root, 'dist', 'assets'), { recursive: true })

if (!existsSync(join(webOut, 'index.html'))) fail('拷贝失败')

console.log('[2.5/3] 渲染排查文档')

const require = createRequire(join(webDir, 'package.json'))
const { marked } = require('marked')

const slash = (text) =>
  text
    .trim()
    .toLowerCase()
    .replace(/[^\w\u4e00-\u9fa5-]+/g, '-')
    .replace(/^-+|-+$/g, '') || 'section'

function docHtml(md, title) {
  let body = marked.parse(md, { gfm: true })
  // 标题挂锚点，错误码优先（NAV-2001 → #nav-2001）
  body = body.replace(/<h([123])>(.*?)<\/h\1>/g, (_, lvl, inner) => {
    const text = inner.replace(/<[^>]+>/g, '')
    const nav = text.match(/NAV-\d{4}/i)
    const id = nav ? nav[0].toLowerCase() : slash(text)
    return `<h${lvl} id="${id}">${inner}</h${lvl}>`
  })

  return `<!doctype html>
<html lang="zh-CN" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${title}</title>
<style>
  :root {
    --bg: #f3f6fa; --panel: #ffffff; --border: #e1e7f0; --text: #182030;
    --muted: #68758a; --accent: #7c8cf8; --code: #eef2f8;
  }
  :root[data-theme='dark'] {
    --bg: #151a22; --panel: #1b212b; --border: #2a3341; --text: #e6ebf2;
    --muted: #8c99ab; --accent: #7c8cf8; --code: #232b36;
  }
  @media (prefers-color-scheme: dark) {
    :root:not([data-theme='light']) {
      --bg: #151a22; --panel: #1b212b; --border: #2a3341; --text: #e6ebf2;
      --muted: #8c99ab; --code: #232b36;
    }
  }
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 28px 32px 60px;
    background: var(--bg); color: var(--text);
    font: 14px/1.7 "Inter", "Segoe UI", "Microsoft YaHei UI", system-ui, sans-serif;
  }
  main { max-width: 820px; margin: 0 auto; }
  h1 { font-size: 22px; margin: 0 0 18px; }
  h2 {
    font-size: 16px; margin: 30px 0 10px; padding-top: 14px;
    border-top: 1px solid var(--border);
  }
  h3 { font-size: 14px; margin: 20px 0 8px; }
  p { margin: 8px 0; }
  a { color: var(--accent); }
  ul, ol { padding-left: 22px; }
  li { margin: 4px 0; }
  code {
    background: var(--code); padding: 1px 5px; border-radius: 4px;
    font-family: ui-monospace, Consolas, monospace; font-size: 12.5px;
  }
  pre {
    background: var(--code); border: 1px solid var(--border); border-radius: 8px;
    padding: 12px 14px; overflow: auto;
  }
  pre code { background: transparent; padding: 0; }
  table { border-collapse: collapse; width: 100%; margin: 12px 0; font-size: 13px; }
  th, td { border: 1px solid var(--border); padding: 7px 10px; text-align: left; }
  th { background: var(--panel); }
  blockquote {
    margin: 10px 0; padding: 8px 12px; border-left: 3px solid var(--accent);
    background: var(--panel); color: var(--muted);
  }
  hr { border: 0; border-top: 1px solid var(--border); margin: 24px 0; }
</style>
</head>
<body><main>${body}</main>
<script>
  const theme = new URLSearchParams(location.search).get('theme')
  if (theme === 'light' || theme === 'dark') document.documentElement.dataset.theme = theme
</script>
</body></html>`
}

const docsSrc = join(root, 'docs')
const docsOut = join(root, 'dist', 'docs')
rmSync(docsOut, { recursive: true, force: true })
mkdirSync(docsOut, { recursive: true })
// 只发布面向用户的文档；开发笔记留在仓库里
const published = readdirSync(docsSrc).filter((f) => /^troubleshooting.*\.md$/.test(f))
let docCount = 0
for (const file of published) {
  const md = readFileSync(join(docsSrc, file), 'utf8')
  const title = (md.match(/^#\s+(.+)$/m)?.[1] ?? file).trim()
  writeFileSync(join(docsOut, file.replace(/\.md$/, '.html')), docHtml(md, title))
  cpSync(join(docsSrc, file), join(docsOut, file))
  docCount++
}
console.log(`  ${docCount} 篇文档 -> dist/docs`)

console.log('[3/3] 编译后端')
mkdirSync(outDir, { recursive: true })
const exe = join(outDir, process.platform === 'win32' ? 'naven.exe' : 'naven')
const ldflags = [
  '-s', '-w',
  `-X naven/internal/server.Version=${ver}`,
  `-X naven/internal/server.Commit=${commit}`,
  `-X naven/internal/server.Built=${built}`
].join(' ')
execFileSync(go, ['build', '-trimpath', '-ldflags', ldflags, '-o', exe, './cmd/naven'],
  { cwd: apiDir, stdio: 'inherit' })

const size = (statSync(exe).size / (1024 * 1024)).toFixed(1)
console.log(`\n✓ ${exe}  (${size} MB)`)

// repak.exe 不进 exe，跟着程序目录的 tools/ 走（见 dev-notes）
const toolsSrc = join(root, 'tools')
let toolsOk = false
if (existsSync(join(toolsSrc, 'repak.exe'))) {
  const toolsOut = join(outDir, 'tools')
  rmSync(toolsOut, { recursive: true, force: true })
  cpSync(toolsSrc, toolsOut, { recursive: true })
  toolsOk = true
  console.log(`  ${readdirSync(toolsSrc).length} 个打包工具 -> dist/tools`)
} else {
  console.log('  · 没找到 tools/repak.exe，导出的 .pak 会在运行时缺工具')
}

// 发布目录：只放运行时需要的东西，不含 work/db 等调试产物
const relRoot = join(root, 'release')
const relDir = join(relRoot, `naven-${ver}`)
const versionInfo = { version: ver, commit, built, repo: 'KingTom871/Naven' }
rmSync(relDir, { recursive: true, force: true })
mkdirSync(relDir, { recursive: true })
cpSync(exe, join(relDir, 'naven.exe'))
cpSync(webOut, join(relDir, 'web'), { recursive: true })
cpSync(join(root, 'dist', 'assets'), join(relDir, 'assets'), { recursive: true })
cpSync(join(root, 'dist', 'docs'), join(relDir, 'docs'), { recursive: true })
if (toolsOk) cpSync(join(outDir, 'tools'), join(relDir, 'tools'), { recursive: true })
// 更新器用 version.json 核对包里的版本，必须和发布 tag 一致
writeFileSync(join(relDir, 'version.json'), JSON.stringify(versionInfo, null, 2) + '\n')
writeFileSync(join(outDir, 'version.json'), JSON.stringify(versionInfo, null, 2) + '\n')

const zipPath = join(relRoot, zipName)
rmSync(zipPath, { force: true })
const zip = spawnSync('powershell', [
  '-NoProfile', '-NonInteractive', '-Command',
  `Compress-Archive -Path '${relDir}\\*' -DestinationPath '${zipPath}' -Force`
], { encoding: 'utf8' })

console.log(`✓ ${relDir}  (发布目录)`)
if (zip.status === 0 && existsSync(zipPath)) {
  console.log(`✓ ${zipPath}  (${(statSync(zipPath).size / (1024 * 1024)).toFixed(1)} MB)`)
  // 更新器只认带 SHA-256 的发布，校验文件跟 zip 一起上传
  const sha = createHash('sha256').update(readFileSync(zipPath)).digest('hex')
  writeFileSync(zipPath + '.sha256', `${sha}  ${zipName}\n`)
  console.log(`✓ ${zipPath}.sha256`)
} else {
  console.log(`· 未生成 zip（手动压缩 ${relDir} 即可）`)
}
console.log(`✓ ${join(root, 'dist', 'web')}  (前端目录)`)
console.log(`✓ ${join(root, 'dist', 'docs')}  (排查文档)`)
if (toolsOk) console.log(`✓ ${join(root, 'dist', 'tools')}  (repak 等打包工具)`)
console.log('\n发布用 release/ 里的目录或 zip；dist/ 是开发工作区，运行时数据写到文档目录（默认 文档\\Naven）。')
