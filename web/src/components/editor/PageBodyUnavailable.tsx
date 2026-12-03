import { useTranslation } from "react-i18next";
import { useAddressNotLeafen } from "@/lib/addressNotLeafen";

/**
 * What a page says in place of a body it couldn't read: that it opens once
 * the connection is back — or, at an address that no longer reaches Leafen
 * (a quick tunnel's, gone as Leafen started again at another), that it won't
 * come back here, and the band at the top takes the new address. Under that
 * band "it opens once the connection is back" read as a wait that never ends
 * (2026-12-02). A page's own body (EditorSurface) and a database page's
 * (RowPageUnavailable) say it alike.
 */
export function PageBodyUnavailable({ className }: { className: string }) {
  const { t } = useTranslation("editor");
  const gone = useAddressNotLeafen();
  return (
    <p className={className} data-page-body-unavailable={gone ? "address-gone" : ""}>
      {t(gone ? "content.pageBodyAddressGone" : "content.pageBodyUnavailable")}
    </p>
  );
}
