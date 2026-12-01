import { request } from "@/apiTransport";
import {
  databaseDataSourceOperations,
  type DatabaseDeletedProperty,
  type DatabaseDeletedPropertyList,
  type DatabaseViewShownResponse,
} from "@/databaseDataSourceWire.generated";
import { newId } from "@/lib/ids";
import type { Session } from "@/types";

/**
 * Brings back a deleted property, with its values and its places in the
 * views. Undoing its deletion (`together`) brings back what the deletion took
 * along too — a Verification's Owner, an Owner's Verification — as Notion's
 * ⌘Z does, where restoring it from Deleted properties brings it alone (seen
 * 2026-11-30).
 */
export function restoreDatabaseProperty(session: Session, pageId: string, propertyId: string, together = false) {
  return request<unknown>(
    path(databaseDataSourceOperations.restoreProperty.path, { pageId, propertyId }),
    {
      method: databaseDataSourceOperations.restoreProperty.method,
      body: JSON.stringify({ requestId: newId(), ...(together ? { together: true } : {}) }),
    },
    session,
  );
}

/**
 * A data source's Verification and the Owner it names are a pair, as the
 * server marks each with the other (verificationPair): deleting either takes
 * the other along, as Notion's does once asked (seen 2026-11-30 in two tabs
 * at two times, in a wiki and in a database), so the screen takes both off
 * at once; undoing that deletion brings both back.
 */
type Paired = { id: string; verificationPair?: string };

/** The other of a property's pair among those shown: the one it names that names it back. */
export function verificationPartner<T extends Paired>(properties: readonly T[], id: string): T | undefined {
  const other = properties.find((property) => property.id === id)?.verificationPair;
  return other ? properties.find((property) => property.id === other && property.verificationPair === id) : undefined;
}

/** The properties without those deleted and the other of each one's pair, which its deletion takes along. */
export function withoutDeletedProperties<T extends Paired>(properties: readonly T[], ids: readonly string[]): T[] {
  const gone = new Set(ids);
  for (const id of ids) {
    const other = verificationPartner(properties, id);
    if (other) gone.add(other.id);
  }
  return properties.filter((property) => !gone.has(property.id));
}

/**
 * Says a view was shown: when the property it groups or dates by is in
 * Deleted properties, the server writes its fallback for good, as Notion's.
 */
export function markDatabaseViewShown(session: Session, pageId: string, viewId: string) {
  return request<DatabaseViewShownResponse>(
    path(databaseDataSourceOperations.viewShown.path, { pageId, viewId }),
    { method: databaseDataSourceOperations.viewShown.method, body: JSON.stringify({ requestId: newId() }) },
    session,
  );
}

/**
 * A database's Deleted properties, newest first a window at a time (with
 * the cursor of the window before): restore one or delete it for good.
 */
export type DatabaseDeletedPropertiesSurface = {
  load(signal?: AbortSignal, cursor?: string): Promise<{ items: DatabaseDeletedProperty[]; nextCursor?: string }>;
  restore(propertyId: string): Promise<void>;
  deletePermanently(propertyId: string): Promise<void>;
};

function path(template: string, values: Record<string, string>) {
  return Object.entries(values).reduce(
    (current, [key, value]) => current.replace(`{${key}}`, encodeURIComponent(value)),
    template,
  );
}

export function createDatabaseDeletedPropertiesSurface(
  session: Session,
  pageId: string,
  dataSourceId: string,
  onChanged: () => Promise<unknown> | void,
): DatabaseDeletedPropertiesSurface {
  const change = (operation: { method: string; path: string }, propertyId: string) => request<unknown>(
    path(operation.path, { pageId, propertyId }),
    { method: operation.method, body: JSON.stringify({ requestId: newId() }) },
    session,
  );
  return {
    async load(signal, cursor) {
      const address = path(databaseDataSourceOperations.deletedProperties.path, { pageId, dataSourceId });
      const response = await request<DatabaseDeletedPropertyList>(
        cursor ? `${address}?cursor=${encodeURIComponent(cursor)}` : address,
        { method: databaseDataSourceOperations.deletedProperties.method, signal },
        session,
      );
      return { items: response.items, nextCursor: response.nextCursor || undefined };
    },
    async restore(propertyId) {
      await restoreDatabaseProperty(session, pageId, propertyId);
      await onChanged();
    },
    // The views still naming it let go of it in the same change.
    async deletePermanently(propertyId) {
      await change(databaseDataSourceOperations.deletePropertyPermanently, propertyId);
      await onChanged();
    },
  };
}
