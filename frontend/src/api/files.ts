import { apiRequest, desktopService, platformRequest, readJSON, readVoid, sessionToken } from "./client";

export type FileInfo = {
  name: string;
  file_name: string;
  mime_type: string;
  size: number;
  checksum: string;
  private: boolean;
  owner: string;
  attached_to_doctype?: string;
  attached_to_name?: string;
};

export type FileUploadOptions = {
  public?: boolean;
  attachedToDocType?: string;
  attachedToName?: string;
};

function encodeBase64(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer);
  let binary = "";
  const chunkSize = 0x8000;
  for (let offset = 0; offset < bytes.length; offset += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + chunkSize));
  }
  return btoa(binary);
}

function decodeBase64(value: string): Uint8Array {
  const binary = atob(value);
  const bytes = new Uint8Array(binary.length);
  for (let index = 0; index < binary.length; index++) bytes[index] = binary.charCodeAt(index);
  return bytes;
}

export async function uploadFile(file: File, options: FileUploadOptions = {}): Promise<FileInfo> {
  return platformRequest(
    async () => (await desktopService()).UploadFile(sessionToken(), {
      file_name: file.name,
      mime_type: file.type || "application/octet-stream",
      content_base64: encodeBase64(await file.arrayBuffer()),
      public: options.public ?? false,
      attached_to_doctype: options.attachedToDocType ?? "",
      attached_to_name: options.attachedToName ?? "",
    }),
    async () => {
      const body = new FormData();
      body.append("file", file);
      if (options.public) body.append("public", "true");
      if (options.attachedToDocType) body.append("attached_to_doctype", options.attachedToDocType);
      if (options.attachedToName) body.append("attached_to_name", options.attachedToName);
      return readJSON<FileInfo>(await apiRequest("/api/v1/files", { method: "POST", body }), "Could not upload file.");
    },
  );
}

export async function downloadFile(name: string): Promise<Blob> {
  return platformRequest(
    async () => {
      const result = await (await desktopService()).GetFile(sessionToken(), name);
      return new Blob([decodeBase64(result.content_base64).buffer as ArrayBuffer], { type: result.file.mime_type });
    },
    async () => {
      const response = await apiRequest("/api/v1/files/" + encodeURIComponent(name));
      if (!response.ok) {
        const body = await response.json().catch(() => null) as { error?: string } | null;
        throw new Error(body?.error || "Could not download file.");
      }
      return response.blob();
    },
  );
}

export function deleteFile(name: string): Promise<void> {
  return platformRequest(
    async () => { await (await desktopService()).DeleteFile(sessionToken(), name); },
    async () => readVoid(await apiRequest("/api/v1/files/" + encodeURIComponent(name), { method: "DELETE" }), "Could not delete file."),
  );
}
