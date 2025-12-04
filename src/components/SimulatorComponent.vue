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

const initialSavedFunctions: URMFunctionLibrary = {};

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
    <div class="min-h-screen p-4 font-sans flex flex-col">
        <header class="p-4 retro mb-4">
            <h1 class="text-xl font-bold">mURMur</h1>
            <p class="text-base">unlimited register machine</p>
        </header>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-4 grow overflow-hidden">
            <RetroCard>
                <div>
                    <h2 class="uppercase text-lg font-semibold inline-block">
                        Main Program
                    </h2>
                </div>
                <RetroSeparator />

                <div class="flex flex-col gap-2">
                    <label for="mainCode" class="block font-bold">Code</label>
                    <textarea
                        id="mainCode"
                        rows="8"
                        class="w-full p-1 retro font-mono resize-y"
                        v-model="mainCode"
                    ></textarea>
                    <label for="stepLimit" class="block font-bold"
                        >Step Limit</label
                    >
                    <input
                        type="number"
                        id="stepLimit"
                        min="1"
                        max="100000"
                        class="w-full h-10 px-2 retro font-mono bg-white border border-gray-300"
                        v-model.number="stepLimit"
                    />
                    <label
                        for="initialOperation"
                        class="block font-bold whitespace-nowrap"
                    >
                        Initial Operation Index
                    </label>
                    <select
                        id="initialOperation"
                        class="w-full h-10 px-2 retro font-mono bg-white border border-gray-300"
                        v-model.number="initialOperation"
                    >
                        <option :value="0">0</option>
                        <option :value="1">1</option>
                    </select>
                    <label class="block font-bold whitespace-nowrap"
                        >Initial Registers</label
                    >
                    <input
                        type="text"
                        id="initRegs"
                        placeholder="e.g., 1:5, 2:10, 3:15"
                        class="w-full h-10 px-2 retro font-mono bg-white border border-gray-300"
                        v-model="initRegsRaw"
                    />
                </div>
                <div class="grid grid-cols-2 gap-4 mt-auto">
                    <RetroButton @click="runProgram"
                        >Run Simulation</RetroButton
                    >
                    <RetroButton @click="saveAsFunction">
                        Save as Function
                    </RetroButton>
                </div>
            </RetroCard>

            <RetroCard>
                <div>
                    <h2 class="text-lg uppercase font-semibold inline-block">
                        Function Library
                    </h2>
                </div>
                <RetroSeparator />
                <div id="funcList">
                    <template
                        v-if="
                            Object.keys({ ...savedFunctions, ...userFunctions })
                                .length > 0
                        "
                    >
                        <div
                            v-for="(func, name) in {
                                ...savedFunctions,
                                ...userFunctions,
                            }"
                            :key="name"
                            class="function-item retro p-1.5 mb-2"
                        >
                            <div class="font-bold">{{ name }}</div>
                            <div>{{ func.body }}</div>
                        </div>
                    </template>
                    <div v-else class="retro p-2 italic">
                        No functions saved yet
                    </div>
                </div>
            </RetroCard>

            <RetroCard>
                <div>
                    <h2 class="uppercase text-lg font-semibold inline-block">
                        Execution Results
                    </h2>
                </div>
                <RetroSeparator />

                <div id="status" class="retro p-1.5 mb-2">
                    {{ statusText }}
                </div>

                <div class="grid grid-cols-2 gap-2 mb-2">
                    <div class="retro p-1.5">
                        <div class="font-bold">Register 0 (Result)</div>
                        <div id="resVal">{{ resultValue }}</div>
                    </div>
                    <div class="retro p-1.5">
                        <div class="font-bold">Total Steps</div>
                        <div id="stepCount">{{ stepCount }}</div>
                    </div>
                </div>

                <label class="block mb-1 font-bold">Register State</label>
                <pre
                    id="regOutput"
                    class="retro p-1.5 mb-2 overflow-auto whitespace-pre-wrap"
                    >{{ registerOutput }}</pre
                >

                <!-- <div class="grid grid-cols-3 gap-1.5 mt-auto"> -->
                <div class="grid grid-cols-3 gap-4 mt-auto">
                    <RetroButton @click="clearRegisters"> Clear </RetroButton>
                    <RetroButton @click="copyRegisters"> Copy </RetroButton>
                    <RetroButton @click="exportResults"> Export </RetroButton>
                </div>
            </RetroCard>
        </div>
    </div>
</template>
