import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

// A place's map with no point yet opens on the city of the person's time
// zone, which needs no location permission and sends nothing anywhere. The
// city of each zone comes from the IANA time zone database (public domain):
// zone.tab's coordinates for every zone it lists, and each older name the
// database keeps as a link (tzdata.zi's "L" lines — "Asia/Calcutta", which
// browsers still answer for India, "US/Pacific") at its zone's city. Points
// are rounded to a tenth of a degree, about 11 km, as the map opens at a
// city's scale.
//
// Usage: node scripts/generate-zone-points.mjs [--from <zoneinfo dir>]
// The zoneinfo folder is the system's (/usr/share/zoneinfo) unless --from
// names another; it must hold zone.tab, tzdata.zi and +VERSION.

const productRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const outputPath = resolve(productRoot, 'web/src/components/database/zonePoints.json')

const args = process.argv.slice(2)
const fromIndex = args.indexOf('--from')
const zoneinfo = fromIndex >= 0 ? args[fromIndex + 1] : '/usr/share/zoneinfo'

// ISO 6709 as zone.tab writes it: ±DDMM±DDDMM or ±DDMMSS±DDDMMSS.
function coordinate(text, degreeDigits) {
  const sign = text[0] === '-' ? -1 : 1
  const digits = text.slice(1)
  const degrees = Number(digits.slice(0, degreeDigits))
  const minutes = Number(digits.slice(degreeDigits, degreeDigits + 2))
  const seconds = digits.length > degreeDigits + 2 ? Number(digits.slice(degreeDigits + 2, degreeDigits + 4)) : 0
  return sign * (degrees + minutes / 60 + seconds / 3600)
}

function rounded(value) {
  return Math.round(value * 10) / 10
}

const version = readFileSync(join(zoneinfo, '+VERSION'), 'utf8').trim()
const points = {}
for (const line of readFileSync(join(zoneinfo, 'zone.tab'), 'utf8').split('\n')) {
  if (!line || line.startsWith('#')) continue
  const [, place, zone] = line.split('\t')
  const match = /^([+-]\d{4,6})([+-]\d{5,7})$/u.exec(place ?? '')
  if (!zone || !match) continue
  points[zone] = [rounded(coordinate(match[1], 2)), rounded(coordinate(match[2], 3))]
}
for (const line of readFileSync(join(zoneinfo, 'tzdata.zi'), 'utf8').split('\n')) {
  const [kind, target, link] = line.trim().split(/\s+/u)
  if (kind === 'L' && link && !points[link] && points[target]) points[link] = points[target]
}

const sorted = Object.fromEntries(Object.entries(points).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)))
const text = `${JSON.stringify({ source: `IANA time zone database ${version}, zone.tab and its links (public domain)`, points: sorted })}\n`

writeFileSync(outputPath, text)
console.log(`wrote ${Object.keys(sorted).length} zones to ${outputPath}`)
