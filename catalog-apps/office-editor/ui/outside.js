// The engines' ways out of the opened file, turned off in Leafen, where the
// file belongs to its page: their buttons to the makers' community, site and
// source (Discord, getartcraft.com, GitHub) go nowhere — the frame couldn't
// open them anyway, but nothing then tries —, a link in the document itself
// opens in a new tab once the person agrees, as Leafen asks for any app, and
// opening another file in the engine (File › Open, which would put it in
// place of this one and save it over the page's file) closes at once with a
// word on where files open. The engines' web builds have no other way out:
// no language packs or fonts to download, no sharing but their Export page,
// and Save hands the file to this page.

const makers = /^https?:\/\/(?:[a-z0-9-]+\.)*(?:discord\.gg|discord\.com|getartcraft\.com)(?:[/?#]|$)|^https?:\/\/github\.com\/storytold(?:[/?#]|$)/iu;
// What the engines' Open accepts: their documents' formats.
const documentFiles = /(^|,)\s*\.(docx|doc|odt|rtf|xlsx|xls|ods|csv|pptx|ppt|odp)\s*(,|$)/iu;

/** Turns the ways out off for the page's engine; `say` has the word on opening other files. */
export function keepInside(leafen, say) {
  window.open = (url) => {
    const address = String(url ?? "");
    if (/^https?:\/\//iu.test(address) && !makers.test(address)) leafen.openLink(address).catch(() => undefined);
    return null;
  };
  // The engines ask for a file to open in a small window of their own over the page.
  new MutationObserver(() => {
    const input = document.querySelector("#rfd-overlay input[type=file]");
    if (!input || !documentFiles.test(input.accept)) return;
    const buttons = [...document.querySelectorAll("#rfd-overlay button")];
    (buttons.find((button) => button.textContent.trim() === "Cancel") ?? buttons.at(-1))?.click();
    leafen.notice(say.openElsewhere).catch(() => undefined);
  }).observe(document.body, { childList: true, subtree: true });
}
