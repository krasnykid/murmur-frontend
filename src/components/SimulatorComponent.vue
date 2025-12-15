<script setup lang="ts">
import { ref, onMounted, watch, toRaw } from "vue";
import { library, config } from "@fortawesome/fontawesome-svg-core";
import {
    faGithub,
    faLinkedin,
    faWikipediaW,
} from "@fortawesome/free-brands-svg-icons";
import {
    faGear,
    faCopy,
    faDownload,
    faChevronLeft,
    faChevronRight,
    faChevronDown,
    faChevronUp,
    faFloppyDisk,
    faForward,
    faBackward,
    faBackwardStep,
    faForwardStep,
    faPlay,
    faXmark,
    faPenToSquare,
} from "@fortawesome/free-solid-svg-icons";
import { toast } from "vue-sonner";
import "vue-sonner/style.css";

import ResizableGrid from "./ResizableGrid.vue";
import AppHeader from "./AppHeader.vue";
import ProgramPanel from "./ProgramPanel.vue";
import ExecutionPanel from "./ExecutionPanel.vue";
import FunctionLibraryPanel from "./FunctionLibraryPanel.vue";

import { useURMExecution } from "../composables/useURMExecution";
import { useFunctionLibrary } from "../composables/useFunctionLibrary";
import { URMUtils } from "../utils/urm.utils";
import type { URMState } from "../types/urm.types";

config.autoAddCss = false;

// Setup FontAwesome icons
library.add(
    faGithub,
    faLinkedin,
    faWikipediaW,
    faGear,
    faCopy,
    faDownload,
    faChevronLeft,
    faChevronRight,
    faChevronDown,
    faChevronUp,
    faFloppyDisk,
    faForward,
    faBackward,
    faBackwardStep,
    faForwardStep,
    faPlay,
    faXmark,
    faPenToSquare,
);

// Component refs
const programPanelRef = ref<InstanceType<typeof ProgramPanel> | null>(null);

// State
const stepLimit = ref(1000);
const initialOperation = ref(1);
const initRegsRaw = ref("");
const isTraceStale = ref(false);

// Composables
const {
    statusText,
    resultValue,
    stepCount,
    registerOutput,
    lastResult,
    trace,
    getStatusClass,
    executeProgram,
    clearResults,
} = useURMExecution();

const { allFunctions, loadPresetFunctions, saveFunction } =
    useFunctionLibrary();

watch([stepLimit, initialOperation, initRegsRaw], () => {
    isTraceStale.value = true;
});

// Lifecycle
onMounted(async () => {
    try {
        await loadPresetFunctions();
    } catch (error) {
        console.error("Failed to load preset functions:", error);
        toast.error("Failed to load function library");
    }
});

// Actions
async function handleRun(): Promise<void> {
    const code = programPanelRef.value?.getCode() || "";

    try {
        await executeProgram(
            code,
            stepLimit.value,
            initialOperation.value,
            initRegsRaw.value,
            allFunctions.value,
        );

        if (code.trim() === "") {
            toast.warning("No instructions, enter some.");
        }
        isTraceStale.value = false;
    } catch (error: Error) {
        toast.error(error.message || "Execution failed");
    }
}

function handleDownload(): void {
    const code = programPanelRef.value?.getCode() || "";
    URMUtils.downloadText(code, "urm-script.txt");
}

async function handleCopy(): Promise<void> {
    const code = programPanelRef.value?.getCode() || "";
    try {
        await URMUtils.copyToClipboard(code);
        toast.success("Code copied to clipboard!");
    } catch (error) {
        console.log(error);
        toast.error("Failed to copy code");
    }
}

function handleSave(): void {
    const code = programPanelRef.value?.getCode() || "";
    if (!code) {
        toast.error("Enter some code first.");
        return;
    }

    const name = prompt("Enter function name (e.g., MULTIPLY):");
    if (!name) return;

    saveFunction(name, code);
    toast.success(`Function "${name}" saved!`);
}

function handleClear(): void {
    clearResults();
    toast.success("Execution results cleared.");
}

async function handleCopyRegisters(): Promise<void> {
    try {
        await URMUtils.copyToClipboard(registerOutput.value);
        toast.success("Register state copied to clipboard!");
    } catch (error) {
        console.log(error);
        toast.error("Failed to copy register state.");
    }
}

function handleExport(): void {
    if (!lastResult.value) {
        toast.error("No results to export.");
        return;
    }

    try {
        URMUtils.exportJSON(lastResult.value, "urm-results.json");
        toast.success("Results exported successfully!");
    } catch (error) {
        console.log(error);
        toast.error("Export failed due to an internal error.");
    }
}

function handleEditFunction(code: string): void {
    if (programPanelRef.value) {
        programPanelRef.value.setCode(code);
        toast.success("Function loaded into editor!");
    }
}
</script>

<template>
    <div class="min-h-screen p-4 flex flex-col gap-2">
        <AppHeader />

        <ResizableGrid>
            <template #col-1>
                <ProgramPanel
                    ref="programPanelRef"
                    v-model:step-limit="stepLimit"
                    v-model:initial-operation="initialOperation"
                    v-model:init-regs-raw="initRegsRaw"
                    v-model:steps="stepCount"
                    v-model:lastResult="lastResult"
                    :trace="trace"
                    :is-trace-stale="isTraceStale"
                    @run="handleRun"
                    @download="handleDownload"
                    @copy="handleCopy"
                    @save="handleSave"
                    @code-changed="isTraceStale = true"
                />
            </template>

            <template #col-2>
                <ExecutionPanel
                    :status-text="statusText"
                    :status-class="getStatusClass"
                    :result-value="resultValue"
                    :step-count="stepCount"
                    :register-output="registerOutput"
                    @clear="handleClear"
                    @copy="handleCopyRegisters"
                    @export="handleExport"
                />
            </template>

            <template #col-3>
                <FunctionLibraryPanel
                    :functions="allFunctions"
                    @edit-function="handleEditFunction"
                />
            </template>
        </ResizableGrid>
    </div>
</template>
