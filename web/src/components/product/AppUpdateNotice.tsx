import { useEffect, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { X } from "@/icons/leafen";
import { desktopUpdater, type DesktopUpdaterState } from "@/lib/desktopUpdater";
import { packagedWindows } from "@/lib/desktopMenuCommands";
import { isPackagedClient } from "@/lib/packagedClient";
import styles from "../admin/BackupFailureNotice.module.css";

/** A newer version: fetched and ready on a Mac, out for the person to install on the Windows zip. */
type Version = { version: string; security: boolean };
type RolledBack = { version: string };
/** A newer version a Mac app can't switch to where it runs: from its disk image or a translocated copy ("read-only"), or in a folder this user can't change ("locked"). */
type Unswitchable = Version & { place: "read-only" | "locked" };

/** A security release the app's own server found (its daily check), which the app's band speaks for. */
export type OwnServerSecurityRelease = { version: string };

async function callUpdater<T>(method: string, ...args: unknown[]): Promise<T> {
  const { Call } = await import("@wailsio/runtime");
  return Call.ByName(`main.Updater.${method}`, ...args) as Promise<T>;
}

/**
 * The desktop app's band about its own update (2026-10-17): on a Mac a newer
 * version fetched and checked says a restart switches to it, a security one
 * more plainly, and the band goes when updating is turned off; a version that
 * didn't come up and was rolled back says so once. The Windows zip installs
 * nothing by itself (2026-11-17): a newer version out says so with its
 * download page — the Microsoft Store or the new zip — until the person
 * closes it for this run. A Mac app that can't switch versions where it runs
 * (opened from its disk image, or in a folder its user can't change) fetches
 * nothing and says so instead, until closed for this run: move it to
 * Applications, or take the new version from its download page. Nothing
 * shows in a browser or on a phone.
 *
 * On the app's own server a security release that server found is this
 * band's to say, in place of the server's band (useProductTopNotice), with a
 * button that does what this install can: the Mac app downloads it now and
 * then offers the restart, the zip opens its download page, a store's app
 * opens its page in the store, which updates it once it has the version —
 * so the band never asks for an update the store can't give yet — and an app
 * whose updating is off opens the update settings, where its switch is.
 * `urgent` says the band is about a security release, which comes before
 * the bands that only advise.
 */
export function useAppUpdateNotice(ownServerSecurity: OwnServerSecurityRelease | null, openUpdates: () => void): { notice: ReactNode; urgent: boolean } {
  const { t } = useTranslation("app");
  const [updater, setUpdater] = useState<DesktopUpdaterState | null>(null);
  const [staged, setStaged] = useState<Version | null>(null);
  const [available, setAvailable] = useState<Version | null>(null);
  const [dismissed, setDismissed] = useState<string | null>(null);
  const [rolledBack, setRolledBack] = useState<RolledBack | null>(null);
  const [unswitchable, setUnswitchable] = useState<Unswitchable | null>(null);
  const [restarting, setRestarting] = useState(false);
  const [fetching, setFetching] = useState(false);

  // Only the desktop app updates: a browser loads its server's version, a
  // phone app comes from its store.
  useEffect(() => {
    if (!isPackagedClient() || /Android|iPhone|iPad/u.test(navigator.userAgent)) return undefined;
    let live = true;
    const stops: Array<() => void> = [];
    const follow = <T extends Version>(event: string, set: (value: T | null) => void) => {
      void import("@wailsio/runtime").then(({ Events }) => {
        if (!live) return;
        stops.push(Events.On(event, (said: { data: unknown }) => {
          const value = (Array.isArray(said.data) ? said.data[0] : said.data) as T | null;
          set(value?.version ? value : null);
        }));
      }, () => undefined);
    };
    void desktopUpdater.state().then((state) => {
      if (!live) return;
      setUpdater(state);
      // A store's app has nothing of its own to fetch, keep or say.
      if (state.store) return;
      if (state.manual) {
        if (!state.enabled) return;
        void callUpdater<Version | null>("Available").then((value) => { if (live && value?.version) setAvailable(value); }, () => undefined);
        follow("leafen:update-available", setAvailable);
        return;
      }
      void callUpdater<Version | null>("Staged").then((value) => { if (live && value?.version) setStaged(value); }, () => undefined);
      void callUpdater<Unswitchable | null>("Unswitchable").then((value) => { if (live && value?.version) setUnswitchable(value); }, () => undefined);
      follow<Unswitchable>("leafen:update-unswitchable", setUnswitchable);
      const takeRolledBack = () => {
        void callUpdater<RolledBack | null>("TakeRolledBack").then((value) => { if (live && value?.version) setRolledBack(value); }, () => undefined);
      };
      takeRolledBack();
      // A ready version the app gave up on as it started (its switch
      // couldn't happen) goes, and the band says so at once.
      follow("leafen:update-staged", (value) => {
        setStaged(value);
        if (!value) takeRolledBack();
      });
    }, () => undefined);
    return () => { live = false; stops.forEach((stop) => stop()); };
  }, []);

  const dismiss = (version: string) => (
    <button type="button" className={styles.dismiss} onClick={() => setDismissed(version)}
      aria-label={t("appUpdate.dismiss")} title={t("appUpdate.dismiss")}>
      <X size="regular" aria-hidden="true" />
    </button>
  );

  if (rolledBack) {
    const text = t("appUpdate.rolledBack", { version: rolledBack.version });
    return { urgent: false, notice: (
      <div className={styles.suggestion} role="status" data-app-update-rolled-back>
        <span className={styles.text} title={text}>{text}</span>
        <button type="button" className={styles.dismiss} onClick={() => setRolledBack(null)}
          aria-label={t("appUpdate.dismiss")} title={t("appUpdate.dismiss")}>
          <X size="regular" aria-hidden="true" />
        </button>
      </div>
    ) };
  }
  if (unswitchable && unswitchable.version !== dismissed) {
    const text = t(unswitchable.place === "read-only" ? "appUpdate.moveToApplications" : "appUpdate.folderLocked", { version: unswitchable.version });
    return { urgent: unswitchable.security, notice: (
      <div className={unswitchable.security ? styles.notice : styles.suggestion} role="status" data-app-update={`unswitchable-${unswitchable.place}`}>
        <span className={styles.text} title={text}>{text}</span>
        {unswitchable.place === "locked" && (
          <button type="button" className={unswitchable.security ? styles.action : styles.suggestionAction}
            onClick={() => { void callUpdater("OpenDownload").catch(() => undefined); }}>
            {t("appUpdate.openDownload")}
          </button>
        )}
        {dismiss(unswitchable.version)}
      </div>
    ) };
  }
  if (available && available.version !== dismissed) {
    const text = t(available.security ? "appUpdate.securityAvailable" : "appUpdate.available", { version: available.version });
    return { urgent: available.security, notice: (
      <div className={available.security ? styles.notice : styles.suggestion} role="status"
        data-app-update={available.security ? "security-available" : "available"}>
        <span className={styles.text} title={text}>{text}</span>
        <button type="button" className={available.security ? styles.action : styles.suggestionAction}
          onClick={() => { void callUpdater("OpenDownload").catch(() => undefined); }}>
          {t("appUpdate.openDownload")}
        </button>
        {dismiss(available.version)}
      </div>
    ) };
  }
  if (staged) {
    const text = t(staged.security ? "appUpdate.securityReady" : "appUpdate.ready", { version: staged.version });
    return { urgent: staged.security, notice: (
      <div className={staged.security ? styles.notice : styles.suggestion} role="status" data-app-update={staged.security ? "security" : "ready"}>
        <span className={styles.text} title={text}>{text}</span>
        <button type="button" className={staged.security ? styles.action : styles.suggestionAction} disabled={restarting}
          onClick={() => { setRestarting(true); void callUpdater("RestartNow").catch(() => setRestarting(false)); }}>
          {t("appUpdate.restart")}
        </button>
      </div>
    ) };
  }
  if (!ownServerSecurity || !updater) return { notice: null, urgent: false };
  const version = ownServerSecurity.version;
  // The same version this app can't switch to, its band closed for this run.
  if (unswitchable?.version === version) return { notice: null, urgent: false };
  const updateNow = () => callUpdater("UpdateNow").catch(() => undefined);
  if (updater.store) {
    // The store updates its app when it has the version; until then the
    // band says that rather than asking for an update, and closes for this run.
    if (version === dismissed) return { notice: null, urgent: false };
    const store = packagedWindows() ? "Microsoft Store" : "App Store";
    const text = t("appUpdate.storeSecurity", { version, store });
    return { urgent: true, notice: (
      <div className={styles.notice} role="status" data-app-update="store-security">
        <span className={styles.text} title={text}>{text}</span>
        <button type="button" className={styles.action} onClick={() => { void updateNow(); }}>{t("appUpdate.openStore", { store })}</button>
        {dismiss(version)}
      </div>
    ) };
  }
  if (updater.manual) {
    // The zip, before its own look has found the version: the button looks
    // now and opens the download page.
    if (version === dismissed) return { notice: null, urgent: false };
    const text = t("appUpdate.securityAvailable", { version });
    return { urgent: true, notice: (
      <div className={styles.notice} role="status" data-app-update="security-available">
        <span className={styles.text} title={text}>{text}</span>
        <button type="button" className={styles.action} onClick={() => { void updateNow(); }}>{t("appUpdate.openDownload")}</button>
        {dismiss(version)}
      </div>
    ) };
  }
  if (!updater.enabled) {
    const text = t("appUpdate.securityOff", { version });
    return { urgent: true, notice: (
      <div className={styles.notice} role="status" data-app-update="security-off">
        <span className={styles.text} title={text}>{text}</span>
        <button type="button" className={styles.action} onClick={openUpdates}>{t("appUpdate.openSettings")}</button>
      </div>
    ) };
  }
  // The Mac app before its own look has fetched the version: the button
  // fetches it now, and the band then offers the restart (leafen:update-staged).
  const text = t("appUpdate.securityOut", { version });
  return { urgent: true, notice: (
    <div className={styles.notice} role="status" data-app-update="security-out">
      <span className={styles.text} title={text}>{text}</span>
      <button type="button" className={styles.action} disabled={fetching}
        onClick={() => { setFetching(true); void updateNow().finally(() => setFetching(false)); }}>
        {t(fetching ? "appUpdate.fetching" : "appUpdate.fetch")}
      </button>
    </div>
  ) };
}
