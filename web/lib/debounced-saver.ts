export type SendChanges<T> = (changes: Partial<T>) => Promise<{ ok: boolean; error?: string }>;

interface DebouncedSaverOptions<T> {
  delayMs?: number;
  maxWaitMs?: number;
  onError?: (message: string, failed: Partial<T>) => void;
}

export class DebouncedSaver<T extends object> {
  private pending: Partial<T> = {};
  private sent: Partial<T> = {};
  private inflight: Partial<T> = {};
  private timer: ReturnType<typeof setTimeout> | null = null;
  private firstAt: number | null = null;
  private sending: Promise<void> | null = null;
  private readonly delayMs: number;
  private readonly maxWaitMs: number;

  constructor(
    private readonly send: SendChanges<T>,
    private readonly options: DebouncedSaverOptions<T> = {},
  ) {
    this.delayMs = options.delayMs ?? 400;
    this.maxWaitMs = options.maxWaitMs ?? 2000;
  }

  queue(changes: Partial<T>, saved: Partial<T> = {}): void {
    for (const key of Object.keys(changes) as (keyof T)[]) {
      const known = key in this.inflight ? this.inflight[key] : key in this.sent ? this.sent[key] : saved[key];
      if (changes[key] === known) {
        this.pending = Object.fromEntries(Object.entries(this.pending).filter(([k]) => k !== key)) as Partial<T>;
      } else {
        this.pending[key] = changes[key];
      }
    }
    if (Object.keys(this.pending).length === 0) {
      this.disarm();
      this.firstAt = null;
      return;
    }
    this.firstAt ??= Date.now();
    this.arm();
  }

  flush(): Promise<void> {
    this.disarm();
    if (this.sending) return this.sending;
    this.sending = this.drain().finally(() => {
      this.sending = null;
    });
    return this.sending;
  }

  flushWhenHidden(): () => void {
    const onHide = () => {
      if (document.visibilityState === "hidden") void this.flush();
    };
    document.addEventListener("visibilitychange", onHide);
    return () => document.removeEventListener("visibilitychange", onHide);
  }

  private async drain(): Promise<void> {
    while (Object.keys(this.pending).length > 0) {
      const changes = this.pending;
      this.pending = {};
      this.firstAt = null;
      this.inflight = changes;
      let result: { ok: boolean; error?: string };
      try {
        result = await this.send(changes);
      } catch {
        result = { ok: false, error: "Couldn't reach the server." };
      }
      this.inflight = {};
      if (result.ok) {
        this.sent = { ...this.sent, ...changes };
      } else {
        this.sent = {};
        this.options.onError?.(result.error ?? "Couldn't save your changes.", changes);
      }
    }
  }

  private arm(): void {
    this.disarm();
    const waited = Date.now() - (this.firstAt ?? Date.now());
    this.timer = setTimeout(() => void this.flush(), Math.max(0, Math.min(this.delayMs, this.maxWaitMs - waited)));
  }

  private disarm(): void {
    if (this.timer) clearTimeout(this.timer);
    this.timer = null;
  }
}
