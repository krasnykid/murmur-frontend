<script setup lang="ts">
// machine registers map
interface Registers {
    [key: number]: number;
}

// library map, key is name
interface URMFunctionLibrary {
    [key: string]: { initIndex: number; body: string };
}

// response package
interface URMResult {
    result: number;
    stepsTaken: number;
    registers: Registers;
    error?: string;
}

// request package
interface URMExecutionPayload {
    code: string;
    functions: URMFunctionLibrary;
    maxSteps: number;
    initRegs: Registers;
    initOpIndex: number;
}

import { ref, onMounted, computed } from "vue";
import RetroButton from "./RetroButton.vue";
import RetroIconButton from "./RetroIconButton.vue";
import RetroSeparator from "./RetroSeparator.vue";
import RetroCard from "./RetroCard.vue";
import RetroItem from "./RetroItem.vue";
import ResizableGrid from "./ResizableGrid.vue";
import { library } from "@fortawesome/fontawesome-svg-core";
import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";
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
    faFloppyDisk,
    faForward,
    faBackward,
    faBackwardStep,
    faForwardStep,
    faPlay,
} from "@fortawesome/free-solid-svg-icons";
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
import { murmSyntaxHighlighting } from "../parser/theme";
import { simple } from "../parser/language";
import { toast } from "vue-sonner";
import "vue-sonner/style.css";

// prepare CodeMirror editor
const editorContainer = ref<HTMLDivElement | null>(null);
let editorView: EditorView | null = null;

const getStatusClass = computed(() => {
    switch (status.value) {
        case "GOOD":
            return "font-bold bg-green-100 text-green-500";
        case "BAD":
            return "font-bold bg-red-100 text-red-500";
        case "NEUTRAL":
            return "bg-gray-100 text-black";
        default:
            return ""; // fallback so computed ALWAYS returns something
    }
});

function calculateLogicalLines(doc) {
    const map = new Map(); // Maps physical line number (1-indexed) to logical count
    let logicalCount = 0;

    for (let i = 1; i <= doc.lines; i++) {
        const line = doc.line(i);
        // Check for non-whitespace content: trim() removes leading/trailing whitespace
        if (line.text.trim().length > 0 && !line.text.startsWith("#")) {
            logicalCount++;
            map.set(i, logicalCount);
        }
    }
    return map;
}

// State field to hold the logical line map
const logicalLineMap = StateField.define({
    create: (state) => calculateLogicalLines(state.doc),
    update(value, transaction) {
        // Only re-calculate if the document content has changed
        return transaction.docChanged
            ? calculateLogicalLines(transaction.newDoc)
            : value;
    },
});

// Custom marker that renders the logical line number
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

// Custom extension combining the StateField and the gutter logic
const nonWhitespaceLineNumbers = () => {
    return [
        logicalLineMap,
        gutter({
            // Use a custom class for styling
            class: "cm-non-whitespace-gutter",

            // Logic to determine the marker for each line
            lineMarker(view, line) {
                const lineMap = view.state.field(logicalLineMap);
                // Get the current physical line number (1-indexed)
                const physicalLineNumber = view.state.doc.lineAt(
                    line.from,
                ).number;

                // Look up the logical number in the map
                const logicalNumber = lineMap.get(physicalLineNumber);

                if (logicalNumber !== undefined) {
                    return new LogicalLineMarker(logicalNumber);
                }
                // Return null for empty/whitespace-only lines
                return null;
            },

            // Determines the minimum width of the gutter using the largest number
            initialSpacer(view) {
                const lineMap = view.state.field(logicalLineMap);
                let maxLogicalNumber = 0;

                if (lineMap.size > 0) {
                    // Find the max logical count (the number of non-whitespace lines)
                    for (const num of lineMap.values()) {
                        if (num > maxLogicalNumber) {
                            maxLogicalNumber = num;
                        }
                    }
                }
                // Ensure it shows at least '1' for initial width calculation
                return new LogicalLineMarker(
                    maxLogicalNumber > 0 ? maxLogicalNumber : 1,
                );
            },
        }),
        EditorView.baseTheme({}),
    ];
};

