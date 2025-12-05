<script setup lang="ts">
interface Registers {
    [key: number]: number;
}

interface URMFunctionLibrary {
    [key: string]: { initIndex: number; body: string };
}

interface URMResult {
    result: number;
    stepsTaken: number;
    registers: Registers;
    error?: string;
}

interface URMExecutionPayload {
    code: string;
    functions: URMFunctionLibrary;
    maxSteps: number;
    initRegs: Registers;
    initOpIndex: number;
}

import { ref, onMounted } from "vue";
import RetroButton from "./RetroButton.vue";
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
import { EditorState } from "@codemirror/state";
import { EditorView, keymap, lineNumbers } from "@codemirror/view";
import { defaultKeymap } from "@codemirror/commands";
import { vim } from "@replit/codemirror-vim";

const editorContainer = ref<HTMLDivElement | null>(null);
const code = ref(`console.log("Hello CodeMirror!");`);

onMounted(() => {
    if (editorContainer.value) {
        new EditorView({
            state: EditorState.create({
                doc: code.value,
                extensions: [
                    // vim(),
                    lineNumbers(), // Enable line numbers
                    keymap.of(defaultKeymap),
                ],
            }),
            parent: editorContainer.value,
        });
    }
});

const initialSavedFunctions: URMFunctionLibrary = {};

library.add(faGithub, faLinkedin, faWikipediaW);

onMounted(() => {
    fetchLibrary();
});

async function fetchLibrary() {
    const res = await fetch("/api/library", {
        method: "GET",
    });

    const data = await res.json();
    console.log(data);

    userFunctions.value = data.data.reduce((acc, item) => {
        acc[item.name] = { initIndex: item.initIndex, body: item.body };
        return acc;
    }, {} as URMFunctionLibrary);

    console.log(userFunctions.value);
}

const mainCode = ref("S(0)");
const stepLimit = ref(1000);
const initialOperation = ref(1);
const initRegsRaw = ref("");

const savedFunctions = ref<URMFunctionLibrary>(initialSavedFunctions);
const userFunctions = ref<URMFunctionLibrary>();
const lastResult = ref<URMResult | null>(null);

const statusText = ref("Ready to execute");
const resultValue = ref("-");
const stepCount = ref("-");
const registerOutput = ref("No execution yet");

// function escapeHtml(text: string): string {
//     const div = document.createElement("div");
//     div.textContent = text;
//     return div.innerHTML;
// }

function updateResultDisplay(data: URMResult): void {
    if (data.error) {
        statusText.value = "Error: " + data.error;
        lastResult.value = null;
    } else {
        statusText.value = "Completed successfully!";
        resultValue.value = String(data.result);
        stepCount.value = String(data.stepsTaken || "-");
        registerOutput.value = JSON.stringify(data.registers, null, 2);
        lastResult.value = data;
    }
}

function saveAsFunction(): void {
    const code = mainCode.value.trim();
    if (!code) {
        alert("Enter program code first");
        return;
    }

    const name = prompt("Enter function name (e.g., MULTIPLY):");
    if (!name) return;

    const trimmedName = name.trim();
    if (trimmedName) {
        savedFunctions.value = {
            ...savedFunctions.value,
            [trimmedName]: {
                initIndex: 0, // start with 0
                body: code, // store the code string
            },
        };
    }
}

async function runProgram(): Promise<void> {
    statusText.value = "Executing...";

    const maxSteps = Number(stepLimit.value);
    const initOpIndex = Number(initialOperation.value);
    const code = mainCode.value;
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
                statusText.value =
                    "Error: Invalid initial register format. Use 'R:V' pairs, e.g., '1:5, 2:10'.";
                return;
            }
        }
    }

    if (isNaN(maxSteps) || maxSteps <= 0) {
        statusText.value = "Error: Step Limit must be a positive number.";
        return;
    }

    try {
        const payload: URMExecutionPayload = {
            code,
            functions: savedFunctions.value,
            maxSteps,
            initRegs,
            initOpIndex,
        };

        const res = await fetch("/api/run", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
        });

        if (!res.ok) {
            throw new Error(`API Error: ${res.statusText}`);
        }

        const data: URMResult = await res.json();
        updateResultDisplay(data);
    } catch (e) {
        const error = e as Error;
        console.error("Execution error:", error);
        statusText.value = `Network/API Error: ${error.message}`;
        lastResult.value = null;
    }
}

