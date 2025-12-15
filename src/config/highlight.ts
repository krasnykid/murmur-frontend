import { StateField, StateEffect } from "@codemirror/state";
import { EditorView, Decoration } from "@codemirror/view";

export const setHighlightEffect = StateEffect.define<number | null>();

export const highlightStateField = StateField.define<number | null>({
    create: () => null,
    update(value, tr) {
        for (const effect of tr.effects) {
            if (effect.is(setHighlightEffect)) {
                return effect.value;
            }
        }
        // Clear highlight on document change to prevent highlighting the wrong line
        if (tr.docChanged) return null;
        return value;
    },
});

const activeLineDecoration = Decoration.line({ class: "cm-active-line" });

export const lineHighlighter = EditorView.decorations.compute([highlightStateField], (state) => {
    const highlightLineNumber = state.field(highlightStateField);

    if (highlightLineNumber !== null && highlightLineNumber > 0 && highlightLineNumber <= state.doc.lines) {
        const line = state.doc.line(highlightLineNumber);
        return Decoration.set([activeLineDecoration.range(line.from)]);
    }

    return Decoration.none;
});
