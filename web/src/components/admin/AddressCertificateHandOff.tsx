import { useState } from "react";
import { useTranslation } from "react-i18next";
import { request } from "@/apiTransport";
import { makeAgentConnectionText } from "@/lib/agentConnectionText";
import { copyText } from "@/lib/copyText";
import { ownDomainPrompt } from "@/components/remoteAccess/ownDomainPrompt";
import type { ServerReach } from "@/components/remoteAccess/remoteAddressPrompt";
import type { Session } from "@/types";
import styles from "./AdministratorSettingsPage.module.css";
import type { AddressCertificateStatus } from "./AdministratorTunnelCertificate";

/**
 * "에이전트에게 맡기기" under HTTPS › "리펜이 인증서 받기": the two steps left
 * — the domain's DNS record and the router's port forward — go to the
 * person's agent as one text (ownDomainPrompt.ts) with what the server
 * measured as it is pressed (its public and local addresses, the port, what
 * the router's outside address tells), joined to a connection code so the
 * agent connects and finishes with leafen_remote_access itself; the person
 * only logs in to the router and the DNS provider. Where a code can't be
 * made, the text says to connect first, as the address window's does.
 */
export function AddressCertificateHandOff({ session, status, address }: {
  session: Session;
  status: AddressCertificateStatus | null;
  /** The address typed, the domain the steps are for. */
  address: string;
}) {
  const { t } = useTranslation(["serverConsole", "workspaceSettingsDialog"]);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState(false);
  async function handToAgent() {
    setBusy(true);
    try {
      const reach = await request<ServerReach>("/admin/tunnel/reach?fresh=1", { method: "GET" }, session).catch(() => null);
      // An address served already keeps the port it has.
      const served = status?.mode === "address" && status.addressCertificate === "automatic" && status.addressForwardPort;
      const facts = reach?.ownDomain && served ? { ...reach.ownDomain, port: status.addressForwardPort ?? reach.ownDomain.port, portHolder: undefined }
        : reach?.ownDomain;
      let domain = "";
      try {
        domain = address.trim() ? new URL(address.trim()).hostname : "";
      } catch {
        domain = "";
      }
      const task = ownDomainPrompt(t, facts, { domain, issuer: status?.addressIssuer });
      const connection = await makeAgentConnectionText(session, {
        workspaceId: "", clientName: t("workspaceSettingsDialog:agents.otherClientName"), publicAddress: "", startWith: task,
      }).catch(() => "");
      setCopied(await copyText(connection || `${t("serverConsole:remoteChoice.prompt.connectFirst")}\n\n${task}`));
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className={styles.tunnelAddress} data-tunnel-certificate-hand-off>
      <p className={styles.organizationMeta} role={copied ? "status" : undefined}>
        {t(copied ? "serverConsole:remoteChoice.handToAgentCopied" : "serverConsole:tunnel.certificateHandToAgentBody")}</p>
      <button type="button" className={styles.secondaryButton} disabled={busy} onClick={() => void handToAgent()} data-tunnel-certificate-hand-to-agent>
        {t("serverConsole:remoteChoice.handToAgent")}</button>
    </div>
  );
}
