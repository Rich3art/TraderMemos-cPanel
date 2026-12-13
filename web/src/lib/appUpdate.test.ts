import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import {
  computeVersionMismatch,
  initAppUpdates,
  swDismissSignature,
  type SerwistLike,
  useAppUpdate,
} from "./appUpdate";

vi.mock("./hooks/useApiHealth", () => ({
  fetchApiHealth: vi.fn<() => Promise<{ version: string } | null>>(async () => null),
}));

import { fetchApiHealth } from "./hooks/useApiHealth";

afterEach(() => {
  useAppUpdate.setState({
    swReady: false,
    checking: false,
    lastCheckedAt: null,
    remote: null,
    apiVersion: null,
    webBehind: false,
    apiBehind: false,
    versionMismatch: false,
    remoteNewer: false,
    checkError: null,
    dismissed: false,
  });
  localStorage.clear();
  vi.restoreAllMocks();
});

describe("computeVersionMismatch", () => {
  it("flags differing web and api versions", () => {
    expect(computeVersionMismatch("0.1.9", "0.1.10")).toBe(true);
    expect(computeVersionMismatch("v0.1.10", "0.1.10")).toBe(false);
    expect(computeVersionMismatch("0.1.10", "0.1.10")).toBe(false);
  });

  it("ignores missing or dev versions", () => {
    expect(computeVersionMismatch(null, "0.1.10")).toBe(false);
    expect(computeVersionMismatch("dev", "0.1.10")).toBe(false);
    expect(computeVersionMismatch("0.1.10", "dev")).toBe(false);
    expect(computeVersionMismatch("", "0.1.10")).toBe(false);
  });
});

describe("dismiss", () => {
  it("persists across page loads while the same build's worker is waiting", () => {
    useAppUpdate.getState().setSwReady(true);
    expect(useAppUpdate.getState().dismissed).toBe(false);

    useAppUpdate.getState().dismiss();
    expect(useAppUpdate.getState().dismissed).toBe(true);

    // Fresh page load: in-memory state resets, then "waiting" fires again.
    useAppUpdate.setState({ swReady: false, dismissed: false });
    useAppUpdate.getState().setSwReady(true);
    expect(useAppUpdate.getState().dismissed).toBe(true);
  });

  it("resurfaces once the running build changes", () => {
    // A dismissal recorded on a previous build never matches this build's
    // signature, so the next waiting worker shows the toast again.
    localStorage.setItem("tradermemos-update-dismissed-version", "sw@0.0.0-previous");
    expect(swDismissSignature()).not.toBe("sw@0.0.0-previous");
    useAppUpdate.getState().setSwReady(true);
    expect(useAppUpdate.getState().dismissed).toBe(false);
  });

  it("is untouched by local service-worker and API checks", async () => {
    useAppUpdate.getState().setSwReady(true);
    useAppUpdate.getState().dismiss();

    vi.mocked(fetchApiHealth).mockResolvedValue({ status: "ok", version: "99.0.0" });
    await useAppUpdate.getState().checkForUpdates();
    expect(useAppUpdate.getState().versionMismatch).toBe(true);
    expect(useAppUpdate.getState().remote).toBeNull();
    expect(useAppUpdate.getState().remoteNewer).toBe(false);
    expect(useAppUpdate.getState().dismissed).toBe(true);
  });
});

describe("initAppUpdates", () => {
  it("marks swReady when waiting fires", async () => {
    Object.defineProperty(globalThis.navigator, "serviceWorker", {
      configurable: true,
      value: {},
    });
    const listeners = new Map<string, () => void>();
    const serwist: SerwistLike = {
      register: vi.fn<() => Promise<ServiceWorkerRegistration | undefined>>(async () => undefined),
      update: vi.fn<() => Promise<void>>(async () => undefined),
      messageSkipWaiting: vi.fn<(...args: any[]) => any>(),
      addEventListener: (type, listener) => {
        listeners.set(type, listener);
      },
    };
    await initAppUpdates(async () => serwist);
    expect(serwist.register).toHaveBeenCalledOnce();
    listeners.get("waiting")?.();
    expect(useAppUpdate.getState().swReady).toBe(true);
  });
});
