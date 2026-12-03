import type { ComponentProps, ReactNode } from "react";
import type { Session } from "@/types";
import { PageGuestBand } from "../page/PageGuestBand";
import { DatabaseRowArchiveBanner } from "./DatabaseRowArchiveBanner";

/**
 * The bands at the top of a database page's scroll, over its cover, as a
 * page's (PageView): a phone guest's band first (PageGuestBand — Notion's
 * Android app heads a guest's database page with it as it does a page,
 * seen 2026-12-02 on the Galaxy A90), then its trash band and its archive
 * band.
 */
export function RowPageHeadBands({ session, workspaceId, trashBanner, archive }: {
  session?: Session;
  workspaceId: string;
  trashBanner: ReactNode;
  archive: Omit<ComponentProps<typeof DatabaseRowArchiveBanner>, "workspaceId">;
}) {
  return (
    <>
      {session ? <PageGuestBand session={session} workspaceId={workspaceId} /> : null}
      {trashBanner}
      <DatabaseRowArchiveBanner {...archive} workspaceId={workspaceId} />
    </>
  );
}
