import { PRODUCT_ERROR_CONTEXTS, type ProductErrorContext } from "@/lib/productErrorContextCatalog";
import type { ProductErrorPresentation } from "@/lib/productErrorPresentation";
import { productErrorText } from "@/lib/productErrorText";

/**
 * A failure in words written for the person reading it (LocalizedError), as
 * the product's presentation says it: those words as written — what went
 * wrong and what to do — with no reference under them, the screen that wrote
 * them having foreseen it, as userErrorText says one. A screen throws these
 * for what only it can tell, which no code of the server's names: a CSV too
 * large to send, an import's own end.
 */
export function readerWordsPresentation(
  words: string,
  contextKey: ProductErrorContext,
  reference: string,
): ProductErrorPresentation {
  const spec = PRODUCT_ERROR_CONTEXTS[contextKey];
  return {
    cause: words,
    effect: productErrorText(spec.deniedEffect.key),
    known: true,
    message: words,
    nextAction: "",
    operation: productErrorText(spec.operation.key),
    reference,
    referenceShown: false,
    referenceLabel: productErrorText("labels.reference"),
    retry: "",
    retryDisposition: "safe-after-action",
  };
}
