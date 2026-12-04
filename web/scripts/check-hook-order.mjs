#!/usr/bin/env node

// React keeps a component's hooks by the order they are called in, so every
// render of it calls the same hooks in the same order. A hook called behind
// a value that can change between renders — `cond && useX()`, `useX() ||
// useY()`, a branch, a loop, after an early return — changes that order the
// moment the value flips, and React then throws or reads another hook's
// state (2026-12-03: a page's verification offer called a hook behind
// "touch screen" and "phone", and folding or splitting a tablet's screen
// broke the whole page into the error screen).
//
// So this check refuses, anywhere in web/src, a hook (a function named
// use + a capital, or React.use…) called on the right of && || ?? (or their
// assignments), in a branch of ?: or an if, in a case or catch clause,
// behind an optional chain, as a default value, in a loop, after a return
// earlier in the same component or hook, or in a function that is neither
// a component (a capital name, or one handed to memo or forwardRef) nor a
// hook (a use name) — a callback or the module itself. Call the hook first
// and put its value behind the condition; a function that isn't a hook takes
// a name without `use`.
//
// A component that a parent draws keyed by the same value its early return
// tests is drawn afresh when that value flips, so its hooks never change
// order: such a function is listed below with the reason; an entry that no
// longer matches a refused call fails the check too.

import { readdirSync, readFileSync, statSync } from 'node:fs'
import { dirname, join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const webRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const sourceRoot = join(webRoot, 'src')

// [file, function, why its hooks may sit after an early return].
const ALLOWED = [
  ['src/components/database/BoardView.tsx', 'GroupedBoardView',
    'BoardView draws it keyed by whether the board has a property to group by, the test its early return makes'],
]

function sourceFiles(directory) {
  const files = []
  for (const name of readdirSync(directory)) {
    const path = join(directory, name)
    if (statSync(path).isDirectory()) files.push(...sourceFiles(path))
    else if (/\.(ts|tsx)$/u.test(name) && !name.endsWith('.d.ts')) files.push(path)
  }
  return files
}

const isFunction = (node) => ts.isArrowFunction(node) || ts.isFunctionExpression(node) || ts.isFunctionDeclaration(node)
  || ts.isMethodDeclaration(node) || ts.isGetAccessorDeclaration(node) || ts.isSetAccessorDeclaration(node) || ts.isConstructorDeclaration(node)
const calleeName = (callee) => {
  if (ts.isIdentifier(callee)) return callee.text
  if (ts.isPropertyAccessExpression(callee) && ts.isIdentifier(callee.expression) && callee.expression.text === 'React') return callee.name.text
  return null
}
const HOOK = /^use[A-Z0-9]/u
const OWNS_HOOKS = /^(use[A-Z0-9]|[A-Z])/u
const SHORT_CIRCUITS = new Set([ts.SyntaxKind.AmpersandAmpersandToken, ts.SyntaxKind.BarBarToken, ts.SyntaxKind.QuestionQuestionToken,
  ts.SyntaxKind.AmpersandAmpersandEqualsToken, ts.SyntaxKind.BarBarEqualsToken, ts.SyntaxKind.QuestionQuestionEqualsToken])

// The name a function goes by: its own, the name it is bound to, or, handed
// to memo or forwardRef, the name that call is bound to.
function functionName(fn) {
  if ((ts.isFunctionDeclaration(fn) || ts.isFunctionExpression(fn) || ts.isMethodDeclaration(fn)) && fn.name && ts.isIdentifier(fn.name)) return fn.name.text
  let holder = fn.parent
  if (ts.isCallExpression(holder) && ['memo', 'forwardRef'].includes(calleeName(holder.expression))) {
    holder = holder.parent
    if (!(ts.isVariableDeclaration(holder) && ts.isIdentifier(holder.name))) return 'Component'
  }
  if ((ts.isVariableDeclaration(holder) || ts.isPropertyAssignment(holder)) && ts.isIdentifier(holder.name)) return holder.name.text
  return null
}

// Where a parent puts its child behind a condition or a loop, or null.
function guard(parent, child) {
  if (ts.isBinaryExpression(parent) && parent.right === child && SHORT_CIRCUITS.has(parent.operatorToken.kind)) return `on the right of ${parent.operatorToken.getText()}`
  if (ts.isConditionalExpression(parent) && parent.condition !== child) return 'in a branch of ?:'
  if (ts.isIfStatement(parent) && parent.expression !== child) return 'in a branch of an if'
  if (ts.isCaseClause(parent) || ts.isDefaultClause(parent)) return 'in a case of a switch'
  if (ts.isCatchClause(parent)) return 'in a catch clause'
  if ((ts.isCallExpression(parent) || ts.isPropertyAccessExpression(parent) || ts.isElementAccessExpression(parent))
    && parent.questionDotToken && parent.expression !== child) return 'behind an optional chain'
  if ((ts.isParameter(parent) || ts.isBindingElement(parent)) && parent.initializer === child) return 'as a default value'
  if (ts.isWhileStatement(parent) || ts.isDoStatement(parent) || (ts.isForStatement(parent) && parent.initializer !== child)
    || ((ts.isForOfStatement(parent) || ts.isForInStatement(parent)) && parent.expression !== child)) return 'in a loop'
  return null
}

function holdsReturn(node) {
  if (isFunction(node)) return false
  if (ts.isReturnStatement(node)) return true
  return ts.forEachChild(node, holdsReturn) ?? false
}

const failures = []
const allowedUsed = new Set()
for (const path of sourceFiles(sourceRoot)) {
  const text = readFileSync(path, 'utf8')
  if (!/\buse[A-Z0-9]/u.test(text)) continue
  const file = relative(webRoot, path)
  const source = ts.createSourceFile(path, text, ts.ScriptTarget.Latest, true, path.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS)
  const visit = (node) => {
    const hook = ts.isCallExpression(node) ? calleeName(node.expression) : null
    if (hook && HOOK.test(hook)) {
      let why = null
      let fn = null
      for (let child = node, parent = node.parent; parent; child = parent, parent = parent.parent) {
        if (isFunction(parent)) { fn = parent; break }
        why ??= guard(parent, child)
      }
      const name = fn ? functionName(fn) : null
      if (!why && !(name && OWNS_HOOKS.test(name))) why = fn ? 'in a function that is neither a component nor a hook' : 'outside any function'
      if (!why && fn.body && ts.isBlock(fn.body)) {
        let statement = node
        while (statement.parent !== fn.body) statement = statement.parent
        if (fn.body.statements.slice(0, fn.body.statements.indexOf(statement)).some(holdsReturn)) why = 'after an early return'
      }
      const allowed = why === 'after an early return' && ALLOWED.find(([allowedFile, allowedName]) => allowedFile === file && allowedName === name)
      if (allowed) allowedUsed.add(allowed)
      else if (why) {
        const { line } = source.getLineAndCharacterOfPosition(node.getStart(source))
        failures.push(`${file}:${line + 1}: ${hook} is called ${why}${name ? ` in ${name}` : ''}`)
      }
    }
    ts.forEachChild(node, visit)
  }
  visit(source)
}
for (const entry of ALLOWED) {
  if (!allowedUsed.has(entry)) failures.push(`${entry[0]}: ${entry[1]} is listed as allowed but calls no hook after an early return; remove its entry`)
}

if (failures.length) {
  process.stderr.write(`${failures.join('\n')}\n\nEvery render calls the same hooks in the same order: call the hook first and put its value behind the condition.\n`)
  process.exit(1)
}
