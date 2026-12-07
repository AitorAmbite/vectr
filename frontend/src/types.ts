export type HttpMethod =
  | "GET"
  | "POST"
  | "PUT"
  | "PATCH"
  | "DELETE"
  | "HEAD"
  | "OPTIONS";

export const HTTP_METHODS: HttpMethod[] = [
  "GET",
  "POST",
  "PUT",
  "PATCH",
  "DELETE",
  "HEAD",
  "OPTIONS",
];

export interface KeyValue {
  id: string;
  key: string;
  value: string;
  enabled: boolean;
}

export interface AuthConfig {
  type: "none" | "bearer" | "basic" | "apikey";
  token: string;
  username: string;
  password: string;
  apiKeyName: string;
  apiKeyValue: string;
  apiKeyIn: "header" | "query";
}

export interface MultipartPart {
  id: string;
  key: string;
  value: string;
  type: "text" | "file";
  enabled: boolean;
}

export interface BodyConfig {
  type: "none" | "json" | "raw" | "urlencoded" | "multipart";
  content: string;
  formParams: KeyValue[];
  multipart: MultipartPart[];
}

export interface RequestSpec {
  id: string;
  name: string;
  collectionId: string;
  folder?: string;
  method: string;
  url: string;
  params: KeyValue[];
  headers: KeyValue[];
  auth: AuthConfig;
  body: BodyConfig;
  timeoutMs: number;
  insecureTls: boolean;
  followRedirects: boolean;
}

export interface TimingBreakdown {
  dnsMs: number;
  connectMs: number;
  tlsMs: number;
  ttfbMs: number;
  downloadMs: number;
  totalMs: number;
  reusedConn: boolean;
}

export interface ResponseResult {
  statusCode: number;
  statusText: string;
  proto: string;
  body: string;
  contentType: string;
  headers: KeyValue[];
  durationMs: number;
  timing?: TimingBreakdown;
  sizeBytes: number;
  truncated: boolean;
  error: string;
  resolvedUrl: string;
  timestamp: number;
}

export interface BenchmarkConfig {
  requests: number;
  concurrency: number;
}

export interface BenchmarkResult {
  totalRequests: number;
  succeeded: number;
  failed: number;
  durationMs: number;
  rps: number;
  minMs: number;
  avgMs: number;
  p50Ms: number;
  p95Ms: number;
  p99Ms: number;
  maxMs: number;
  statusCounts: Record<string, number>;
  resolvedUrl: string;
  error: string;
}

export interface Collection {
  id: string;
  name: string;
  requests: RequestSpec[];
}

export interface Environment {
  id: string;
  name: string;
  variables: KeyValue[];
}

export interface HistoryEntry {
  id: string;
  timestamp: number;
  method: string;
  url: string;
  statusCode: number;
  durationMs: number;
  sizeBytes: number;
  request: RequestSpec;
}

export interface WorkspaceData {
  collections: Collection[];
  environments: Environment[];
  activeEnvId: string;
  history: HistoryEntry[];
}

export interface RequestTab {
  tabId: string;
  request: RequestSpec;
  response: ResponseResult | null;
  loading: boolean;
  dirty: boolean;
}

let seq = 0;
export function uid(prefix = "id"): string {
  seq += 1;
  return `${prefix}-${Date.now().toString(36)}-${seq.toString(36)}`;
}

export function createKV(key = "", value = "", enabled = true): KeyValue {
  return { id: uid("kv"), key, value, enabled };
}

export function createMultipartPart(
  key = "",
  value = "",
  type: "text" | "file" = "text"
): MultipartPart {
  return { id: uid("mp"), key, value, type, enabled: true };
}

export function createBlankRequest(collectionId = ""): RequestSpec {
  return {
    id: uid("req"),
    name: "Untitled Request",
    collectionId,
    method: "GET",
    url: "",
    params: [],
    headers: [createKV("Accept", "application/json", true)],
    auth: {
      type: "none",
      token: "",
      username: "",
      password: "",
      apiKeyName: "X-API-Key",
      apiKeyValue: "",
      apiKeyIn: "header",
    },
    body: {
      type: "none",
      content: "",
      formParams: [],
      multipart: [],
    },
    timeoutMs: 15000,
    insecureTls: false,
    followRedirects: true,
  };
}

export function cloneRequest(req: RequestSpec): RequestSpec {
  return JSON.parse(JSON.stringify(req)) as RequestSpec;
}

export function shortMethod(method: string): string {
  switch (method.toUpperCase()) {
    case "DELETE":
      return "DEL";
    case "OPTIONS":
      return "OPT";
    case "PATCH":
      return "PTCH";
    default:
      return method.toUpperCase();
  }
}

export function methodColorClass(method: string): string {
  switch (method.toUpperCase()) {
    case "GET":
      return "m-get";
    case "POST":
      return "m-post";
    case "PUT":
      return "m-put";
    case "PATCH":
      return "m-patch";
    case "DELETE":
      return "m-delete";
    default:
      return "m-other";
  }
}
