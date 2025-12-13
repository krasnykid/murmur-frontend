import type {
  URMExecutionPayload,
  URMResult,
  URMFunctionLibrary,
} from "../types/urm.types";

export class URMApiService {
  static async fetchLibrary(): Promise<URMFunctionLibrary> {
    const res = await fetch("/api/library", {
      method: "GET",
    });

    if (!res.ok) {
      throw new Error("Failed to fetch library");
    }

    const data = await res.json();

    return data.data.reduce((acc: URMFunctionLibrary, item: any) => {
      acc[item.name] = {
        initIndex: item.initIndex,
        body: item.body,
      };
      return acc;
    }, {} as URMFunctionLibrary);
  }

  static async executeProgram(
    payload: URMExecutionPayload,
  ): Promise<URMResult> {
    const res = await fetch("/api/execute", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    const data: URMResult = await res.json();

    return data;
  }
}
