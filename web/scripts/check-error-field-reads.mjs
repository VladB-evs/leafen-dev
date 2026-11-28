#!/usr/bin/env node

// A failure's fields — its code, status, causeKey, message — are read with
// errorField (src/lib/errorField.ts), which a field that throws as it is
// read (a getter's, a proxy's) can't fail: read as they are, such a failure
// made the error's own presentation throw its private words where a plain
// sentence and a reference belonged. This refuses the two raw ways: a caught
// failure cast to a shape and its field taken (`(error as { code?: unknown }
// | null)?.code`, `const failure = caught as { status?: unknown }`), and
// Reflect.get on one outside errorField.ts.

import { readdirSync, readFileSync, statSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { relativeSlashPath } from '../../scripts/source-paths.mjs'

const webRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const sourceRoot = join(webRoot, 'src')
const READER = 'src/lib/errorField.ts'
// A module that keeps the same safe reader written in it, and why.
const OWN_READER = new Map([
  ['src/lib/sharedPageErrors.ts', 'a shared page\'s failure kinds, a module that imports nothing'],
])

// The names a caught failure goes by here.
const FAILURE = String.raw`(?:error|err|failure|failed|caught|cause|reason|refused|thrown|rejection|\w+Error)`
const RAW = [
  new RegExp(String.raw`\b${FAILURE}\s+as\s+\{`, 'u'),
  new RegExp(String.raw`Reflect\.get\(\s*(?:Object\(\s*)?${FAILURE}\b`, 'u'),
]

function sourceFiles(directory) {
  const files = []
  for (const name of readdirSync(directory)) {
    const path = join(directory, name)
    if (statSync(path).isDirectory()) {
      if (name !== 'locales' && name !== 'node_modules') files.push(...sourceFiles(path))
    } else if (/\.(ts|tsx)$/u.test(name) && !/\.(test|spec)\.tsx?$/u.test(name) && !name.endsWith('.d.ts')) {
      files.push(path)
    }
  }
  return files
}

const found = []
for (const path of sourceFiles(sourceRoot)) {
  const file = relativeSlashPath(webRoot, path)
  if (file === READER || OWN_READER.has(file)) continue
  readFileSync(path, 'utf8').split('\n').forEach((line, index) => {
    if (RAW.some((pattern) => pattern.test(line))) found.push(`${file}:${index + 1} ${line.trim()}`)
  })
}

if (found.length) {
  console.error(`A failure's field read as it is (${found.length}); read it with errorField (${READER}):\n${found.join('\n')}`)
  process.exit(1)
}
