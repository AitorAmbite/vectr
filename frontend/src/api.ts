import * as WailsAPI from "../bindings/vectr/services/apiservice";
import type {
  BenchmarkConfig,
  BenchmarkResult,
  RequestSpec,
  ResponseResult,
  WorkspaceData,
} from "./types";

function isWailsRuntime(): boolean {
  if (typeof window === "undefined") return false;
  const w = window as unknown as Record<string, unknown>;
  const webkit = w.webkit as
    | { messageHandlers?: { external?: unknown } }
    | undefined;
  const chrome = w.chrome as { webview?: unknown } | undefined;
  return Boolean(webkit?.messageHandlers?.external || chrome?.webview);
}

async function fetchJson<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: {
      "Content-Type": "application/json",
      "X-Vectr-Bridge": "1",
    },
    ...init,
  });
  const data = await res.json();
  if (!res.ok) {
    throw new Error(data?.error || `HTTP ${res.status}`);
  }
  return data as T;
}

export const api = {
  async loadWorkspace(): Promise<WorkspaceData> {
    if (isWailsRuntime()) {
      return (await WailsAPI.LoadWorkspace()) as unknown as WorkspaceData;
    }
    return fetchJson<WorkspaceData>("/api/workspace");
  },

  async saveWorkspace(data: WorkspaceData): Promise<void> {
    if (isWailsRuntime()) {
      await WailsAPI.SaveWorkspace(data as never);
      return;
    }
    await fetchJson("/api/workspace", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  async sendRequest(
    request: RequestSpec,
    envId: string
  ): Promise<ResponseResult> {
    if (isWailsRuntime()) {
      return (await WailsAPI.SendRequest(
        request as never,
        envId
      )) as unknown as ResponseResult;
    }
    return fetchJson<ResponseResult>("/api/send", {
      method: "POST",
      body: JSON.stringify({ request, envId }),
    });
  },

  async cancelRequest(requestId: string): Promise<boolean> {
    if (isWailsRuntime()) {
      return WailsAPI.CancelRequest(requestId);
    }
    const res = await fetchJson<{ cancelled: boolean }>("/api/cancel", {
      method: "POST",
      body: JSON.stringify({ requestId }),
    });
    return res.cancelled;
  },

  async exportCurl(request: RequestSpec, envId: string): Promise<string> {
    if (isWailsRuntime()) {
      return WailsAPI.ExportCurl(request as never, envId);
    }
    const res = await fetchJson<{ curl: string }>("/api/curl/export", {
      method: "POST",
      body: JSON.stringify({ request, envId }),
    });
    return res.curl;
  },

  async importCurl(raw: string): Promise<RequestSpec> {
    if (isWailsRuntime()) {
      return (await WailsAPI.ImportCurl(raw)) as unknown as RequestSpec;
    }
    return fetchJson<RequestSpec>("/api/curl/import", {
      method: "POST",
      body: JSON.stringify({ raw }),
    });
  },

  async exportCollections(collectionId = ""): Promise<string> {
    if (isWailsRuntime()) {
      return WailsAPI.ExportCollections(collectionId);
    }
    const qs = collectionId
      ? `?collectionId=${encodeURIComponent(collectionId)}`
      : "";
    const res = await fetchJson<{ json: string }>(
      `/api/collections/export${qs}`
    );
    const blob = new Blob([res.json], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "vectr-collections.json";
    a.click();
    URL.revokeObjectURL(url);
    return "vectr-collections.json";
  },

  async importCollections(): Promise<WorkspaceData> {
    if (isWailsRuntime()) {
      return (await WailsAPI.ImportCollections()) as unknown as WorkspaceData;
    }
    return new Promise((resolve, reject) => {
      const input = document.createElement("input");
      input.type = "file";
      input.accept = ".json,application/json";
      input.onchange = async () => {
        const file = input.files?.[0];
        if (!file) return reject(new Error("cancelled"));
        try {
          const raw = await file.text();
          const ws = await fetchJson<WorkspaceData>("/api/collections/import", {
            method: "POST",
            body: JSON.stringify({ raw }),
          });
          resolve(ws);
        } catch (err) {
          reject(err);
        }
      };
      input.click();
    });
  },

  async pickFile(): Promise<string> {
    if (isWailsRuntime()) {
      return WailsAPI.PickFile();
    }
    return "";
  },

  async saveResponseBody(
    content: string,
    suggestedName: string
  ): Promise<string> {
    if (isWailsRuntime()) {
      return WailsAPI.SaveResponseBody(content, suggestedName);
    }
    const blob = new Blob([content], { type: "application/octet-stream" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = suggestedName;
    a.click();
    URL.revokeObjectURL(url);
    return suggestedName;
  },

  async runBenchmark(
    request: RequestSpec,
    envId: string,
    cfg: BenchmarkConfig
  ): Promise<BenchmarkResult> {
    if (isWailsRuntime()) {
      return (await WailsAPI.RunBenchmark(
        request as never,
        envId,
        cfg as never
      )) as unknown as BenchmarkResult;
    }
    throw new Error("Benchmark requires desktop runtime");
  },

  async cancelBenchmark(requestId: string): Promise<boolean> {
    if (isWailsRuntime()) {
      return WailsAPI.CancelBenchmark(requestId);
    }
    return false;
  },

  async importOpenAPIURL(specUrl: string): Promise<WorkspaceData> {
    if (isWailsRuntime()) {
      return (await WailsAPI.ImportOpenAPIURL(
        specUrl
      )) as unknown as WorkspaceData;
    }
    throw new Error("OpenAPI URL import requires desktop runtime");
  },
};
