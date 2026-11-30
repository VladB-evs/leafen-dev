import { errorField } from "@/lib/errorField";
import { uploadWorkspaceFile, type UploadWorkspaceFileOptions } from "@/lib/storage";

/**
 * A file for a database row's files property. It goes up for the page that
 * holds the database, which a row made a moment ago and not yet saved still
 * names; refused there, as for someone the row alone is shared with, it is
 * asked again for the row's own page, whose sharing the server reads for an
 * upload as for an edit of the row (product_file_upload_scope.go).
 */
export async function uploadDatabaseRowFile(file: File, target: {
  workspaceId: string;
  /** The page holding the row's database. */
  containerPageId: string;
  rowId: string;
  databaseId: string;
  propertyId: string;
}, options: UploadWorkspaceFileOptions = {}) {
  const { workspaceId, containerPageId, rowId, databaseId, propertyId } = target;
  try {
    return await uploadWorkspaceFile(file, "database/files", { workspaceId, pageId: containerPageId, databaseId, propertyId }, options);
  } catch (error) {
    const status = errorField(error, "status");
    if (!rowId || rowId === containerPageId || options.signal?.aborted || (status !== 403 && status !== 404)) throw error;
    return uploadWorkspaceFile(file, "database/files", { workspaceId, pageId: rowId, databaseId, propertyId }, options);
  }
}
