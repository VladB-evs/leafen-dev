// Formats the Go source a generator writes, as gofmt would.
//
// The source goes to gofmt in a file, not its stdin: fed through Node's
// spawnSync, a child's stdin now and then stays open, and gofmt waited for its
// end with the build until it was killed (2 hangs in 14,400 calls on Node
// 26.7; none from a file in 28,800). The gofmt is that of the Go release go.mod
// names, as the public CI's is, or the one on the path where go can't say; each
// run has a time limit, so nothing waits without end.
import { spawnSync } from 'node:child_process'
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const productRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const limit = 120_000
const quiet = { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'], timeout: limit, killSignal: 'SIGKILL' }
let found = ''

// go, asked in the module, switches to the release go.mod names where its own
// is older.
function gofmtProgram() {
  if (found) return found
  const root = spawnSync('go', ['env', 'GOROOT'], { ...quiet, cwd: productRoot })
  found = root.status === 0 && root.stdout.trim() ? join(root.stdout.trim(), 'bin', 'gofmt') : 'gofmt'
  return found
}

/** gofmt's result for a Go source: its status, the formatted source and what it said. */
export function gofmt(source) {
  const folder = mkdtempSync(join(tmpdir(), 'leafen-gofmt-'))
  try {
    const file = join(folder, 'generated.go')
    writeFileSync(file, source)
    const run = spawnSync(gofmtProgram(), [file], { ...quiet, maxBuffer: 64 << 20 })
    const stderr = run.error ? `gofmt: ${run.error.code === 'ETIMEDOUT' ? `did not finish in ${limit / 1000} s` : run.error.message}\n`
      : run.stderr.replaceAll(file, 'the generated source')
    return { status: run.status, stdout: run.stdout, stderr }
  } finally {
    rmSync(folder, { recursive: true, force: true })
  }
}
