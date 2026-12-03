import { useCallback, useEffect, useRef, useState } from "react";

export interface QueryState<T> {
  data: T | undefined;
  error: unknown;
  /** True only until the first result; refetches keep showing the last data. */
  loading: boolean;
  refetch: () => void;
}

export interface QueryOptions<T> {
  /** Milliseconds between refetches given the current data, or null to stop polling. */
  pollMs?: number | null | ((data: T | undefined) => number | null);
  enabled?: boolean;
}

/**
 * Loads data, refetches on window focus and on an optional poll interval (spec 001, Behavior 5).
 * `key` restarts the query when it changes.
 */
export function useQuery<T>(
  key: string,
  load: (signal: AbortSignal) => Promise<T>,
  options: QueryOptions<T> = {},
): QueryState<T> {
  const { pollMs = null, enabled = true } = options;
  const [data, setData] = useState<T | undefined>(undefined);
  const [error, setError] = useState<unknown>(null);
  const [tick, setTick] = useState(0);
  const loadRef = useRef(load);
  loadRef.current = load;
  const pollRef = useRef(pollMs);
  pollRef.current = pollMs;
  const dataRef = useRef<T | undefined>(undefined);

  const refetch = useCallback(() => setTick((t) => t + 1), []);

  // biome-ignore lint/correctness/useExhaustiveDependencies: key and tick restart the query on purpose
  useEffect(() => {
    if (!enabled) return;
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    // Poll again after a success and after a failure alike, so one failed request does not freeze
    // a "Writing to chain" status; the interval follows the last good data.
    const schedule = () => {
      const poll = pollRef.current;
      const ms = typeof poll === "function" ? poll(dataRef.current) : poll;
      if (ms) timer = setTimeout(() => setTick((t) => t + 1), ms);
    };
    loadRef
      .current(controller.signal)
      .then((value) => {
        if (controller.signal.aborted) return;
        dataRef.current = value;
        setData(value);
        setError(null);
        schedule();
      })
      .catch((reason: unknown) => {
        if (controller.signal.aborted) return;
        setError(reason);
        schedule();
      });
    return () => {
      controller.abort();
      if (timer) clearTimeout(timer);
    };
  }, [key, tick, enabled]);

  useEffect(() => {
    if (!enabled) return;
    const onFocus = () => setTick((t) => t + 1);
    window.addEventListener("focus", onFocus);
    return () => window.removeEventListener("focus", onFocus);
  }, [enabled]);

  // Derived, not stored: a query enabled after mount shows its loading state too.
  return { data, error, loading: enabled && data === undefined && error == null, refetch };
}
