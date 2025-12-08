import { parser } from "./parser";
import { LRLanguage, LanguageSupport } from "@codemirror/language";
import { styleTags, tags as t } from "@lezer/highlight";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";

export const simpleLanguage = LRLanguage.define({
  parser: parser.configure({
    props: [
      styleTags({
        Identifier: t.variableName,
        Number: t.number,
        "( )": t.paren,
        ",": t.separator,
      }),
    ],
  }),
  languageData: {
    commentTokens: { line: "#" },
  },
});

// Define the highlight style with actual colors
const customHighlight = HighlightStyle.define([
  { tag: t.variableName, color: "#AD343E", fontWeight: "bold" },
  { tag: t.number, color: "#2176FF", fontWeight: "bold" },
  { tag: t.paren, color: "#666666" },
  { tag: t.separator, color: "#999999" },
]);

export function simple() {
  return new LanguageSupport(simpleLanguage, [
    syntaxHighlighting(customHighlight),
  ]);
}
