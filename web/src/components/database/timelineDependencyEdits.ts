import type { DatabaseDependencyGraphEdge } from "@/databaseQueryWire.generated";
import { newId } from "@/lib/ids";
import type { TimelineViewOperationContext, TimelineViewOperations } from "./TimelineView";

type LinksWindow = { edges: DatabaseDependencyGraphEdge[] };
type Run = <Result>(requestKey: string, perform: (context: TimelineViewOperationContext) => Promise<Result>,
  publish?: (result: Result, context: TimelineViewOperationContext) => void, write?: boolean) => Promise<void>;

/**
 * Drawing a timeline's dependency link and taking one away, for one who may
 * change the timeline. Both show at once and the server is told after, as
 * every press does: a link drawn joins the timeline's links as it is dropped,
 * under the ID it is sent with, and goes again should the server refuse it;
 * a link taken away (its line's ✕, TimelineDependencyArrows) leaves them,
 * every link between the two rows by its ID, and comes back if refused.
 */
export function timelineDependencyEdits<Window extends LinksWindow>({ readOnly, pairs, edges, revision, setWindow, run, operations }: {
  readOnly: boolean;
  /** The links drawn, each [successor, predecessor]. */
  pairs: readonly (readonly [string, string])[];
  edges: readonly DatabaseDependencyGraphEdge[];
  revision: number;
  setWindow(update: (current: Window) => Window): void;
  run: Run;
  operations: Pick<TimelineViewOperations, "createDependency" | "deleteDependency">;
}) {
  const between = (successor: string, predecessor: string) => (edge: DatabaseDependencyGraphEdge) =>
    edge.successorRowId === successor && edge.predecessorRowId === predecessor;
  return {
    create(successor: string, predecessor: string) {
      if (readOnly || pairs.some(([currentSuccessor, currentPredecessor]) => currentSuccessor === successor && currentPredecessor === predecessor)) return;
      const id = newId();
      setWindow((current) => ({ ...current, edges: [...current.edges, { id, predecessorRowId: predecessor, successorRowId: successor }] }));
      // A write, so a second link drawn onto the same bar while the first is
      // still out goes too; refused or failed, it leaves whatever the timeline
      // shows by then.
      void run(`dependency:create:${successor}:${predecessor}`, async (context) => {
        let kept = false;
        try {
          kept = await operations.createDependency(successor, predecessor, revision, context, id);
        } finally {
          if (!kept) setWindow((current) => ({ ...current, edges: current.edges.filter((edge) => edge.id !== id) }));
        }
        return kept;
      }, undefined, true);
    },
    remove(successor: string, predecessor: string) {
      const deleteDependency = operations.deleteDependency;
      const taken = edges.filter(between(successor, predecessor));
      const ids = taken.flatMap((edge) => edge.id ? [edge.id] : []);
      if (readOnly || !deleteDependency || !ids.length) return;
      setWindow((current) => ({ ...current, edges: current.edges.filter((edge) => !between(successor, predecessor)(edge)) }));
      void run(`dependency:delete:${successor}:${predecessor}`, (context) => deleteDependency(ids, revision, context), (kept) => {
        if (!kept) setWindow((current) => ({ ...current, edges: [...current.edges.filter((edge) => !between(successor, predecessor)(edge)), ...taken] }));
      });
    },
  };
}
