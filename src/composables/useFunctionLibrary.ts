import { ref, computed } from "vue";
import type { URMFunctionLibrary } from "../types/urm.types";
import { URMApiService } from "../services/urm.api";

export function useFunctionLibrary() {
  const savedFunctions = ref<URMFunctionLibrary>({});
  const presetFunctions = ref<URMFunctionLibrary>({});

  const allFunctions = computed(() => ({
    ...presetFunctions.value,
    ...savedFunctions.value,
  }));

  async function loadPresetFunctions(): Promise<void> {
    presetFunctions.value = await URMApiService.fetchLibrary();
  }

  function saveFunction(
    name: string,
    code: string,
    initIndex: number = 0,
  ): void {
    const trimmedName = name.trim();
    if (trimmedName) {
      savedFunctions.value = {
        ...savedFunctions.value,
        [trimmedName]: {
          initIndex,
          body: code,
        },
      };
    }
  }

  function deleteFunction(name: string): void {
    const { [name]: _, ...rest } = savedFunctions.value;
    savedFunctions.value = rest;
  }

  return {
    savedFunctions,
    presetFunctions,
    allFunctions,
    loadPresetFunctions,
    saveFunction,
    deleteFunction,
  };
}
