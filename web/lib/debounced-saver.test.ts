import { afterEach, beforeEach, describe, expect, it, vi } from "bun:test";
import { DebouncedSaver, type SendChanges } from "./debounced-saver";

interface Prefs {
  view: "list" | "table";
  group: "none" | "topic";
}

async function advance(ms: number) {
  vi.advanceTimersByTime(ms);
  for (let i = 0; i < 20; i++) await Promise.resolve();
}

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

function setup(ok = true) {
  const sent: Partial<Prefs>[] = [];
  const send: SendChanges<Prefs> = async (changes) => {
    sent.push(changes);
    return ok ? { ok } : { ok, error: "nope" };
  };
  return { saver: new DebouncedSaver<Prefs>(send, { delayMs: 400 }), sent };
}

describe("DebouncedSaver", () => {
  it("merges quick changes into one request carrying the last value of each field", async () => {
    const { saver, sent } = setup();
    for (const view of ["table", "list", "table"] as const) saver.queue({ view });
    saver.queue({ group: "topic" });
    await advance(400);
    expect(sent).toEqual([{ view: "table", group: "topic" }]);
  });

  it("sends nothing for a value the server already holds, even after changing your mind", async () => {
    const { saver, sent } = setup();
    saver.queue({ view: "list" }, { view: "list" });
    saver.queue({ group: "topic" }, { group: "none" });
    saver.queue({ group: "none" }, { group: "none" });
    await advance(400);
    expect(sent).toHaveLength(0);
  });

  it("after a failed save the next change is sent again, whatever it is", async () => {
    const { saver, sent } = setup(false);
    saver.queue({ view: "table" }, { view: "list" });
    await advance(400);
    saver.queue({ view: "table" }, { view: "list" });
    await advance(400);
    expect(sent).toEqual([{ view: "table" }, { view: "table" }]);
  });

  it("reports the failed request's changes and still sends what was queued while it was in flight", async () => {
    const sent: Partial<Prefs>[] = [];
    const failed: Partial<Prefs>[] = [];
    let release!: () => void;
    const gate = new Promise<void>((r) => (release = r));
    const saver = new DebouncedSaver<Prefs>(
      async (changes) => {
        sent.push(changes);
        if (sent.length === 1) {
          await gate;
          return { ok: false, error: "nope" };
        }
        return { ok: true };
      },
      { delayMs: 400, onError: (_m, f) => failed.push(f) },
    );
    saver.queue({ view: "table" });
    await advance(400);
    saver.queue({ group: "topic" });
    release();
    await advance(400);
    expect(failed).toEqual([{ view: "table" }]);
    expect(sent).toEqual([{ view: "table" }, { group: "topic" }]);
  });
  it("sends a change back to the original value made while the first change is still in flight", async () => {
    const sent: Partial<Prefs>[] = [];
    let release!: () => void;
    const gate = new Promise<void>((r) => (release = r));
    const saver = new DebouncedSaver<Prefs>(
      async (changes) => {
        sent.push(changes);
        if (sent.length === 1) await gate;
        return { ok: true };
      },
      { delayMs: 400 },
    );
    saver.queue({ view: "table" }, { view: "list" });
    await advance(400);
    saver.queue({ view: "list" }, { view: "list" });
    release();
    await advance(400);
    expect(sent).toEqual([{ view: "table" }, { view: "list" }]);
  });
});
