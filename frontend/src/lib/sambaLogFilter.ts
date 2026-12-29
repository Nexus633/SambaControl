export type SambaLogLevelFilter = "all" | "warnings" | "errors";

const ERROR_TOKENS = [
  "error",
  "err:",
  "fatal",
  "panic",
  "failed",
  "failure",
  "denied",
  "nt_status_",
  "cannot ",
  "unable to",
  "invalid ",
  "segfault",
  "core dumped",
];

const WARNING_TOKENS = [
  ...ERROR_TOKENS,
  "warn",
  "warning",
  "refused",
  "timeout",
  "timed out",
  "rejected",
  "unknown user",
  "bad password",
];

function isFileHeader(line: string): boolean {
  return line.startsWith("==> ") && line.endsWith(" <==");
}

function matchesLevel(line: string, level: SambaLogLevelFilter): boolean {
  if (level === "all") return true;
  const lower = line.toLowerCase();
  const tokens = level === "errors" ? ERROR_TOKENS : WARNING_TOKENS;
  return tokens.some((token) => lower.includes(token));
}

export function filterSambaLogEntries(
  entries: string[],
  query: string,
  level: SambaLogLevelFilter,
): string[] {
  const normalizedQuery = query.trim().toLowerCase();
  if (!normalizedQuery && level === "all") {
    return entries;
  }

  const result: string[] = [];
  let pendingHeader: string | null = null;
  let headerEmitted = false;

  for (const line of entries) {
    if (isFileHeader(line)) {
      pendingHeader = line;
      headerEmitted = false;
      continue;
    }
    const textMatch = !normalizedQuery || line.toLowerCase().includes(normalizedQuery);
    if (!textMatch || !matchesLevel(line, level)) {
      continue;
    }
    if (pendingHeader && !headerEmitted) {
      result.push(pendingHeader);
      headerEmitted = true;
    }
    result.push(line);
  }
  return result;
}
