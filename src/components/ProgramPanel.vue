<script setup lang="ts">
import { ref, watch, computed, toRaw } from "vue";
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
}

const props = defineProps<Props>();

const currentStep = ref([0]);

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
        currentStep.value = [0];
    },
);

const emit = defineEmits<{
    "update:stepLimit": [value: number];
    "update:initialOperation": [value: number];
    "update:initRegsRaw": [value: string];
    run: [];
    download: [];
    copy: [];
    save: [];
}>();

const editorRef = ref<InstanceType<typeof CodeEditor> | null>(null);

function getCode(): string {
    return editorRef.value?.getCode() || "";
}

function setCode(code: string): void {
    editorRef.value?.setCode(code);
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

            <div v-if="selectedStep" class="mt-2 p-2 retro font-mono text-sm">
                <h3 class="font-bold uppercase">
                    Step {{ currentStep[0] + 1 }} Details
                </h3>
                <RetroSeparator class="my-2" />
                <div>
                    <strong>Instruction:</strong> {{ selectedStep.instruction }}
                </div>
                <div>
                    <strong>Line Index:</strong>
                    {{ selectedStep.lineIndex + 1 }}
                </div>
                <div>
                    <strong>Registers:</strong>
                    <pre class="mt-1 p-2 bg-gray-100 overflow-x-auto">{{
                        toRaw(
                            Object.entries(selectedStep.registers)
                                .map(([key, value]) => `${key}: ${value}`)
                                .join("\n"),
                        )
                    }}</pre>
                </div>
            </div>
            <div v-else class="mt-2 p-2 retro font-mono text-sm text-gray-500">
                Move slider to see step details.
            </div>

            <div class="flex flex-wrap gap-4 mt-2">
                <RetroIconButton @click="emit('run')" class="w-8 h-8">
                    <FontAwesomeIcon :icon="['fas', 'backward-step']" />
                </RetroIconButton>
                <RetroIconButton @click="emit('run')" class="w-8 h-8">
                    <FontAwesomeIcon
                        style="transform: scaleX(-1)"
                        :icon="['fas', 'play']"
                    />
                </RetroIconButton>
                <RetroIconButton @click="emit('run')" class="w-8 h-8">
                    <FontAwesomeIcon :icon="['fas', 'play']" />
                </RetroIconButton>
                <RetroIconButton @click="emit('run')" class="w-8 h-8">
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
