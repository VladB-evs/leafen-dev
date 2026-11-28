#!/usr/bin/env node

// Writes the release's checksum file, SHA256SUMS, uploaded beside the files
// it lists (docs/development.md, "Release builds"): one line for each file,
// its SHA-256 and its name as the release carries it, in the format of
// `sha256sum` and `shasum -a 256`, so a downloaded file is checked with
// `sha256sum --check --ignore-missing SHA256SUMS` (on macOS `shasum -a 256
// --check --ignore-missing SHA256SUMS`) in the folder that holds it.
//
//	node scripts/release-checksums.mjs [--out SHA256SUMS] <file>...
//
// The files are the release's, from wherever they were made (dist/desktop,
// the catalog's folder). Two files of one name are refused, as the release
// can't carry both, and so is the checksum file itself.

import { createHash } from 'node:crypto'
import { createReadStream, mkdirSync, statSync, writeFileSync } from 'node:fs'
import { basename, dirname, resolve } from 'node:path'

const args = process.argv.slice(2)
let out = 'SHA256SUMS'
const files = []
for (let i = 0; i < args.length; i++) {
  if (args[i] === '--out') {
    out = args[++i]
    if (!out) fail('--out needs a file')
  } else if (args[i] === '--help' || args[i] === '-h') {
    console.log('Usage: node scripts/release-checksums.mjs [--out SHA256SUMS] <file>...')
    process.exit(0)
  } else if (args[i].startsWith('--')) {
    fail(`unknown option ${args[i]}`)
  } else {
    files.push(args[i])
  }
}
if (files.length === 0) fail('name the release\'s files')

function fail(message) {
  console.error(`release-checksums: ${message}`)
  process.exit(2)
}

const byName = new Map()
for (const file of files) {
  const name = basename(file)
  if (!statSync(file, { throwIfNoEntry: false })?.isFile()) fail(`${file} is not a file`)
  if (resolve(file) === resolve(out)) fail(`${file} is the checksum file itself`)
  if (byName.has(name)) fail(`${byName.get(name)} and ${file} have one name, ${name}`)
  // A name the format can't carry on one line, or one a shell would read
  // otherwise, stays out of the release.
  if (!/^[A-Za-z0-9._+-]+$/u.test(name)) fail(`${name} is not a plain file name`)
  byName.set(name, file)
}

const sha256 = (file) => new Promise((done, failed) => {
  const hash = createHash('sha256')
  createReadStream(file).on('data', (chunk) => hash.update(chunk)).on('error', failed).on('end', () => done(hash.digest('hex')))
})

const names = [...byName.keys()].sort()
const lines = []
for (const name of names) lines.push(`${await sha256(byName.get(name))}  ${name}`)
mkdirSync(dirname(resolve(out)), { recursive: true })
writeFileSync(out, `${lines.join('\n')}\n`)
console.log(`${out}: ${names.length} files`)
for (const line of lines) console.log(`  ${line}`)
