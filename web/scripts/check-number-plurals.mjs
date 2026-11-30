// A number set in an English line takes the plural its language gives it.
// i18next picks a plural form only for a key the code resolves with `count`,
// and a language with more forms than English (Arabic six; Russian, Polish,
// Czech and Ukrainian three or four) can write them only where English keeps
// the line as a plural family, `key_one` and `key_other`, for the translations
// to follow. A line written once with the number in it, "Hide {{n}}
// properties", reads "Hide 1 properties" in English and has one wrong form in
// those languages for most numbers.
//
// So a line whose `count` — the number the code hands i18next to choose a form
// by — stands before a word or a value is a member of a plural family, and so
// is a line whose number stands before the thing it counts under another name.
// A number standing alone after its label ("Search results ({{count}})",
// "Runs: {{count}}") agrees with no word and stays one line. A number under
// another name is told by that name (NUMBER_NAME) and the thing by the word or
// two after it ending as an English plural does ("{{max}} filters", "{{left}}
// more agent connections"). Within a family any placeholder may show the
// number (a formatted "2,000" beside the count the code passes). A line
// counting two things holds each count in a family of its own, set into it by
// the code ("{{wordsText}}, {{charactersText}}").
//
// NOT_A_COUNT holds the lines whose number names a place, not how many — a
// row's, a column's or an action's number — with why; an entry no line needs
// any more fails too, so the list holds only what it still excuses.
import { readdirSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const directory = join(dirname(fileURLToPath(import.meta.url)), '..', 'src', 'locales', 'en')
const PLURAL_FORM = /_(?:zero|one|two|few|many|other)$/u
const NUMBER_NAME = /^(?:n|num|number|max|min|limit|most|least|total|days|hours|minutes|seconds|weeks|months|years|words|chars|characters|pages|rows|blocks|files|comments|databases|people|groups|guests|calls|writes|requests|runs|bytes|ms|width|height|items|processed|read|chosen|done|left|others|expired|failed|copied|skipped|imported|remaining|waiting|shown|active|values|mentions|given|expected|here|there|on|size|used)$|Count$|Total$|^(?:num|max|min)[A-Z]/u
// A value, then at most two words, then the counted word: an English plural
// ("filters", "people") that is not a verb or a small word ending in s.
const COUNTED = /\{\{\s*([A-Za-z_$][\w$]*)\s*\}\}\s+(?:[a-z]+\s+){0,2}?(?!(?:is|has|was|does|as|its|this|less|across|always|sets|opens|plus|minus)\b)([A-Za-z]+s|people)\b/gu

const COUNT_BEFORE_WORD = /\{\{\s*count\s*\}\}\+?\s*(?:\p{L}|\{\{)/u

const NOT_A_COUNT = new Map([
  ['blockItem:simpleTable.rowHandle', 'the number names the row the handle acts on'],
  ['blockItem:simpleTable.columnHandle', 'the number names the column the handle acts on'],
  ['databaseView:actionMenuFor', 'the number names the action in its list'],
  ['serverConsole:apps.jobs.duration', '“ms” is a unit symbol that reads the same for any number'],
])

function lines(node, prefix, out) {
  for (const [key, value] of Object.entries(node)) {
    const id = prefix ? `${prefix}.${key}` : key
    if (value && typeof value === 'object') lines(value, id, out)
    else if (typeof value === 'string') out.push([id, value])
  }
  return out
}

const failures = []
const excused = new Set()
for (const file of readdirSync(directory).filter((name) => name.endsWith('.json') && !name.startsWith('_')).sort()) {
  const namespace = file.slice(0, -5)
  for (const [key, value] of lines(JSON.parse(readFileSync(join(directory, file), 'utf8')), '', [])) {
    if (PLURAL_FORM.test(key)) continue
    const id = `${namespace}:${key}`
    const counted = [...value.matchAll(COUNTED)].filter((match) => NUMBER_NAME.test(match[1]))
    const namesCount = COUNT_BEFORE_WORD.test(value)
    if (!counted.length && !namesCount) continue
    if (NOT_A_COUNT.has(id)) {
      excused.add(id)
      continue
    }
    const why = counted.length ? counted.map((match) => `{{${match[1]}}} counts “${match[2]}”`).join(', ') : 'its {{count}} counts the words after it'
    failures.push(`${id}: ${why} — make it ${key}_one/${key}_other with the code passing count: ${value.slice(0, 80)}`)
  }
}
for (const id of NOT_A_COUNT.keys()) {
  if (!excused.has(id)) failures.push(`${id}: listed in NOT_A_COUNT but no longer a line that counts — remove it from the list`)
}

if (failures.length) {
  console.error(`English lines that count with a number outside a plural family (${failures.length}):\n${failures.join('\n')}`)
  process.exit(1)
}
console.log(`Every English line that counts with a number is a plural family (${NOT_A_COUNT.size} lines name a place, not how many).`)
