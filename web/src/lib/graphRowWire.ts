import type { GraphMutationInput, GraphOperation } from "@/contentGraph";

// A row goes to the server as its place and its values. Its icon, cover,
// full width and small text are its page's, changed on the page (PUT
// /database-rows/{rowId}/page/presentation); the server refuses a row that
// carries other ones than the row's own (content_graph_row_presentation.go),
// and a row as shown here may hold a change of them still on its way.
const rowPresentationFields = ["icon", "iconType", "cover", "coverPosition", "fullWidth", "smallText"] as const;

function rowOnTheWire(operation: GraphOperation): GraphOperation {
  if (operation.kind !== "upsertRow" || !rowPresentationFields.some((field) => field in operation.row)) return operation;
  const row = { ...operation.row };
  for (const field of rowPresentationFields) delete row[field];
  return { ...operation, row };
}

const rowsOnTheWire = (operations: GraphOperation[]) => operations.some((operation) => operation.kind === "upsertRow")
  ? operations.map(rowOnTheWire) : operations;

/**
 * A content change as it goes to the server: its rows without their icons,
 * covers and styles, and so those of the changes it takes in turn, each as
 * it would go alone.
 */
export function graphMutationOnTheWire(input: GraphMutationInput): GraphMutationInput {
  const inTurn = input.inTurn?.map((change) => ({ ...change, operations: rowsOnTheWire(change.operations) }));
  return { ...input, operations: rowsOnTheWire(input.operations), ...(inTurn ? { inTurn } : {}) };
}
