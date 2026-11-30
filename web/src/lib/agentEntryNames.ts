// Leafen's entry in an agent's settings is named after the server, the same
// in every folder and on every computer, so rules, skills and allow lists
// that name its tools (mcp__leafen-maple-kdr__…) hold everywhere:
// leafen-<server>-<code>, its name in plain letters and its
// code (from the server's own ID, kept through backups, restores and moves),
// so two servers of one name differ — leafen-<code> when the name has no
// plain letters. Only where the settings hold that name already — another
// person's connection on the same computer account, an earlier one — does it
// go in beside it as leafen-<server>-<code>-<person>, the person named by the
// first word of their name in plain letters (else of their email, else their
// account). Nothing is numbered and nothing random goes in it. Each name
// keeps Claude's tool names, mcp__<entry>__<tool>, within 64 characters for
// every tool its entry lists, cutting the server's name alone: the server
// lists none longer than LONGEST_TOOL_NAME, an app's longer tool only through
// leafen_app_call. Leafen says the same (internal/app/agent_entry_names.go,
// agent_tool_name_room.go).

/** Claude's limit on a tool's name, and the longest a tool's name on Leafen's entry is (Leafen's own longest, notion-query-multiple-data-sources). */
const TOOL_NAME_LIMIT = 64;
const LONGEST_TOOL_NAME = 34;
/** What that leaves an entry's name: mcp__ + name + __ + tool. */
const ENTRY_NAME_ROOM = TOOL_NAME_LIMIT - "mcp__".length - "__".length - LONGEST_TOOL_NAME;
/** A person's part is at most this long, so with the code it always fits. */
const PERSON_ROOM = 12;

const cut = (name: string, room: number) => name.slice(0, Math.max(room, 0)).replace(/-+$/u, "");

/** The first run of plain letters and digits in text, lowercase, its accents left off. */
function latinWord(text: string): string {
  return /[a-z0-9]+/u.exec(text.normalize("NFD").toLowerCase().replace(/\p{Mn}+/gu, ""))?.[0] ?? "";
}

/**
 * The server's part of the names: its name in plain letters, as the server
 * makes it (serverLatinName in internal/app/server_name.go), none when it has
 * none, and the alias it was made with when it has no name.
 */
export function agentServerLatinName(server: { name: string; alias: string }): string {
  if (!server.name.trim()) return server.alias;
  return server.name.toLowerCase().replace(/[^a-z0-9]+/gu, "-").replace(/^-+|-+$/gu, "").slice(0, 30).replace(/-+$/u, "");
}

/**
 * The names Leafen's entry may take in an agent's settings, tried in order:
 * leafen-<server>-<code> (agentServerLatinName; the code lowercase), then,
 * with a person, leafen-<server>-<code>-<person>.
 */
export function agentEntryNames(serverName = "", serverCode = "", person = ""): string[] {
  const server = serverName.toLowerCase().replace(/[^a-z0-9-]+/gu, "").replace(/^-+|-+$/gu, "");
  const named = (tail: string) => {
    const part = cut(server, ENTRY_NAME_ROOM - "leafen".length - tail.length - 1);
    return part ? `leafen-${part}${tail}` : `leafen${tail}`;
  };
  const code = serverCode ? `-${serverCode.toLowerCase()}` : "";
  const word = cut(latinWord(person), PERSON_ROOM);
  return [named(code), ...(word ? [named(`${code}-${word}`)] : [])];
}
