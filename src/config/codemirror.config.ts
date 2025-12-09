import { EditorState, StateField } from "@codemirror/state";
import {
  EditorView,
  lineNumbers,
  keymap,
  gutter,
  GutterMarker,
  highlightActiveLineGutter,
  dropCursor,
  highlightActiveLine,
} from "@codemirror/view";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { closeBrackets, closeBracketsKeymap } from "@codemirror/autocomplete";

function calculateLogicalLines(doc: any) {
  const map = new Map();
  let logicalCount = 0;

  for (let i = 1; i <= doc.lines; i++) {
    const line = doc.line(i);
    if (line.text.trim().length > 0 && !line.text.startsWith("#")) {
      logicalCount++;
      map.set(i, logicalCount);
    }
  }
  return map;
}

const logicalLineMap = StateField.define({
  create: (state) => calculateLogicalLines(state.doc),
  update(value, transaction) {
    return transaction.docChanged
      ? calculateLogicalLines(transaction.newDoc)
      : value;
  },
});

class LogicalLineMarker extends GutterMarker {
  constructor(readonly number: number) {
    super();
  }
  toDOM() {
    const span = document.createElement("span");
    span.textContent = String(this.number);
    return span;
  }
}

const nonWhitespaceLineNumbers = () => {
  return [
    logicalLineMap,
    gutter({
      class: "cm-non-whitespace-gutter",
      lineMarker(view, line) {
        const lineMap = view.state.field(logicalLineMap);
        const physicalLineNumber = view.state.doc.lineAt(line.from).number;
        const logicalNumber = lineMap.get(physicalLineNumber);
        return logicalNumber !== undefined
          ? new LogicalLineMarker(logicalNumber)
          : null;
      },
      initialSpacer(view) {
        const lineMap = view.state.field(logicalLineMap);
        let maxLogicalNumber = 0;
        for (const num of lineMap.values()) {
          if (num > maxLogicalNumber) {
            maxLogicalNumber = num;
          }
        }
        return new LogicalLineMarker(
          maxLogicalNumber > 0 ? maxLogicalNumber : 1,
        );
      },
    }),
  ];
};

export function createEditorExtensions(
  syntaxHighlighting: any,
  languageSupport: any,
) {
  return [
    EditorView.theme({
      "&": {
        fontSize: "12px",
        fontFamily: "Space Mono, monospace",
      },
      ".cm-content, .cm-gutter": {
        minHeight: "8rem",
      },
      "&.cm-focused .cm-selectionBackground, ::selection": {
        backgroundColor: "#ffdb33",
      },
      ".cm-activeLine, .cm-activeLineGutter": {
        backgroundColor: "#fcf6d7",
      },
      ".cm-non-whitespace-gutter .cm-gutterElement": {
        paddingLeft: "10px",
        paddingRight: "10px",
        color: "black",
      },
      ".cm-lineComment": {
        color: "#808080 !important",
        fontStyle: "italic",
      },
    }),
    languageSupport,
    syntaxHighlighting,
    history(),
    lineNumbers(),
    dropCursor(),
    highlightActiveLine(),
    highlightActiveLineGutter(),
    closeBrackets(),
    nonWhitespaceLineNumbers(),
    keymap.of([...defaultKeymap, ...historyKeymap, ...closeBracketsKeymap]),
  ];
}

export function createEditor(container: HTMLElement, extensions: any[]) {
  return new EditorView({
    state: EditorState.create({
      doc: "",
      extensions,
    }),
    parent: container,
  });
}
