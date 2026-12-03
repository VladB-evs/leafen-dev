import { TopBarOffline } from "@/components/page/TopBarOffline";
import css from "./FirstRunOffline.module.css";

/**
 * A lost connection over a first run's full-window screen (FirstRunLayer):
 * "오프라인" as the top bar says it, at the screen's top inline end — where
 * the bar's is, now under the screen — clear of the step's own buttons,
 * its tip and press the bar's. The notice at the window's foot stands under
 * every modal window (SyncStatusBadge.module.css), where it covered no
 * "나중에" any more but said nothing either; the screen showing it, the
 * notice keeps away as it does for the bar's (offlinePill.ts). It goes once
 * the connection is back, as the bar's does.
 */
export function FirstRunOffline() {
  return (
    <div className={css.mark} data-first-run-offline>
      <TopBarOffline active />
    </div>
  );
}
