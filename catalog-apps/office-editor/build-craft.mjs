#!/usr/bin/env node
// Puts the engines of the Office Editor app
// (catalog-apps/office-editor/ui/vendor) in place: the web builds
// of WordCraft, GridCraft and DeckCraft (MIT OR Apache-2.0,
// https://github.com/storytold) as their releases publish them, each checked
// against its SHA-256 here and against its release's SHA256SUMS.txt, whose
// signature must be the Craft release key's, and Noto Sans KR (SIL OFL 1.1)
// as OpenType for the presentations' Hangul (their engine takes no WOFF2,
// which the word processor gets from the Hangul app), checked against its
// SHA-256. The WebAssembly and the fonts are kept gzip-compressed (the app
// unpacks them in the browser), so the package carries a third of their size;
// the rest is kept as published.
// Needs curl, unzip, gpg and the network on the first run; downloads stay in
// the work folder.
//
//	node catalog-apps/office-editor/build-craft.mjs <work folder>
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { gzipSync } from 'node:zlib'

const here = dirname(fileURLToPath(import.meta.url))
const vendor = resolve(here, 'ui/vendor')
if (!process.argv[2]) throw new Error('Name a work folder.')
const work = resolve(process.argv[2])
// The key that signs every Craft release's SHA256SUMS.txt (its primary key's fingerprint).
const releaseKey = '2B76741B414AAD6CD33E631213A005C0B9D7C3ED'
const engines = [
  { app: 'wordcraft', version: '0.19.1', build: 'cbf2749e5f9ce197', sha256: '4124c4979e85619f00c12129b87164c841befeffafd752ab07cfe6ddc02a051a' },
  { app: 'gridcraft', version: '0.20.0', build: '1e8d4f6cb124dea7', sha256: '0ae1cc078775c692fcdb1f034367024d56f41cd143d9e47086f1b63796f07e4e' },
  { app: 'deckcraft', version: '0.20.0', build: '27935687ad1ad1bb', sha256: '43df09982a8472b7abf3519b9018c049f3b5024e77f7983ed7fd9644860e0551' },
]
const fonts = {
  folder: 'noto-sans-kr-2.004',
  files: [
    { name: 'NotoSansKR-Regular.otf', url: 'https://raw.githubusercontent.com/notofonts/noto-cjk/Sans2.004/Sans/SubsetOTF/KR/NotoSansKR-Regular.otf',
      sha256: '69975a0ac8472717870aefeab0a4d52739308d90856b9955313b2ad5e0148d68' },
    { name: 'NotoSansKR-Bold.otf', url: 'https://raw.githubusercontent.com/notofonts/noto-cjk/Sans2.004/Sans/SubsetOTF/KR/NotoSansKR-Bold.otf',
      sha256: '5a6ceb287ed2fc6cfc6213144ebea68cbd94b20fc9eb873d8486493bf02d9bda' },
  ],
  license: { name: 'LICENSE', url: 'https://raw.githubusercontent.com/notofonts/noto-cjk/Sans2.004/LICENSE',
    sha256: '6a73f9541c2de74158c0e7cf6b0a58ef774f5a780bf191f2d7ec9cc53efe2bf2' },
}
const run = (command, args, options = {}) => execFileSync(command, args, { stdio: 'inherit', ...options })
const sha256 = (file) => createHash('sha256').update(readFileSync(file)).digest('hex')
const fetchOnce = (file, url) => { if (!existsSync(file)) run('curl', ['-fL', '-o', file, url]) }
const gzip = (from, to) => writeFileSync(to, gzipSync(readFileSync(from), { level: 9 }))

