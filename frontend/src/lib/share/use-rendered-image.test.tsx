// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";

import { useRenderedImage } from "@/lib/share/use-rendered-image";

const blob = (label: string) => new Blob([label]);
let n = 0;
beforeEach(() => {
  n = 0;
  URL.createObjectURL = vi.fn(() => `blob:${++n}`);
  URL.revokeObjectURL = vi.fn();
});

describe("useRenderedImage", () => {
  it("stays idle while inactive and renders nothing", () => {
    const render = vi.fn();
    const { result } = renderHook(() => useRenderedImage("a", false, render));
    expect(result.current.state.status).toBe("idle");
    expect(render).not.toHaveBeenCalled();
  });

  it("renders, exposes the blob and URL, and revokes the URL when deactivated", async () => {
    const render = vi.fn().mockResolvedValue(blob("a"));
    const { result, rerender } = renderHook(({ active }) => useRenderedImage("a", active, render), { initialProps: { active: true } });
    expect(result.current.state.status).toBe("rendering");
    await waitFor(() => expect(result.current.state.status).toBe("ready"));
    expect(result.current.state).toMatchObject({ url: "blob:1" });
    rerender({ active: false });
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:1");
    expect(result.current.state.status).toBe("idle");
  });

  it("re-renders when the spec changes, never showing the old image for the new spec", async () => {
    const render = vi.fn((spec: string) => Promise.resolve(blob(spec)));
    const { result, rerender } = renderHook(({ spec }) => useRenderedImage(spec, true, render), { initialProps: { spec: "a" } });
    await waitFor(() => expect(result.current.state.status).toBe("ready"));
    rerender({ spec: "b" });
    expect(result.current.state.status).toBe("rendering");
    await waitFor(() => expect(result.current.state).toMatchObject({ status: "ready", url: "blob:2" }));
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:1");
  });

  it("reports a failure and renders again on retry", async () => {
    const render = vi.fn().mockRejectedValueOnce(new Error("x")).mockResolvedValue(blob("a"));
    const { result } = renderHook(() => useRenderedImage("a", true, render));
    await waitFor(() => expect(result.current.state.status).toBe("error"));
    act(() => result.current.retry());
    await waitFor(() => expect(result.current.state.status).toBe("ready"));
    expect(render).toHaveBeenCalledTimes(2);
  });

  it("ignores a render that finishes after the card changed", async () => {
    let resolveFirst: (value: Blob) => void = () => undefined;
    const render = vi.fn().mockImplementationOnce(() => new Promise<Blob>((resolve) => (resolveFirst = resolve))).mockResolvedValue(blob("b"));
    const { result, rerender } = renderHook(({ spec }) => useRenderedImage(spec, true, render), { initialProps: { spec: "a" } });
    rerender({ spec: "b" });
    await waitFor(() => expect(result.current.state.status).toBe("ready"));
    await act(async () => resolveFirst(blob("late")));
    expect(URL.createObjectURL).toHaveBeenCalledTimes(1);
  });
});
