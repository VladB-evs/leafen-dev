#!/usr/bin/env node
// Packs the Office Editor's package for the app catalog: this folder's package
// files, with the ones it takes from elsewhere in Leafen's source, which keeps
// each once — the file preview's light view (internal/app/documentpreview:
// light.js, its sheet view and style, and the engines in vendor/, each beside
// its license), which the app reads a file with where it doesn't edit it, and
// the Hangul app's Noto Sans KR (SIL OFL 1.1, with its license), which it hands
// its engines for the Hangul they don't draw. They are the package's own files,
// so its fingerprint and signature cover them. The same source packs the same
// bytes.
//
//	node catalog-apps/office-editor/build-package.mjs [<package.leafenapp>] [--leafen <leafen binary>]
//
// Without --leafen it packs with this source's own `leafen app build`.
import { execFileSync } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const product = resolve(here, '../..')
const args = process.argv.slice(2)
const flag = args.indexOf('--leafen')
const leafen = flag < 0 ? '' : resolve(args.splice(flag, 2)[1] ?? '')
const manifest = JSON.parse(readFileSync(join(here, 'leafen-app.json'), 'utf8'))
const out = resolve(args[0] ?? `${manifest.slug}-${manifest.version}.leafenapp`)

const stage = mkdtempSync(join(tmpdir(), 'leafen-office-editor-'))
try {
  // The folders `leafen app build` packs; the rest here stays out.
  for (const item of ['leafen-app.json', 'ui', 'templates']) cpSync(join(here, item), join(stage, item), { recursive: true })
  const borrow = (from, to) => {
    const target = join(stage, 'ui', to)
    if (existsSync(target)) throw new Error(`ui/${to} is the app's own; it would be borrowed over`)
    cpSync(from, target, { recursive: true })
  }
  const preview = join(product, 'internal/app/documentpreview')
  for (const file of ['light.js', 'light-sheet.js', 'light.css']) borrow(join(preview, file), file)
  mkdirSync(join(stage, 'ui/vendor'), { recursive: true })
  for (const name of readdirSync(join(preview, 'vendor'))) borrow(join(preview, 'vendor', name), join('vendor', name))
  const hwp = join(product, 'internal/app/builtinapps/hwp-viewer/ui/vendor')
  const studio = readdirSync(hwp).filter((name) => name.startsWith('rhwp-studio-'))
  if (studio.length !== 1) throw new Error(`expected one rhwp-studio in ${hwp}`)
  mkdirSync(join(stage, 'ui/fonts'), { recursive: true })
  for (const file of ['NotoSansKR-Regular.woff2', 'NotoSansKR-Bold.woff2', 'LICENSE-OFL-1.1.txt']) {
    borrow(join(hwp, studio[0], 'fonts', file), join('fonts', file))
  }
  const build = ['app', 'build', stage, '--output', out]
  if (leafen) execFileSync(leafen, build, { stdio: 'inherit' })
  else execFileSync('go', ['run', './cmd/leafen', ...build], { cwd: product, stdio: 'inherit' })
} finally {
  rmSync(stage, { recursive: true, force: true })
}
