import { styleTags, tags as t } from "@lezer/highlight";

export const highlight = styleTags({
  Identifier: t.variableName,
  Number: t.number,
  "( )": t.paren,
  ",": t.separator,
});
