<script setup lang="ts">
import { ref, watch, computed } from "vue";
import RetroCard from "./RetroCard.vue";
import RetroItem from "./RetroItem.vue";
import RetroSeparator from "./RetroSeparator.vue";
import RetroIconButton from "./RetroIconButton.vue";
import CodeEditor from "./CodeEditor.vue";
import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";
import { Slider } from "@/components/ui/slider";
import type { URMState } from "../types/urm.types";

interface Props {
    stepLimit: number;
    initialOperation: number;
    initRegsRaw: string;
    steps: number;
    trace: URMState[];
    isTraceStale: boolean;
}

const props = defineProps<Props>();

const currentStep = ref([0]);
const goToLastStepAfterRun = ref(false);

const programHasRun = computed(() => props.trace && props.trace.length > 0);
const programHasFreshTrace = computed(
    () => programHasRun.value && !props.isTraceStale,
);

const selectedStep = computed(() => {
    const stepIndex = currentStep.value[0];
    if (props.trace && stepIndex < props.trace.length) {
        return props.trace[stepIndex];
    }
    return null;
});

watch(
    () => props.trace,
    (newTrace) => {
        console.log(
            "Trace updated in ProgramPanel. New length:",
            newTrace?.length,
        );
        if (goToLastStepAfterRun.value) {
            currentStep.value = [newTrace.length > 0 ? newTrace.length - 1 : 0];
            goToLastStepAfterRun.value = false;
        }
    },
);

watch(selectedStep, (newStep) => {
    if (editorRef.value) {
        const line = newStep ? newStep.lineIndex : null;
        editorRef.value.highlightLine(line);
    }
});

const emit = defineEmits<{
    "update:stepLimit": [value: number];
    "update:initialOperation": [value: number];
    "update:initRegsRaw": [value: string];
    run: [];
    download: [];
    copy: [];
    save: [];
    "code-changed": [];
}>();

const editorRef = ref<InstanceType<typeof CodeEditor> | null>(null);

function getCode(): string {
    return editorRef.value?.getCode() || "";
}

function setCode(code: string): void {
    editorRef.value?.setCode(code);
}

function goToFirstStep() {
    currentStep.value = [0];
}

function goToPreviousStep() {
    currentStep.value = [Math.max(0, currentStep.value[0] - 1)];
}

function goToNextStepOrRun() {
    if (programHasFreshTrace.value) {
        const nextStep = currentStep.value[0] + 1;
        if (nextStep < props.trace.length) {
            currentStep.value = [nextStep];
        }
    } else {
        emit("run");
    }
}

function goToLastStepOrRun() {
    if (programHasFreshTrace.value) {
        currentStep.value = [props.trace.length - 1];
    } else {
        goToLastStepAfterRun.value = true;
        emit("run");
    }
}

defineExpose({
    getCode,
    setCode,
});
</script>

<template>
    <RetroCard>
        <h2 class="uppercase select-none text-lg font-fancy font-bold">
            Main Program
        </h2>
        <RetroSeparator />

        <div class="flex flex-col gap-4">
            <RetroItem label="Code">
                <CodeEditor
                    ref="editorRef"
                    @download="emit('download')"
                    @copy="emit('copy')"
                    @save="emit('save')"
                    @code-changed="emit('code-changed')"
                />
            </RetroItem>

            <div class="flex flex-wrap gap-4 mt-2">
                <RetroItem label="Step Limit">
                    <input
                        type="number"
                        min="1"
                        max="100000"
                        class="w-full h-10 px-2 retro retro-focus outline-none retro-hover font-mono bg-gray-100"
                        :value="props.stepLimit"
                        @input="
                            emit(
                                'update:stepLimit',
                                Number(
                                    ($event.target as HTMLInputElement).value,
                                ),
                            )
                        "
                    />
                </RetroItem>
                <RetroItem label="Initial Operation Index">
                    <select
                        class="w-full h-10 px-2 retro retro-hover outline-none font-mono bg-gray-100"
                        :value="props.initialOperation"
                        @change="
                            emit(
                                'update:initialOperation',
                                Number(
                                    ($event.target as HTMLSelectElement).value,
                                ),
                            )
                        "
                    >
                        <option :value="0">0</option>
                        <option :value="1">1</option>
                    </select>
                </RetroItem>
            </div>

            <RetroItem label="Initial Register">
                <input
                    type="text"
                    placeholder="e.g., 1:5, 2:10, 3:15"
                    class="w-full h-10 px-2 retro outline-none retro-focus retro-hover font-mono bg-gray-100"
                    :value="props.initRegsRaw"
                    @input="
                        emit(
                            'update:initRegsRaw',
                            ($event.target as HTMLInputElement).value,
                        )
                    "
                />
            </RetroItem>

            <div
                v-if="selectedStep"
                class="relative mt-2 p-2 retro font-mono text-sm"
            >
                <div
                    v-if="isTraceStale"
                    class="absolute inset-0 flex items-center justify-center z-10"
                >
                    <button
                        @click="emit('run')"
                        class="p-2 retro bg-yellow-200 text-yellow-900 font-bold uppercase hover:bg-yellow-300"
                    >
                        OUTDATED, RERUN
                    </button>
                </div>
                <div :class="{ 'opacity-50': isTraceStale }">
                    <h3 class="font-bold uppercase">
                        Step {{ currentStep[0] + 1 }} Details
                    </h3>
                    <RetroSeparator class="my-2" />
                    <div>
                        <strong>Instruction:</strong>
                        {{ selectedStep.instruction }}
                    </div>
                    <div>
                        <strong>Line Index:</strong>
                        {{ selectedStep.lineIndex + 1 }}
                    </div>
                    <div>
                        <strong>Registers:</strong>
                        <div class="flex flex-row flex-wrap gap-2 mt-1">
                            <div
                                v-for="(value, key) in selectedStep.registers"
                                :key="key"
                                class="p-1 px-2 retro font-mono text-xs bg-gray-100"
                            >
                                <span class="font-bold">R{{ key }}:</span>
                                <span>{{ value }}</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
            <div v-else class="mt-2 p-2 retro font-mono text-sm text-gray-500">
                Move slider to see step details.
            </div>

            <div class="flex flex-wrap gap-4 mt-2">
                <RetroIconButton
                    @click="goToFirstStep"
                    :disabled="!programHasRun"
                    class="w-8 h-8"
                >
                    <FontAwesomeIcon :icon="['fas', 'backward-step']" />
                </RetroIconButton>
                <RetroIconButton
                    @click="goToPreviousStep"
                    :disabled="!programHasRun"
                    class="w-8 h-8"
                >
                    <FontAwesomeIcon
                        style="transform: scaleX(-1)"
                        :icon="['fas', 'play']"
                    />
                </RetroIconButton>
                <RetroIconButton @click="goToNextStepOrRun" class="w-8 h-8">
                    <FontAwesomeIcon :icon="['fas', 'play']" />
                </RetroIconButton>
                <RetroIconButton @click="goToLastStepOrRun" class="w-8 h-8">
                    <FontAwesomeIcon :icon="['fas', 'forward-step']" />
                </RetroIconButton>
            </div>
            <div class="flex my-3">
                <Slider
                    v-model="currentStep"
                    :min="0"
                    :default="0"
                    :max="trace.length > 0 ? trace.length - 1 : 0"
                    :step="1"
                    :disabled="trace.length <= 1"
                />
            </div>
        </div>
    </RetroCard>
</template>
