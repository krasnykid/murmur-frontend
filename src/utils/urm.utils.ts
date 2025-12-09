import type { Registers } from "../types/urm.types";

export class URMUtils {
  static parseInitialRegisters(raw: string): Registers {
    const initRegs: Registers = {};

    if (raw.trim() === "") {
      return initRegs;
    }

    const pairs = raw.split(",");
    for (const p of pairs) {
      const [k, v] = p.split(":");
      const regIndex = parseInt(k?.trim() ?? "", 10);
      const regValue = parseInt(v?.trim() ?? "", 10);

      if (!isNaN(regIndex) && regIndex >= 0 && !isNaN(regValue)) {
        initRegs[regIndex] = regValue;
      } else {
        throw new Error("Invalid initial register format.");
      }
    }

    return initRegs;
  }

  static downloadText(content: string, filename: string = "script.txt"): void {
    const blob = new Blob([content], { type: "text/plain" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
  }

  static async copyToClipboard(text: string): Promise<void> {
    await navigator.clipboard.writeText(text);
  }

  static exportJSON(data: any, filename: string = "export.json"): void {
    const json = JSON.stringify(data, null, 2);
    const blob = new Blob([json], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  }
}
