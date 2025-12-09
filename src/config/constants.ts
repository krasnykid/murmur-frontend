export const APP_CONFIG = {
  name: "mURMur",
  description: "unlimited register machine",
  version: "1.0.0",
} as const;

export const EXECUTION_CONFIG = {
  defaultStepLimit: 1000,
  maxStepLimit: 100000,
  minStepLimit: 1,
  defaultInitialOperation: 1,
} as const;

export const EDITOR_CONFIG = {
  fontSize: "12px",
  fontFamily: "Space Mono, monospace",
  minHeight: "8rem",
} as const;

export const LAYOUT_CONFIG = {
  mobileBreakpoint: 1024,
  minColumnWidthPercent: 12,
  defaultColumnWidths: [33.33, 33.33, 33.33],
} as const;

export const SOCIAL_LINKS = [
  {
    href: "https://github.com/krasnykid/thesis",
    icon: ["fab", "github"] as const,
    label: "GitHub",
  },
  {
    href: "https://linkedin.com/",
    icon: ["fab", "linkedin"] as const,
    label: "LinkedIn",
  },
  {
    href: "https://wikipedia.com",
    icon: ["fab", "wikipedia-w"] as const,
    label: "Wikipedia",
  },
] as const;

export const API_ENDPOINTS = {
  library: "/api/library",
  run: "/api/run",
} as const;
