<script setup lang="ts">
import { ref, onMounted, nextTick, watch, computed } from "vue";
import type { URMFunctionLibrary } from "../types/urm.types";
import RetroCard from "./RetroCard.vue";
import RetroItem from "./RetroItem.vue";
import RetroIconButton from "./RetroIconButton.vue";
import RetroSeparator from "./RetroSeparator.vue";
import { FontAwesomeIcon } from "@fortawesome/vue-fontawesome";
import { URMUtils } from "../utils/urm.utils";
import { toast } from "vue-sonner";

interface Props {
    functions: URMFunctionLibrary;
}

const props = defineProps<Props>();

const emit = defineEmits<{
    "edit-function": [code: string];
}>();

// State
const expandedItems = ref<Record<string, boolean>>({});
const overflowState = ref<Record<string, boolean>>({});
const contentRefs = ref<Record<string, HTMLElement | null>>({});

// Sort functions alphabetically by key (name)
const sortedFunctions = computed(() => {
    return Object.entries(props.functions).sort((a, b) =>
        a[0].localeCompare(b[0]),
    );
});

const handleCopy = (body: string) => {
    URMUtils.copyToClipboard(body);
    toast.success("Function body copied to clipboard!");
};

const toggleExpand = (name: string | number) => {
    const key = String(name);
    expandedItems.value[key] = !expandedItems.value[key];
};

const checkOverflows = async () => {
    await nextTick();
    Object.entries(contentRefs.value).forEach(([name, el]) => {
        if (el) {
            overflowState.value[name] = el.scrollHeight > 96;
        }
    });
};

onMounted(() => {
    checkOverflows();
});

watch(
    () => props.functions,
    () => {
        checkOverflows();
    },
    { deep: true },
);
</script>

<template>
    <RetroCard>
        <h2 class="select-none text-lg uppercase font-fancy font-bold">
            Function Library
        </h2>
        <RetroSeparator />

        <RetroItem class="flex flex-col">
            <template v-if="sortedFunctions.length > 0">
                <div
                    v-for="([name, func], index) in sortedFunctions"
                    :key="name"
                    :class="[
                        'p-2 w-full h-full relative group',
                        index % 2 === 1 ? 'bg-gray-200' : '',
                    ]"
                >
                    <div class="font-sans font-bold">{{ name }}</div>

                    <pre
                        :ref="
                            (el) =>
                                (contentRefs[String(name)] = el as HTMLElement)
                        "
                        :class="[
                            'text-sm text-gray-600 overflow-hidden transition-all',
                            expandedItems[String(name)] ||
                            !overflowState[String(name)]
                                ? ''
                                : 'max-h-24 mask-[linear-gradient(to_bottom,black_4.5rem,transparent_6rem)] mask-size-[100%_6rem] mask-no-repeat',
                        ]"
                        >{{ func.body }}</pre
                    >

                    <div
                        class="absolute top-4 right-4 hidden opacity-80 group-hover:flex gap-2"
                    >
                        <RetroIconButton
                            class="w-8 h-8"
                            @click="emit('edit-function', func.body)"
                        >
                            <FontAwesomeIcon :icon="['fas', 'pen-to-square']" />
                        </RetroIconButton>
                        <RetroIconButton
                            @click="handleCopy(func.body)"
                            class="w-8 h-8"
                        >
                            <FontAwesomeIcon :icon="['fas', 'copy']" />
                        </RetroIconButton>

                        <RetroIconButton
                            class="w-8 h-8 disabled:opacity-30 disabled:cursor-not-allowed"
                            @click="toggleExpand(name)"
                            :disabled="!overflowState[String(name)]"
                        >
                            <FontAwesomeIcon
                                :icon="[
                                    'fas',
                                    expandedItems[String(name)]
                                        ? 'chevron-up'
                                        : 'chevron-down',
                                ]"
                            />
                        </RetroIconButton>

                        <RetroIconButton class="w-8 h-8">
                            <FontAwesomeIcon :icon="['fas', 'xmark']" />
                        </RetroIconButton>
                    </div>
                </div>
            </template>

            <div v-else class="retro p-2 font-sans italic">
                No functions saved yet
            </div>
        </RetroItem>
    </RetroCard>
</template>