// Then in your onMounted, update the extensions array:
onMounted(() => {
    if (editorContainer.value) {
        editorView = new EditorView({
            state: EditorState.create({
                doc: "",
                extensions: [
                    EditorView.theme({
                        "&": {
                            fontSize: "12px", // Change editor font size
                            font: "Space Mono",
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
                    simple(),
                    murmSyntaxHighlighting,
                    history(),
                    lineNumbers(),
                    dropCursor(),
                    highlightActiveLine(),
                    highlightActiveLineGutter(),
                    closeBrackets(),
                    nonWhitespaceLineNumbers(),
                    keymap.of([
                        ...defaultKeymap,
                        ...historyKeymap,
                        ...closeBracketsKeymap,
                    ]),
                ],
            }),
            parent: editorContainer.value,
        });

        fetchLibrary();
    }
});

library.add(
    faGithub,
    faLinkedin,
    faWikipediaW,
    faGear,
    faCopy,
    faDownload,
    faChevronLeft,
    faChevronRight,
    faFloppyDisk,
    faForward,
    faBackward,
    faBackwardStep,
    faForwardStep,
    faPlay,
);

async function fetchLibrary() {
    const res = await fetch("/api/library", {
        method: "GET",
    });

    const data = await res.json();
    console.log(data);

    presetFunctions.value = data.data.reduce((acc, item) => {
        acc[item.name] = { initIndex: item.initIndex, body: item.body };
        return acc;
    }, {} as URMFunctionLibrary);

    console.log(presetFunctions.value);
}

const stepLimit = ref(1000);
const initialOperation = ref(1);
const initRegsRaw = ref("");
const status = ref<"GOOD" | "BAD" | "NEUTRAL">("NEUTRAL");

const savedFunctions = ref<URMFunctionLibrary>({});
const presetFunctions = ref<URMFunctionLibrary>({});
const lastResult = ref<URMResult | null>(null);

const buttonsExpanded = ref(false);
const toggleButtonsExpanded = () => {
    buttonsExpanded.value = !buttonsExpanded.value;
    console.log(buttonsExpanded.value);
};

const statusText = ref("Ready to execute");
const resultValue = ref("-");
const stepCount = ref("-");
const registerOutput = ref("No execution yet");

function updateResultDisplay(data: URMResult): void {
    if (data.error) {
        statusText.value = data.error;
        lastResult.value = null;
        status.value = "BAD";
    } else {
        statusText.value = "Executed successfully!";
        resultValue.value = String(data.result);
        stepCount.value = String(data.stepsTaken || "-");
        registerOutput.value = JSON.stringify(data.registers, null, 2);
        lastResult.value = data;
        status.value = "GOOD";
    }
}

function downloadScript() {
    let data = editorView.state.doc.toString();
    const blob =
        data instanceof Blob ? data : new Blob([data], { type: "text/plain" });
    const url = URL.createObjectURL(blob);

    const a = document.createElement("a");
    a.href = url;
    a.download = "";
    a.click();

    URL.revokeObjectURL(url);
}

async function copyScriptToClipboard(): Promise<void> {
    await navigator.clipboard.writeText(editorView.state.doc.toString());
}

function saveAsFunction(): void {
    const code = editorView.state.doc.toString();
    if (!code) {
        toast.error("Enter some code first.");
        return;
    }

    const name = prompt("Enter function name (e.g., MULTIPLY):");
    if (!name) return;

    const trimmedName = name.trim();
    if (trimmedName) {
        savedFunctions.value = {
            ...savedFunctions.value,
            [trimmedName]: {
                initIndex: 0,
                body: code,
            },
        };
    }
}

async function runProgram(): Promise<void> {
    statusText.value = "Executing...";

    const maxSteps = Number(stepLimit.value);
    const initOpIndex = Number(initialOperation.value);
    const code = editorView.state.doc.toString();
    const initRegs: Registers = {};

    // Parse initial registers
    if (initRegsRaw.value.trim() !== "") {
        const pairs = initRegsRaw.value.split(",");
        for (const p of pairs) {
            const [k, v] = p.split(":");
            const regIndex = parseInt(k?.trim() ?? "", 10);
            const regValue = parseInt(v?.trim() ?? "", 10);

            if (!isNaN(regIndex) && regIndex >= 0 && !isNaN(regValue)) {
                initRegs[regIndex] = regValue;
            } else {
                statusText.value = "Invalid initial register format.";
                status.value = "BAD";
                return;
            }
        }
    }

    if (isNaN(maxSteps) || maxSteps <= 0) {
        statusText.value = "Step Limit must be a positive number.";
        status.value = "BAD";
        return;
    }

    try {
        let combined = { ...presetFunctions.value, ...savedFunctions.value };
        const payload: URMExecutionPayload = {
            code,
            functions: combined,
            maxSteps,
            initRegs,
            initOpIndex,
        };

        const res = await fetch("/api/run", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
        });

        const data: URMResult = await res.json();

        if (!res.ok) {
            toast.error(`${data.error}`);
            throw new Error(`${data.error}`);
        } else if (code.trim() === "") {
            toast.warning("No instructions, enter some.");
        } else {
            toast.success("Success.");
        }

        updateResultDisplay(data);
    } catch (e) {
        const error = e as Error;
        console.error("Execution error:", error);
        statusText.value = error.message;
        status.value = "BAD";
        lastResult.value = null;
    }
}

function clearRegisters(): void {
    if (lastResult.value == null) {
        toast.error("Nothing to clear");
        return;
    }

    resultValue.value = "-";
    stepCount.value = "-";
    registerOutput.value = "No execution yet";
    statusText.value = "Ready to execute";
    lastResult.value = null;
    status.value = "NEUTRAL";

    toast.success("Execution results cleared.");
}

function copyRegisters(): void {
    const text = registerOutput.value;

    if (text && navigator.clipboard) {
        navigator.clipboard
            .writeText(text)
            .then(() => {
                toast.success("Register state copied to clipboard!");
            })
            .catch((err) => {
                console.error("Could not copy text: ", err);
                toast.success("Failed to copy register state.");
            });
    } else {
        toast.error("Clipboard not supported or no text to copy.");
    }
}

function exportResults(): void {
    if (!lastResult.value) {
        toast.error("No results to export.");
        return;
    }

    try {
        const data = JSON.stringify(lastResult.value, null, 2);
        const blob = new Blob([data], { type: "application/json" });
        const url = URL.createObjectURL(blob);

        const a = document.createElement("a");
        a.href = url;
        a.download = "urm-results.json";

        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);

        URL.revokeObjectURL(url);
    } catch (e) {
        console.error("Export failed:", e);
        toast.error("Export failed due to an internal error.");
    }
}
</script>

<template>
    <div class="min-h-screen p-4 flex flex-col">
        <RetroCard class="flex flex-col md:flex-row justify-between">
            <div>
                <h1
                    class="font-header text-4xl md:text-5xl text-center md:text-left font-bold text-primary select-none [-webkit-text-stroke:1px_black] drop-shadow-[4px_4px_0px_rgba(0,0,0,1)]"
                >
                    mURMur
                </h1>
                <p class="pt-2 hidden md:block text-base font-fancy">
                    unlimited register machine
                </p>
            </div>

            <div class="flex flex-col pt-4 flex-1">
                <div class="grow"></div>
                <div
                    class="flex text-xs md:text-md flex-row gap-1 md:gap-2 justify-end"
                >
                    <a
                        href="https://github.com/krasnykid/thesis"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        <FontAwesomeIcon
                            :icon="['fab', 'github']"
                            class="text-xl md:text-2xl hover:text-primary transition-colors"
                        />
                    </a>
                    <a
                        href="https://linkedin.com/"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        <FontAwesomeIcon
                            :icon="['fab', 'linkedin']"
                            class="text-xl md:text-2xl hover:text-primary transition-colors"
                        />
                    </a>
                    <a
                        href="https://wikipedia.com"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        <FontAwesomeIcon
                            :icon="['fab', 'wikipedia-w']"
                            class="text-xl md:text-2xl hover:text-primary transition-colors"
                        />
                    </a>
                </div>
            </div>
        </RetroCard>

        <ResizableGrid>
            <template #col-1>
                <RetroCard>
                    <div>
                        <h2
                            class="uppercase select-none text-lg font-fancy font-bold inline-block"
                        >
                            Main Program
                        </h2>
                    </div>
                    <RetroSeparator />

                    <div class="flex flex-col gap-4">
                        <RetroItem label="Code">
                            <div
                                class="w-full outline-none outline-0 p-1 retro retro-hover retro-focus font-mono resize-y relative bg-gray-100"
                            >
                                <div
                                    ref="editorContainer"
                                    class="w-full outline-none"
                                ></div>
                                <div
                                    class="flex gap-2 absolute right-2 bottom-2"
                                >
                                    <RetroIconButton
                                        v-if="buttonsExpanded"
                                        class="w-8 h-8 bg-white"
                                        @click="downloadScript"
                                    >
                                        <FontAwesomeIcon
                                            :icon="['fas', 'download']"
                                        />
                                    </RetroIconButton>
                                    <RetroIconButton
                                        v-if="buttonsExpanded"
                                        class="w-8 h-8 bg-white"
                                        @click="copyScriptToClipboard"
                                    >
                                        <FontAwesomeIcon
                                            :icon="['fas', 'copy']"
                                        />
                                    </RetroIconButton>
                                    <RetroIconButton
                                        v-if="buttonsExpanded"
                                        class="w-8 h-8 bg-white"
                                        @click="saveAsFunction"
                                    >
                                        <FontAwesomeIcon
                                            :icon="['fas', 'floppy-disk']"
                                        />
                                    </RetroIconButton>
                                    <RetroIconButton
                                        @click="toggleButtonsExpanded"
                                        class="w-8 h-8 bg-primary"
                                    >
                                        <FontAwesomeIcon
                                            :icon="['fas', 'gear']"
                                        />
                                    </RetroIconButton>
                                </div>
                            </div>
                        </RetroItem>
                        <div class="flex flex-wrap gap-4 mt-2">
                            <RetroItem label="Step Limit">
                                <input
                                    type="number"
                                    id="stepLimit"
                                    min="1"
                                    max="100000"
                                    class="w-full h-10 px-2 retro retro-focus outline-none retro-hover font-mono bg-gray-100"
                                    v-model.number="stepLimit"
                                />
                            </RetroItem>
                            <RetroItem label="Initial Operation Index">
                                <select
                                    id="initialOperation"
                                    class="w-full h-10 px-2 retro retro-hover outline-none font-mono bg-gray-100"
                                    v-model.number="initialOperation"
                                >
                                    <option :value="0">0</option>
                                    <option :value="1">1</option>
                                </select>
                            </RetroItem>
                        </div>
                        <RetroItem label="Initial Register">
                            <input
                                type="text"
                                id="initRegs"
                                placeholder="e.g., 1:5, 2:10, 3:15"
                                class="w-full h-10 px-2 retro outline-none retro-focus retro-hover font-mono bg-gray-100"
                                v-model="initRegsRaw"
                            />
                        </RetroItem>
                        <div class="flex flex-wrap gap-4 mt-2">
                            <RetroIconButton
                                @click="runProgram"
                                class="w-8 h-8"
                            >
                                <FontAwesomeIcon
                                    :icon="['fas', 'backward-step']"
                                />
                            </RetroIconButton>
                            <RetroIconButton
                                @click="runProgram"
                                class="w-8 h-8"
                            >
                                <FontAwesomeIcon
                                    style="transform: scaleX(-1)"
                                    :icon="['fas', 'play']"
                                />
                            </RetroIconButton>
                            <RetroIconButton
                                @click="runProgram"
                                class="w-8 h-8"
                            >
                                <FontAwesomeIcon :icon="['fas', 'play']" />
                            </RetroIconButton>
                            <RetroIconButton
                                @click="runProgram"
                                class="w-8 h-8"
                            >
                                <FontAwesomeIcon
                                    :icon="['fas', 'forward-step']"
                                />
                            </RetroIconButton>
                        </div>
                    </div>
                </RetroCard>
            </template>

            <template #col-3>
                <RetroCard>
                    <h2
                        class="select-none text-lg uppercase font-fancy font-bold inline-block"
                    >
                        Function Library
                    </h2>
                    <RetroSeparator />
                    <RetroItem id="funcList" class="flex flex-col">
                        <template
                            v-if="
                                Object.keys({
                                    ...savedFunctions,
                                    ...presetFunctions,
                                }).length > 0
                            "
                        >
                            <div
                                v-for="(func, name, index) in {
                                    ...savedFunctions,
                                    ...presetFunctions,
                                }"
                                :key="name"
                                :class="[
                                    'p-2',
                                    index % 2 === 1 ? 'bg-gray-200' : '',
                                ]"
                            >
                                <div class="font-sans font-bold">
                                    {{ name }}
                                </div>
                                <pre class="">{{ func.body }}</pre>
                            </div>
                        </template>

                        <div v-else class="retro p-2 font-sans italic">
                            No functions saved yet
                        </div>
                    </RetroItem>
                </RetroCard>
            </template>

            <template #col-2>
                <RetroCard>
                    <h2
                        class="uppercase select-none text-lg font-fancy font-bold inline-block"
                    >
                        Execution Results
                    </h2>
                    <RetroSeparator />

                    <div class="flex flex-col gap-4">
                        <RetroItem id="status" label="Status">
                            <p
                                class="retro font-sans overflow-scroll whitespace-nowrap bg-gray-100 p-2"
                                :class="getStatusClass"
                            >
                                {{ statusText }}
                            </p>
                        </RetroItem>

                        <div class="flex flex-wrap gap-4">
                            <RetroItem label="Result">
                                <p
                                    class="retro font-sans p-2 bg-gray-100"
                                    id="resVal"
                                >
                                    {{ resultValue }}
                                </p>
                            </RetroItem>
                            <RetroItem label="Steps Taken">
                                <p
                                    class="retro font-sans p-2 bg-gray-100"
                                    id="stepCount"
                                >
                                    {{ stepCount }}
                                </p>
                            </RetroItem>
                        </div>

                        <RetroItem label="Register State">
                            <pre
                                id="regOutput"
                                class="retro p-2 mb-2 overflow-auto whitespace-pre-wrap bg-gray-100"
                                >{{ registerOutput }}</pre
                            >
                        </RetroItem>
                        <div class="flex flex-wrap gap-4 mt-2">
                            <RetroButton @click="clearRegisters">
                                Clear
                            </RetroButton>
                            <RetroButton @click="copyRegisters">
                                Copy
                            </RetroButton>
                            <RetroButton @click="exportResults">
                                Export
                            </RetroButton>
                        </div>
                    </div>
                </RetroCard>
            </template>
        </ResizableGrid>
    </div>
</template>
