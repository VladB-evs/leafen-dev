#!/usr/bin/env node

// Two translated sentences set one after another meet with the gap the first
// one's end calls for — a space in most languages, none after a full-width
// stop as Japanese and Chinese write them — which joinSentences gives
// (src/lib/sentenceGap.ts). A plain space between two translations, in a
// template (`${t("a")} ${t("b")}`) or in markup ({t("a")} {t("b")}), leaves
// "。 " in those languages.

import { readdirSync, readFileSync, statSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { relativeSlashPath } from '../../scripts/source-paths.mjs'

const webRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const sourceRoot = join(webRoot, 'src')

// A translation's call, then a plain space, then another's.
const JOINED = [/\$\{\s*t\([^`]*?\)\s*\} \$\{\s*t\(/u, /\{\s*t\([^{}]*?\)\s*\} \{\s*t\(/u]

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
  readFileSync(path, 'utf8').split('\n').forEach((line, index) => {
    if (JOINED.some((pattern) => pattern.test(line))) found.push(`${file}:${index + 1} ${line.trim()}`)
  })
}

if (found.length) {
  console.error(`Two translations joined by a plain space (${found.length}); join them with joinSentences (src/lib/sentenceGap.ts):\n${found.join('\n')}`)
  process.exit(1)
}
