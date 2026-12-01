// An agent beside the people in the walks: it is given a key by the server
// program's own command, as a person's yes passes it on (leafen connect
// --approved), writes what a walk needs through the API — many blocks, many
// rows — and reads back what the server holds, through the API and through
// MCP, apart from any browser's own copy.

import { execFile } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { setTimeout as delay } from 'node:timers/promises'

const commandWait = 90_000
const requestWait = 120_000
// The most operations one content change carries.
const operationsAtOnce = 1000

function leafen(server, args) {
  return new Promise((done, failed) => {
    execFile(server.program, ['--dir', server.data, ...args], { env: server.environment, timeout: commandWait },
      (error, stdout, stderr) => (error ? failed(new Error(`leafen ${args.join(' ')}: ${error.message}\n${stdout}${stderr}`)) : done(stdout)))
  })
}

/** Connects an agent on this computer with its person's yes: its key, its MCP address and the first workspace. */
export async function connectAgent(server, name = 'Browser walk agent') {
  for (let attempt = 1; ; attempt += 1) {
    try {
      const answer = JSON.parse(await leafen(server, ['connect', '--name', name, '--approved', '--json']))
      if (answer.status !== 'connected' || !answer.key || !answer.workspaceIds?.length) throw new Error(`connect answered ${answer.status}`)
      return { server, key: answer.key, mcpUrl: answer.mcpUrl, workspaceId: answer.workspaceIds[0] }
    } catch (error) {
      // The first administrator's workspace may still be being listed just after the first run.
      if (attempt >= 10 || !/still being listed/u.test(String(error))) throw error
      await delay(1_000)
    }
  }
}

/** Calls the API as the agent and answers its JSON; an answer of 400 or more throws with what the server said. */
export async function api(agent, method, path, body) {
  const response = await fetch(`${agent.server.origin}/api/leafen/v1${path}`, {
    method,
    headers: { authorization: `Bearer ${agent.key}`, ...(body === undefined ? {} : { 'content-type': 'application/json' }) },
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    signal: AbortSignal.timeout(requestWait),
  })
  const text = await response.text()
  if (response.status >= 400) throw new Error(`${method} ${path} answered ${response.status}: ${text.slice(0, 500)}`)
  return text ? JSON.parse(text) : null
}

/** Makes a page in the agent's workspace and answers its id. */
export async function makePage(agent, title) {
  const answer = await api(agent, 'POST', '/pages', { requestId: `e2e-page-${randomUUID()}`, workspaceId: agent.workspaceId, title })
  return answer.page.id
}

// A position that sorts as text in the order given.
const place = (index) => `a${String(index).padStart(6, '0')}`

/**
 * Puts blocks at the end of a page, in changes of up to a thousand: each
 * { type, text } a block of that kind holding the text. Answers their ids.
 */
export async function addBlocks(agent, pageId, blocks, from = 0) {
  const ids = []
  for (let start = 0; start < blocks.length; start += operationsAtOnce) {
    const batch = blocks.slice(start, start + operationsAtOnce).map((block, offset) => ({ ...block, id: randomUUID(), index: from + start + offset }))
    ids.push(...batch.map(({ id }) => id))
    await api(agent, 'POST', `/pages/${pageId}/content-graph/mutations`, {
      mutationId: `e2e-blocks-${randomUUID()}`,
      operations: batch.map(({ id, type, index, content }) => ({ kind: 'upsertBlock', block: {
        id, parentId: null, afterId: null, position: place(index), type, content: content ?? {},
      } })),
      textUpdates: batch.filter(({ text }) => text).map(({ id, text }) => ({ blockId: id, spans: [{ text }] })),
    })
  }
  return ids
}

/**
 * Puts a table database in a page: a title column and the columns given
 * ({ name, type }), then its rows, in changes of up to a thousand, each row
 * the values by column name. Answers the ids of the source, the columns by
 * name, and the rows in order.
 */
