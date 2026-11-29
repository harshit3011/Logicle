import type { ComponentProps, CSSProperties, ReactNode } from "react";
import type { Topic } from "../lib/api";

type Variant = "primary" | "default" | "danger" | "invisible";

const variants: Record<Variant, string> = {
  primary: "bg-success text-on-accent border-transparent hover:brightness-110 disabled:brightness-75",
  default: "bg-surface-2 text-fg border-border hover:border-muted",
  danger: "bg-surface-2 text-danger border-border hover:bg-danger hover:text-on-accent",
  invisible: "bg-transparent text-accent border-transparent hover:bg-surface-2",
};

export function Button({
  variant = "default",
  className = "",
  size = "md",
  ...rest
}: ComponentProps<"button"> & { variant?: Variant; size?: "sm" | "md" | "lg" }) {
  const sizes = { sm: "h-8 px-3 text-sm", md: "h-9 px-4 text-sm", lg: "h-11 px-5 text-base" };
  return (
    <button
      type="button"
      className={`inline-flex select-none items-center justify-center gap-2 rounded-md border font-medium transition-[filter,background-color,border-color] disabled:cursor-not-allowed disabled:opacity-60 ${sizes[size]} ${variants[variant]} ${className}`}
      {...rest}
    />
  );
}

export function Card({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <div className={`rounded-md border border-border bg-canvas ${className}`}>{children}</div>;
}

/** Issue-label style chip in a topic's own color. */
export function TopicChip({ topic, className = "" }: { topic: Topic; className?: string }) {
  return (
    <Label color={topic.color} className={className}>
      <span aria-hidden>{topic.emoji}</span> {topic.name}
    </Label>
  );
}

/** Generic label pill. Without a color it's a neutral outline label. */
export function Label({ color, children, className = "" }: { color?: string; children: ReactNode; className?: string }) {
  const style: CSSProperties | undefined = color
    ? {
        backgroundColor: `color-mix(in srgb, ${color} 18%, transparent)`,
        borderColor: `color-mix(in srgb, ${color} 45%, transparent)`,
        color: `color-mix(in srgb, ${color} 62%, var(--label-mix))`,
      }
    : undefined;
  return (
    <span
      style={style}
      className={`inline-flex h-6 items-center gap-1 whitespace-nowrap rounded-full border px-2.5 text-xs font-medium ${
        color ? "" : "border-border text-muted"
      } ${className}`}
    >
      {children}
    </span>
  );
}

export function Spinner({ className = "" }: { className?: string }) {
  return (
    <span
      role="status"
      aria-label="Loading"
      className={`inline-block h-4 w-4 animate-spin rounded-full border-2 border-border border-t-muted ${className}`}
    />
  );
}

export function ErrorBox({ title, message, onRetry }: { title: string; message: string; onRetry?: () => void }) {
  return (
    <div role="alert" className="rounded-md border border-danger/50 bg-danger/10 p-4 text-sm">
      <p className="font-semibold text-danger">{title}</p>
      <p className="mt-1 text-fg">{message}</p>
      {onRetry && (
        <Button className="mt-3" size="sm" onClick={onRetry}>
          Try again
        </Button>
      )}
    </div>
  );
}
