export interface HighlightToken {
  cls: string;
  text: string;
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(2)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms} ms`;
  return `${(ms / 1000).toFixed(2)} s`;
}

export function tryPrettyJson(raw: string): {
  formatted: string;
  isJson: boolean;
  error?: string;
} {
  const trimmed = raw.trim();
  if (!trimmed) return { formatted: "", isJson: false };
  try {
    const parsed = JSON.parse(trimmed);
    return { formatted: JSON.stringify(parsed, null, 2), isJson: true };
  } catch (err) {
    return {
      formatted: raw,
      isJson: false,
      error: err instanceof Error ? err.message : "Invalid JSON",
    };
  }
}

const JSON_TOKEN_RE =
  /("(?:\\u[a-fA-F0-9]{4}|\\[^u]|[^\\"])*"(?:\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)/g;

/**
 * Splits a single line of JSON into safe, renderable text tokens (no v-html / XSS risk).
 */
export function tokenizeJsonLine(line: string): HighlightToken[] {
  const tokens: HighlightToken[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  JSON_TOKEN_RE.lastIndex = 0;

  while ((match = JSON_TOKEN_RE.exec(line)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ cls: "jt-punct", text: line.slice(lastIndex, match.index) });
    }
    const val = match[0];
    let cls = "jt-num";
    if (val.startsWith('"')) {
      if (val.endsWith(":")) {
        // Split key and trailing colon cleanly
        tokens.push({ cls: "jt-key", text: val.slice(0, -1) });
        tokens.push({ cls: "jt-punct", text: ":" });
        lastIndex = JSON_TOKEN_RE.lastIndex;
        continue;
      }
      cls = "jt-str";
    } else if (val === "true" || val === "false") {
      cls = "jt-bool";
    } else if (val === "null") {
      cls = "jt-null";
    }
    tokens.push({ cls, text: val });
    lastIndex = JSON_TOKEN_RE.lastIndex;
  }

  if (lastIndex < line.length) {
    tokens.push({ cls: "jt-punct", text: line.slice(lastIndex) });
  }
  return tokens;
}

export function statusCategory(code: number): string {
  if (code >= 200 && code < 300) return "st-2xx";
  if (code >= 300 && code < 400) return "st-3xx";
  if (code >= 400 && code < 500) return "st-4xx";
  if (code >= 500) return "st-5xx";
  return "st-err";
}
