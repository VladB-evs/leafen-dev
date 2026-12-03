// A person's own name, typed in setup, an invitation, sign-up or the
// account's settings: the keyboard takes it as typed. A phone's autocorrect
// read a name it did not know as a typo and put a dictionary word in its
// place as the field was left ('Natthida' became 'Matthias'), and the account
// was made under that name; spell checking marks most names as misspelt.
// Each word opens with a capital, as a name's words do; a lower-case word
// ('van', 'de') is one shift-tap.
export const NAME_FIELD = {
  type: "text",
  autoComplete: "name",
  autoCapitalize: "words",
  autoCorrect: "off",
  spellCheck: false,
} as const;
