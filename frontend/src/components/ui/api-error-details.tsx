import { getApiErrorDetails } from "../../api/client";

type Props = { error: unknown };

export function ApiErrorDetailsPanel({ error }: Props) {
  const details = getApiErrorDetails(error);
  if (!details) return null;

  return (
    <details className="mt-3 rounded border border-red-200 bg-red-50/50 px-3 py-2 text-xs text-slate-700">
      <summary className="cursor-pointer font-medium text-red-800">
        Developer details
      </summary>
      <div className="mt-2 space-y-2">
        {details.file ? (
          <p><strong>Source:</strong> <code>{details.file}:{details.line ?? 0}</code></p>
        ) : null}
        {details.message ? (
          <p className="break-words"><strong>Cause:</strong> {details.message}</p>
        ) : null}
        {details.stack?.length ? (
          <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-words rounded bg-white p-2 font-mono text-[11px]">
            {details.stack.map((frame) => `${frame.file}:${frame.line}  ${frame.function ?? ""}`).join("\n")}
          </pre>
        ) : null}
      </div>
    </details>
  );
}
