import { useState } from "react";
import { syncFolderName, type SyncFolder } from "./deviceFolder";

/**
 * What a backup folder's field shows: while the focus is elsewhere, a folder
 * in one of the cloud drives found on this computer by its drive's name
 * ("OneDrive › Work", syncFolderName) and its path as the field's tip; with
 * the focus, its path, to read or change, as an address bar shows the whole
 * address once it is clicked. The path's user folder put the computer
 * account's name on every shared screen (C:\Users\<name>\OneDrive); nothing
 * the person does changes, and the restore command, which needs the path,
 * keeps it.
 */
export function useCloudFolderShown(folder: string, folders: readonly SyncFolder[]) {
  const [focused, setFocused] = useState(false);
  const name = focused ? null : syncFolderName(folder, folders);
  return {
    value: name ?? folder,
    title: name ? folder : undefined,
    onFocus: () => setFocused(true),
    onBlur: () => setFocused(false),
  };
}
