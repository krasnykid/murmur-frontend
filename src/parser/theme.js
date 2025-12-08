import { EditorView } from "@codemirror/view";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { tags as t } from "@lezer/highlight";

// Define custom syntax highlighting colors
export const murmHighlightStyle = HighlightStyle.define([
  { tag: t.variableName, color: "#0066cc", fontWeight: "bold" }, // Blue for function names (S, ABC, etc.)
  { tag: t.number, color: "#cc0000" }, // Red for numbers
  { tag: t.paren, color: "#666666" }, // Gray for parentheses
  { tag: t.separator, color: "#999999" }, // Light gray for commas
]);

// Export the syntax highlighting extension
export const murmSyntaxHighlighting = syntaxHighlighting(murmHighlightStyle);

// Optional: Export a complete theme with both editor styling and syntax highlighting
export const murmTheme = [
  murmSyntaxHighlighting,
  EditorView.theme({
    "&": {
      fontSize: "72px",
    },
    ".cm-content": {
      fontFamily: "monospace",
    },
  }),
];
