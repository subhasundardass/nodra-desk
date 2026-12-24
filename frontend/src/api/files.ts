import { nodra } from "./nodra";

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

type FileContent = {
  file: FileInfo;
  content_base64: string;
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
  return nodra.call<FileInfo>("File", "upload", {
    file_name: file.name,
    mime_type: file.type || "application/octet-stream",
    content_base64: encodeBase64(await file.arrayBuffer()),
    public: options.public ?? false,
    attached_to_doctype: options.attachedToDocType ?? "",
    attached_to_name: options.attachedToName ?? "",
  });
}

export async function downloadFile(name: string): Promise<Blob> {
  const result = await nodra.call<FileContent>("File", "get", { name });
  const bytes = decodeBase64(result.content_base64);
  return new Blob([bytes.buffer as ArrayBuffer], { type: result.file.mime_type });
}

export function deleteFile(name: string): Promise<void> {
  return nodra.call<void>("File", "delete", { name });
}
