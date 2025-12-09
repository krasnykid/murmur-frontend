<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { EditorView } from "@codemirror/view";
import {
    createEditor,
    createEditorExtensions,
} from "../config/codemirror.config";
import { murmSyntaxHighlighting } from "../parser/theme";
import { simple } from "../parser/language";
import RetroIconButton from "./RetroIconButton.vue";
import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";

const emit = defineEmits<{
    download: [];
    copy: [];
    save: [];
}>();

const editorContainer = ref<HTMLDivElement | null>(null);
const buttonsExpanded = ref(false);
let editorView: EditorView | null = null;

onMounted(() => {
    if (editorContainer.value) {
        const extensions = createEditorExtensions(
            murmSyntaxHighlighting,
            simple(),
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

defineExpose({
    getCode,
    setCode,
});
</script>

<template>
    <div
        class="relative w-full outline-none p-1 retro retro-hover retro-focus font-mono resize-y bg-gray-100"
    >
        <div ref="editorContainer" class="w-full outline-none"></div>
        <div class="flex gap-2 absolute right-2 bottom-2">
            <RetroIconButton
                v-if="buttonsExpanded"
                class="w-8 h-8 bg-white"
                @click="emit('download')"
            >
                <FontAwesomeIcon :icon="['fas', 'download']" />
            </RetroIconButton>
            <RetroIconButton
                v-if="buttonsExpanded"
                class="w-8 h-8 bg-white"
                @click="emit('copy')"
            >
                <FontAwesomeIcon :icon="['fas', 'copy']" />
            </RetroIconButton>
            <RetroIconButton
                v-if="buttonsExpanded"
                class="w-8 h-8 bg-white"
                @click="emit('save')"
            >
                <FontAwesomeIcon :icon="['fas', 'floppy-disk']" />
            </RetroIconButton>
            <RetroIconButton
                @click="buttonsExpanded = !buttonsExpanded"
                class="w-8 h-8 bg-primary"
            >
                <FontAwesomeIcon :icon="['fas', 'gear']" />
            </RetroIconButton>
        </div>
    </div>
</template>