const gnupg = join(work, 'gnupg')
mkdirSync(gnupg, { recursive: true, mode: 0o700 })
for (const { app, version, build, sha256: want } of engines) {
  const dl = join(work, 'dl', app)
  mkdirSync(dl, { recursive: true })
  const zip = `${app}-web-${version}.zip`
  for (const file of [zip, 'SHA256SUMS.txt', 'SHA256SUMS.txt.asc', 'release-signing-key.asc']) {
    fetchOnce(join(dl, file), `https://github.com/storytold/${app}/releases/download/v${version}/${file}`)
  }
  if (sha256(join(dl, zip)) !== want) throw new Error(`${zip} doesn't match its SHA-256`)
  const sums = readFileSync(join(dl, 'SHA256SUMS.txt'), 'utf8')
  if (!sums.split('\n').some((line) => line.trim() === `${want}  ${zip}` || line.trim() === `${want} *${zip}`)) {
    throw new Error(`${zip} isn't in its release's SHA256SUMS.txt with this SHA-256`)
  }
  run('gpg', ['--homedir', gnupg, '--quiet', '--import', join(dl, 'release-signing-key.asc')], { stdio: 'ignore' })
  const status = execFileSync('gpg', ['--homedir', gnupg, '--status-fd', '1', '--verify', join(dl, 'SHA256SUMS.txt.asc'), join(dl, 'SHA256SUMS.txt')],
    { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'], env: { ...process.env, LANG: 'C' } })
  const valid = /^\[GNUPG:\] VALIDSIG \S+ .* ([0-9A-F]{40})$/mu.exec(status)?.[1]
  if (!/^\[GNUPG:\] GOODSIG /mu.test(status) || valid !== releaseKey) throw new Error(`${app} ${version}: SHA256SUMS.txt isn't signed by the Craft release key`)

  const unpacked = join(work, 'unpacked', app)
  rmSync(unpacked, { recursive: true, force: true })
  mkdirSync(unpacked, { recursive: true })
  run('unzip', ['-q', join(dl, zip), '-d', unpacked])
  const from = join(unpacked, `${app}-web-${version}`)
  const target = join(vendor, `${app}-web-${version}`)
  rmSync(target, { recursive: true, force: true })
  mkdirSync(join(target, 'licenses'), { recursive: true })
  // The glue module and the snippet it imports as published; the
  // WebAssembly compressed; the licenses, the notice and the list of the
  // fonts and other material each build carries. The page, the icon, the
  // hosting notes and the sample server headers stay out: the app has its own.
  cpSync(join(from, `${app}-web-${build}.js`), join(target, `${app}-web-${build}.js`))
  cpSync(join(from, 'snippets'), join(target, 'snippets'), { recursive: true })
  gzip(join(from, `${app}-web-${build}_bg.wasm`), join(target, `${app}-web-${build}_bg.wasm.gz`))
  for (const file of ['LICENSE-APACHE', 'LICENSE-MIT', 'NOTICE', 'ATTRIBUTION.md']) {
    if (existsSync(join(from, file))) cpSync(join(from, file), join(target, file))
  }
  for (const file of readdirSync(from).filter((name) => /^OFL-.+\.txt$/u.test(name))) cpSync(join(from, file), join(target, 'licenses', file))
  if (!readdirSync(join(target, 'licenses')).length) rmSync(join(target, 'licenses'), { recursive: true })
}

const fontDownloads = join(work, 'dl', 'fonts')
mkdirSync(fontDownloads, { recursive: true })
const fontTarget = join(vendor, fonts.folder)
rmSync(fontTarget, { recursive: true, force: true })
mkdirSync(fontTarget, { recursive: true })
for (const { name, url, sha256: want } of [...fonts.files, fonts.license]) {
  fetchOnce(join(fontDownloads, name), url)
  if (sha256(join(fontDownloads, name)) !== want) throw new Error(`${name} doesn't match its SHA-256`)
}
for (const { name } of fonts.files) gzip(join(fontDownloads, name), join(fontTarget, `${name}.gz`))
cpSync(join(fontDownloads, fonts.license.name), join(fontTarget, 'LICENSE'))
console.log(`Craft engines and fonts written to ${vendor}`)
