/**
 * The files a paste brings when they are what it brings: files with no
 * words beside them, or beside plain words alone (a file copied in Finder
 * brings its name) or rich text without words (a picture copied from a page
 * brings its <img>). Words in rich text are the paste, the files with them
 * left out: a copy from Word or Excel brings a picture of itself, which the
 * browser hands over as a file. A page's line makes the files file blocks
 * and a comment's box its files (CommentRichField).
 */
export function pastedFiles(data: DataTransfer): File[] {
  const files = Array.from(data.files ?? []);
  if (files.length === 0) return files;
  return !data.types.includes("text/html") || !data.getData("text/plain").trim() ? files : [];
}
