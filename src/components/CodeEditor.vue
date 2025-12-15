<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { EditorView, type ViewUpdate } from "@codemirror/view";
import {
    createEditor,
    createEditorExtensions,
} from "../config/codemirror.config";
import {
    setHighlightEffect,
    highlightStateField,
    lineHighlighter,
} from "../config/highlight";
import { murmSyntaxHighlighting } from "../parser/theme";
import { simple } from "../parser/language";
import RetroIconButton from "./RetroIconButton.vue";
import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";

const emit = defineEmits<{
    download: [];
    copy: [];
    save: [];
    "code-changed": [];
}>();

const editorContainer = ref<HTMLDivElement | null>(null);
let editorView: EditorView | null = null;

onMounted(() => {
    if (editorContainer.value) {
        const extensions = createEditorExtensions(
            murmSyntaxHighlighting,
            simple(),
        );
        extensions.push(
            EditorView.updateListener.of((update: ViewUpdate) => {
                if (update.docChanged) {
                    emit("code-changed");
                }
            }),
            highlightStateField,
            lineHighlighter,
        );
        editorView = createEditor(editorContainer.value, extensions);
    }
});

onUnmounted(() => {
    if (editorView) {
        editorView.destroy();
    }
});

function getCode(): string {
    return editorView?.state.doc.toString() || "";
}

function setCode(code: string): void {
    if (editorView) {
        editorView.dispatch({
            changes: {
                from: 0,
                to: editorView.state.doc.length,
                insert: code,
            },
        });
    }
}

function highlightLine(lineNumber: number | null) {
    if (!editorView) return;

    // CodeMirror lines are 1-based, our trace is 0-based.
    const lineToHighlight = lineNumber !== null ? lineNumber + 1 : null;

    editorView.dispatch({
        effects: setHighlightEffect.of(lineToHighlight),
    });
}

defineExpose({
    getCode,
    setCode,
    highlightLine,
});
</script>

<template>
    <div
        class="relative w-full outline-none group p-1 retro retro-hover retro-focus font-mono resize-y bg-gray-100"
    >
        <div ref="editorContainer" class="w-full outline-none"></div>
        <div class="hidden gap-2 group-hover:flex absolute right-2 bottom-2">
            <RetroIconButton class="w-8 h-8" @click="emit('download')">
                <FontAwesomeIcon :icon="['fas', 'download']" />
            </RetroIconButton>
            <RetroIconButton class="w-8 h-8" @click="emit('copy')">
                <FontAwesomeIcon :icon="['fas', 'copy']" />
            </RetroIconButton>
            <RetroIconButton class="w-8 h-8" @click="emit('save')">
                <FontAwesomeIcon :icon="['fas', 'floppy-disk']" />
            </RetroIconButton>
        </div>
    </div>
</template>