export async function addDatabase(agent, pageId, { title, columns, rows }) {
  const block = randomUUID(), source = randomUUID(), view = randomUUID()
  const columnIds = Object.fromEntries([['Name', randomUUID()], ...columns.map(({ name }) => [name, randomUUID()])])
  const types = Object.fromEntries([['Name', 'title'], ...columns.map(({ name, type }) => [name, type])])
  await api(agent, 'POST', `/pages/${pageId}/content-graph/mutations`, {
    mutationId: `e2e-database-${block}`,
    operations: [
      { kind: 'upsertBlock', block: { id: block, parentId: null, afterId: null, position: 'z', type: 'inline_database',
        content: { dataSourceId: source, viewId: view } } },
      { kind: 'upsertDataSource', dataSource: { id: source, title } },
      { kind: 'upsertView', view: { id: view, dataSourceId: source, type: 'table', name: 'Table', position: 'a0', config: { rowOrder: [] } } },
      ...Object.entries(columnIds).map(([name, id], index) => ({ kind: 'upsertProperty', property: {
        id, dataSourceId: source, type: types[name], name, position: place(index), config: {},
      } })),
    ],
  })
  const rowIds = []
  for (let start = 0; start < rows.length; start += operationsAtOnce) {
    const batch = rows.slice(start, start + operationsAtOnce).map((values, offset) => ({ values, id: randomUUID(), index: start + offset }))
    rowIds.push(...batch.map(({ id }) => id))
    await api(agent, 'POST', `/pages/${pageId}/content-graph/mutations`, {
      mutationId: `e2e-rows-${randomUUID()}`,
      operations: batch.map(({ id, index, values }) => ({ kind: 'upsertRow', row: {
        id, dataSourceId: source, subitemParentId: null, position: place(index),
        values: Object.fromEntries(Object.entries(values).map(([name, value]) => [columnIds[name], { type: types[name], value }])),
      } })),
    })
  }
  return { sourceId: source, columnIds, rowIds }
}

/** How many rows a database holds, as its query counts them. */
export async function countRows(agent, pageId, sourceId) {
  const answer = await api(agent, 'POST', `/pages/${pageId}/database-query`, {
    dataSourceId: sourceId, sorts: [], subitemScope: 'all', archiveScope: 'active', timeZone: 'UTC', limit: 1, countOnly: true,
  })
  return answer.total
}

/** A database's rows as its query answers them, the first `limit` in order: each row's values by column id. */
export async function readRows(agent, pageId, sourceId, limit = 50) {
  const answer = await api(agent, 'POST', `/pages/${pageId}/database-query`, {
    dataSourceId: sourceId, sorts: [], subitemScope: 'all', archiveScope: 'active', timeZone: 'UTC', limit, countOnly: false,
  })
  return answer.rows.map((row) => ({ id: row.id, values: Object.fromEntries(Object.entries(row.values).map(([id, cell]) => [id, cell.value])) }))
}

// One request to the server's MCP, answered as JSON or as one server-sent event.
async function mcpRequest(agent, session, message) {
  const response = await fetch(agent.mcpUrl, {
    method: 'POST',
    headers: { authorization: `Bearer ${agent.key}`, 'content-type': 'application/json', accept: 'application/json, text/event-stream',
      ...(session ? { 'mcp-session-id': session } : {}) },
    body: JSON.stringify(message),
    signal: AbortSignal.timeout(requestWait),
  })
  const text = await response.text()
  if (response.status >= 400) throw new Error(`MCP ${message.method} answered ${response.status}: ${text.slice(0, 300)}`)
  const json = (response.headers.get('content-type') ?? '').includes('text/event-stream')
    ? text.split('\n').filter((line) => line.startsWith('data:')).map((line) => line.slice(5).trim()).find(Boolean)
    : text
  return { session: response.headers.get('mcp-session-id') ?? session, answer: json ? JSON.parse(json) : null }
}

/** Calls one of the server's MCP tools as the agent and answers its result: structuredContent, content and isError. */
export async function callTool(agent, name, args) {
  const opened = await mcpRequest(agent, null, { jsonrpc: '2.0', id: 1, method: 'initialize',
    params: { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: 'leafen-e2e', version: '1' } } })
  await mcpRequest(agent, opened.session, { jsonrpc: '2.0', method: 'notifications/initialized' })
  const { answer } = await mcpRequest(agent, opened.session, { jsonrpc: '2.0', id: 2, method: 'tools/call', params: { name, arguments: args } })
  if (answer?.error) throw new Error(`${name} failed: ${JSON.stringify(answer.error).slice(0, 300)}`)
  return answer.result
}

/** Reads a page as the server holds it, through MCP's leafen_fetch: its title and its content as text. */
export async function readPageByMCP(agent, pageId) {
  const opened = await mcpRequest(agent, null, { jsonrpc: '2.0', id: 1, method: 'initialize',
    params: { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: 'leafen-e2e', version: '1' } } })
  await mcpRequest(agent, opened.session, { jsonrpc: '2.0', method: 'notifications/initialized' })
  const { answer } = await mcpRequest(agent, opened.session, { jsonrpc: '2.0', id: 2, method: 'tools/call',
    params: { name: 'leafen_fetch', arguments: { id: pageId } } })
  if (answer?.error || answer?.result?.isError) throw new Error(`leafen_fetch refused: ${JSON.stringify(answer).slice(0, 300)}`)
  return { title: answer.result.structuredContent.title, content: answer.result.structuredContent.content }
}
