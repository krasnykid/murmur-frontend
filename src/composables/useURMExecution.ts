import { ref, computed } from "vue";
import type {
  URMResult,
  ExecutionStatus,
  Registers,
  URMFunctionLibrary,
} from "../types/urm.types";
import { URMApiService } from "../services/urm.api";
import { URMUtils } from "../utils/urm.utils.ts";

export function useURMExecution() {
  const status = ref<ExecutionStatus>("NEUTRAL");
  const statusText = ref("Ready to execute");
  const resultValue = ref("-");
  const stepCount = ref("-");
  const registerOutput = ref("No execution yet");
  const lastResult = ref<URMResult | null>(null);

  const getStatusClass = computed(() => {
    switch (status.value) {
      case "GOOD":
        return "font-bold bg-green-100 text-green-500";
      case "BAD":
        return "font-bold bg-red-100 text-red-500";
      case "NEUTRAL":
        return "bg-gray-100 text-black";
      default:
        return "";
    }
  });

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

  async function executeProgram(
    code: string,
    maxSteps: number,
    initOpIndex: number,
    initRegsRaw: string,
    functions: URMFunctionLibrary,
  ): Promise<void> {
    statusText.value = "Executing...";

    if (isNaN(maxSteps) || maxSteps <= 0) {
      statusText.value = "Step Limit must be a positive number.";
      status.value = "BAD";
      throw new Error("Invalid step limit");
    }

    const initRegs: Registers = URMUtils.parseInitialRegisters(initRegsRaw);

    const payload = {
      code,
      functions,
      maxSteps,
      initRegs,
      initOpIndex,
    };

    const data = await URMApiService.executeProgram(payload);
    updateResultDisplay(data);
  }

  function clearResults(): void {
    resultValue.value = "-";
    stepCount.value = "-";
    registerOutput.value = "No execution yet";
    statusText.value = "Ready to execute";
    lastResult.value = null;
    status.value = "NEUTRAL";
  }

  return {
    status,
    statusText,
    resultValue,
    stepCount,
    registerOutput,
    lastResult,
    getStatusClass,
    executeProgram,
    clearResults,
  };
}