function clearRegisters(): void {
    resultValue.value = "-";
    stepCount.value = "-";
    registerOutput.value = "No execution yet";
    statusText.value = "Ready to execute";
    lastResult.value = null;
}

function copyRegisters(): void {
    const text = registerOutput.value;

    if (text && navigator.clipboard) {
        navigator.clipboard
            .writeText(text)
            .then(() => {
                alert("Register state copied to clipboard!");
            })
            .catch((err) => {
                console.error("Could not copy text: ", err);
                alert("Failed to copy register state.");
            });
    } else {
        alert("Clipboard not supported or no text to copy.");
    }
}

function exportResults(): void {
    if (!lastResult.value) {
        alert("No results to export.");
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
        alert("Export failed due to an internal error.");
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
                        href="https://github.com/krasnykid"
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
                            class="uppercase text-lg font-fancy font-bold inline-block"
                        >
                            Main Program
                        </h2>
                    </div>
                    <RetroSeparator />

                    <div class="flex flex-col gap-4">
                        <RetroItem label="Code">
                            <div
                                class="w-full outline-none p-1 retro retro-hover retro-focus font-mono resize-y bg-gray-100"
                            >
                                <div
                                    ref="editorContainer"
                                    class="w-full font-mono"
                                ></div>
                            </div>
                        </RetroItem>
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
                        <RetroItem label="Initial Register">
                            <input
                                type="text"
                                id="initRegs"
                                placeholder="e.g., 1:5, 2:10, 3:15"
                                class="w-full h-10 px-2 retro outline-none retro-focus retro-hover font-mono bg-gray-100"
                                v-model="initRegsRaw"
                            />
                        </RetroItem>
                        <div class="grid grid-cols-2 gap-4 mt-2">
                            <RetroButton @click="runProgram"
                                >Run Simulation</RetroButton
                            >
                            <RetroButton @click="saveAsFunction">
                                Save as Function
                            </RetroButton>
                        </div>
                    </div>
                </RetroCard>
            </template>

            <template #col-2>
                <RetroCard>
                    <h2
                        class="text-lg uppercase font-fancy font-bold inline-block"
                    >
                        Function Library
                    </h2>
                    <RetroSeparator />
                    <RetroItem label="Saved Functions">
                        <div id="funcList" class="flex flex-col">
                            <template
                                v-if="
                                    Object.keys({
                                        ...savedFunctions,
                                        ...userFunctions,
                                    }).length > 0
                                "
                            >
                                <div
                                    v-for="(func, name, index) in {
                                        ...savedFunctions,
                                        ...userFunctions,
                                    }"
                                    :key="name"
                                    :class="[
                                        'p-2',
                                        index % 2 === 0 ? 'bg-gray-200' : '',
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
                        </div>
                    </RetroItem>
                </RetroCard>
            </template>

            <template #col-3>
                <RetroCard>
                    <h2
                        class="uppercase text-lg font-fancy font-bold inline-block"
                    >
                        Execution Results
                    </h2>
                    <RetroSeparator />

                    <div class="flex flex-col gap-4">
                        <RetroItem id="status" label="Status">
                            <p class="retro font-sans p-2">
                                {{ statusText }}
                            </p>
                        </RetroItem>
                        <div class="grid grid-cols-2 gap-4">
                            <RetroItem label="Result">
                                <p class="retro font-sans p-2" id="resVal">
                                    {{ resultValue }}
                                </p>
                            </RetroItem>
                            <RetroItem label="Steps Taken">
                                <p class="retro font-sans p-2" id="stepCount">
                                    {{ stepCount }}
                                </p>
                            </RetroItem>
                        </div>

                        <RetroItem label="Register State">
                            <pre
                                id="regOutput"
                                class="retro p-2 mb-2 overflow-auto whitespace-pre-wrap"
                                >{{ registerOutput }}</pre
                            >
                        </RetroItem>

                        <!-- <div class="grid grid-cols-3 gap-1.5 mt-auto"> -->
                        <div class="grid grid-cols-3 gap-4 mt-auto">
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
