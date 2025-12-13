<script setup lang="ts">
import { ref } from "vue";
import RetroCard from "./RetroCard.vue";
import RetroItem from "./RetroItem.vue";
import RetroSeparator from "./RetroSeparator.vue";
import RetroIconButton from "./RetroIconButton.vue";
import CodeEditor from "./CodeEditor.vue";
import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";
import { Slider } from "@/components/ui/slider";

interface Props {
    stepLimit: number;
    initialOperation: number;
    initRegsRaw: string;
}

const props = defineProps<Props>();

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
            <div class="flex my-2">
                <Slider :default="[100]" :max="100" :step="1" />
            </div>
        </div>
    </RetroCard>
</template>
