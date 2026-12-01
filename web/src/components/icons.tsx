// Small original line icons (16px grid). Deliberately generic shapes, not copies of any icon set.
import type { SVGProps } from "react";

type P = SVGProps<SVGSVGElement>;
const base = (p: P) => ({
  width: 16,
  height: 16,
  viewBox: "0 0 16 16",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 1.6,
  strokeLinecap: "round" as const,
  strokeLinejoin: "round" as const,
  "aria-hidden": true,
  ...p,
});

export const OpenIcon = (p: P) => (
  <svg {...base(p)}>
    <circle cx="8" cy="8" r="6" />
    <circle cx="8" cy="8" r="1.6" fill="currentColor" stroke="none" />
  </svg>
);

export const DoneIcon = (p: P) => (
  <svg {...base(p)}>
    <circle cx="4" cy="3.5" r="1.6" />
    <circle cx="4" cy="12.5" r="1.6" />
    <circle cx="12" cy="8.5" r="1.6" />
    <path d="M4 5.1v5.8M4 6.5c0 2 2 2 6.4 2" />
  </svg>
);

export const CheckIcon = (p: P) => (
  <svg {...base(p)}>
    <path d="M3 8.5l3.2 3L13 4.5" />
  </svg>
);

export const CrossIcon = (p: P) => (
  <svg {...base(p)}>
    <path d="M4 4l8 8M12 4l-8 8" />
  </svg>
);

export const ClockIcon = (p: P) => (
  <svg {...base(p)}>
    <circle cx="8" cy="8" r="6" />
    <path d="M8 4.8V8l2.2 1.4" />
  </svg>
);

export const BulbIcon = (p: P) => (
  <svg {...base(p)}>
    <path d="M5.5 10.5C4.3 9.6 3.5 8.3 3.5 6.8a4.5 4.5 0 019 0c0 1.5-.8 2.8-2 3.7v1.5h-5v-1.5zM6 14h4" />
  </svg>
);

export const CopyIcon = (p: P) => (
  <svg {...base(p)}>
    <rect x="5.5" y="5.5" width="8" height="8" rx="1.5" />
    <path d="M3 10.5V3.8C3 3.3 3.3 3 3.8 3h6.7" />
  </svg>
);

export const ShareIcon = (p: P) => (
  <svg {...base(p)}>
    <path d="M8 10V2.5M5 5.2L8 2.3l3 2.9M3.5 8.5v4.2c0 .5.3.8.8.8h7.4c.5 0 .8-.3.8-.8V8.5" />
  </svg>
);

export const FlameIcon = (p: P) => (
  <svg {...base(p)}>
    <path d="M8 14c2.5 0 4.5-1.8 4.5-4.3C12.5 6.5 9 5 9 1.8 6.6 3 5.5 5.2 5.8 7.3 4.9 6.9 4.3 6 4.2 5.2 3.7 6 3.5 7 3.5 8.2 3.5 11.8 5.5 14 8 14z" />
  </svg>
);

export const SunIcon = (p: P) => (
  <svg {...base(p)}>
    <circle cx="8" cy="8" r="2.8" />
    <path d="M8 1.5v1.3M8 13.2v1.3M1.5 8h1.3M13.2 8h1.3M3.4 3.4l.9.9M11.7 11.7l.9.9M3.4 12.6l.9-.9M11.7 4.3l.9-.9" />
  </svg>
);

export const MoonIcon = (p: P) => (
  <svg {...base(p)}>
    <path d="M13.2 9.6A5.6 5.6 0 0 1 6.4 2.8a5.6 5.6 0 1 0 6.8 6.8z" />
  </svg>
);
