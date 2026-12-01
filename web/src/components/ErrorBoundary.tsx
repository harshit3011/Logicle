import { Component, type ErrorInfo, type ReactNode } from "react";

/** Last-resort catch for render errors: a calm message instead of a blank page. */
export class ErrorBoundary extends Component<{ children: ReactNode }, { error: Error | null }> {
  state = { error: null as Error | null };

  static getDerivedStateFromError(error: Error) {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("Render error", error, info.componentStack);
  }

  render() {
    if (!this.state.error) return this.props.children;
    return (
      <div role="alert" className="space-y-3 py-12 text-center">
        <p className="text-lg font-semibold">Something broke while drawing this page.</p>
        <p className="text-sm text-muted">Your progress is saved in this browser. Reloading usually fixes it.</p>
        <button
          type="button"
          onClick={() => window.location.reload()}
          className="h-9 rounded-md border border-border bg-surface-2 px-4 text-sm font-medium hover:border-muted"
        >
          Reload
        </button>
      </div>
    );
  }
}
