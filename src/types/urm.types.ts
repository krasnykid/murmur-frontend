// Machine registers map
export interface Registers {
  [key: number]: number;
}

// Library map, key is name
export interface URMFunctionLibrary {
  [key: string]: { initIndex: number; body: string };
}

export interface URMState {
  stepCount: number;
  lineIndex: number;
  instruction: string;
  registers: Record<number, number>;
}

// Response package
export interface URMResult {
  status: string;
  errors?: string[];
  finalRegisters: Record<number, string>;
  totalSteps: number;
  trace: URMState[];
}

// Request package
export interface URMExecutionPayload {
  code: string;
  stepLimit: number;
  indexBase: number;
  registers: Registers;
  functions: URMFunctionLibrary;
}

export type ExecutionStatus = "GOOD" | "BAD" | "NEUTRAL";
