import { ref, computed, readonly } from "vue";
import type {
  URMResult,
  ExecutionStatus,
  Registers,
  URMFunctionLibrary,
  URMExecutionPayload,
  URMState,
} from "../types/urm.types";
import { URMApiService } from "../services/urm.api";
import { URMUtils } from "../utils/urm.utils.ts";

export function useURMExecution() {
  const status = ref<ExecutionStatus>("NEUTRAL");
  const statusText = ref("Ready to execute");
  const result = ref("-");
  const stepCount = ref("-");
  const finalRegisters = ref("No execution yet");
  const lastResult = ref<URMResult | null>(null);
  const trace = ref<URMState[]>([]);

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
    if (data.status == "ok") {
      lastResult.value = data;

      // Operation Trace
      trace.value = data.trace || [];

      // Status Field
      statusText.value = "Executed successfully!";

      // Color
      status.value = "GOOD";

      // Result Field
      result.value = String(data.finalRegisters[0] || 0);

      // Steps Taken
      stepCount.value = String(data.totalSteps || 0);

      // Final Registers Field
      finalRegisters.value = Object.entries(data.finalRegisters)
        .map(([key, value]) => `${key}: ${value}`) // Create "key: value" strings
        .join("\n"); // Join them with newlines
      // Steps Taken Field
    } else if (data.status == "error") {
      // Status Field
      statusText.value = data.errors?.join("\n") || "Unknown Error";

      // Operation Trace
      trace.value = [];

      // Color
      status.value = "BAD";
    } else {
      console.log("Result Status Unknown");

      // Operation Trace
      trace.value = [];
    }
  }

  async function executeProgram(
    code: string,
    stepLimit: number,
    indexBase: number,
    initRegsRaw: string,
    functions: URMFunctionLibrary,
  ): Promise<void> {
    statusText.value = "Executing...";

    if (isNaN(stepLimit) || stepLimit <= 0) {
      statusText.value = "Step Limit must be a positive number.";
      status.value = "BAD";
      throw new Error("Invalid step limit");
    }

    const registers: Registers = URMUtils.parseInitialRegisters(initRegsRaw);

    const payload: URMExecutionPayload = {
      code,
      stepLimit,
      indexBase,
      registers,
      functions,
    };

    const data = await URMApiService.executeProgram(payload);
    updateResultDisplay(data);
  }

  function clearResults(): void {
    result.value = "-";
    stepCount.value = "-";
    finalRegisters.value = "No execution yet";
    statusText.value = "Ready to execute";
    lastResult.value = null;
    trace.value = [];
    status.value = "NEUTRAL";
  }

  return {
    status,
    statusText,
    resultValue: result,
    stepCount,
    registerOutput: finalRegisters,
    lastResult,
    trace: readonly(trace),
    getStatusClass,
    executeProgram,
    clearResults,
  };
}
