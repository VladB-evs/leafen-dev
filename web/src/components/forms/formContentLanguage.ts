import { createContext, useContext } from "react";
import { contentLanguageOf } from "@/lib/contentLanguage";
import { formQuestionLabel } from "@/lib/formViewModel";
import type { DbProperty, FormPublicProperty, FormViewConfig } from "@/lib/types";

/**
 * The language a public form is written in, read from its maker's words by
 * the one rule a published page's is (contentLanguage.ts): its head, its
 * questions and their choices carry it (`lang`) while Leafen's own words in
 * the form — an answer's placeholder, a refusal, the default button — stay
 * in the visitor's, so a screen reader reads the questions in their own
 * voice (2026-12-03: an English form read to a Kannada visitor in a Kannada
 * voice, its words under the visitor's <html lang>). "" where the words
 * don't tell, and the form is the visitor's language as before.
 */
export const FormContentLanguage = createContext("");

/** The form's language for an element holding its maker's words; none where it is the visitor's. */
export function useFormContentLanguage(): string | undefined {
  return useContext(FormContentLanguage) || undefined;
}

export function formContentLanguageOf(
  form: FormViewConfig, properties: ReadonlyArray<DbProperty | FormPublicProperty>, visitorLanguage: string,
): string {
  const byId = new Map(properties.map((property) => [property.id, property]));
  const words = [form.title, form.description];
  for (const question of form.questions) {
    const property = byId.get(question.propertyId);
    if (!property || question.hidden) continue;
    words.push(formQuestionLabel(question, property) || property.name, question.description ?? "", question.checkboxLabel ?? "");
    const options = Array.isArray(property.config?.options) ? property.config.options : [];
    for (const option of options) if (option && typeof option.name === "string") words.push(option.name);
  }
  return contentLanguageOf(words.filter(Boolean).join("\n").slice(0, 6000), visitorLanguage);
}
