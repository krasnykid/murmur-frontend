import { parser } from "./parser";
import { LRLanguage, LanguageSupport } from "@codemirror/language";
import { styleTags, tags as t } from "@lezer/highlight";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { EditorView } from "@codemirror/view";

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
  { tag: t.variableName, color: "#0066cc", fontWeight: "bold" },
  { tag: t.number, color: "#cc0000" },
  { tag: t.lineComment, color: "#808080", fontStyle: "italic" },
  { tag: t.paren, color: "#666666" },
  { tag: t.separator, color: "#999999" },
]);

// Create a theme that ensures our colors have proper specificity
const customTheme = EditorView.theme({});

export function simple() {
  return new LanguageSupport(simpleLanguage, [
    syntaxHighlighting(customHighlight),
    customTheme,
  ]);
}
