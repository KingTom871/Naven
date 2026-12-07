#!/usr/bin/env node
// 一键打包：前端构建 -> 拷进 Go 的 embed 目录 -> go build -> dist/naven.exe
//
//   node scripts/build.mjs          正常构建
//   node scripts/build.mjs --skip-web   只重编后端（前端产物已经就位时）
import { execFileSync, spawnSync } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, readFileSync, rmSync, statSync } from 'node:fs'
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

const ver = version()
const go = findGo()
console.log(`Naven ${ver}`)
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
rmSync(join(root, 'dist', 'docs'), { recursive: true, force: true })
cpSync(join(root, 'docs'), join(root, 'dist', 'docs'), { recursive: true })
if (!existsSync(join(webOut, 'index.html'))) fail('拷贝失败')

console.log('[3/3] 编译后端')
mkdirSync(outDir, { recursive: true })
const exe = join(outDir, process.platform === 'win32' ? 'naven.exe' : 'naven')
const ldflags = `-s -w -X naven/internal/server.Version=${ver}`
execFileSync(go, ['build', '-trimpath', '-ldflags', ldflags, '-o', exe, './cmd/naven'],
  { cwd: apiDir, stdio: 'inherit' })

const size = (statSync(exe).size / (1024 * 1024)).toFixed(1)
console.log(`\n✓ ${exe}  (${size} MB)`)
console.log(`✓ ${join(root, 'dist', 'web')}  (前端目录)`)
console.log(`✓ ${join(root, 'dist', 'docs')}  (排查文档)`)
console.log('\n把 dist 整个目录拷走即可运行：naven.exe + web/ + assets/ + docs/')
