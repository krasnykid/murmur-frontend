// Machine registers map
export interface Registers {
  [key: number]: number;
}

// Library map, key is name
export interface URMFunctionLibrary {
  [key: string]: { initIndex: number; body: string };
}

// Response package
export interface URMResult {
  result: number;
  stepsTaken: number;
  registers: Registers;
  error?: string;
}

// Request package
export interface URMExecutionPayload {
  code: string;
  functions: URMFunctionLibrary;
  maxSteps: number;
  initRegs: Registers;
  initOpIndex: number;
}

export type ExecutionStatus = "GOOD" | "BAD" | "NEUTRAL";
