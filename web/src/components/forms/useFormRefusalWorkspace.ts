import { useEffect, useState } from "react";
import { readFormWorkspace } from "@/components/auth/usePageLoginWall";

/**
 * The workspace a members' form is for, read once the form refused someone
 * signed in (PublicFormView): its name, "" for a form of no workspace's
 * members (one not open, or no form at all), undefined while it is read.
 */
export function useFormRefusalWorkspace(token: string, refused: boolean) {
  const [read, setRead] = useState<{ token: string; name: string } | null>(null);
  useEffect(() => {
    if (!refused) return undefined;
    const controller = new AbortController();
    void readFormWorkspace(token, controller.signal)
      .then((workspace) => setRead({ token, name: workspace.name }))
      .catch(() => { if (!controller.signal.aborted) setRead({ token, name: "" }); });
    return () => controller.abort();
  }, [refused, token]);
  return refused && read?.token === token ? read.name : undefined;
}
