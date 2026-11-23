import { useMutation, type UseMutationOptions } from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { RequestClient } from '#/transport/rest';

/**
 * Download a file from MinIO
 * @param fileId File metadata ID (returned by the list API; backend uses it for ownership validation)
 * @param preferPresignedUrl Whether to prefer downloading via a presigned URL
 */
export async function downloadFile(
  fileId: number,
  preferPresignedUrl: boolean,
) {
  if (preferPresignedUrl) {
    const resp = await apiClient.fileTransferService.DownloadFile({
      fileId,
      preferPresignedUrl,
    });

    const url = (resp as any).downloadUrl || '';
    if (!url) return;

    // Do not log the presigned URL (contains signed credentials) to avoid leaking it to the console

    const a = document.createElement('a');
    a.href = url;
    a.target = '_blank';
    a.download = 'download';
    document.body.append(a);
    a.click();
    a.remove();
    return;
  }

  const resp = await apiClient.fileTransferService.DownloadFile({
    fileId,
    preferPresignedUrl,
  });

  const contentType = (resp as any).contentType || 'application/octet-stream';
  const payload: ArrayBuffer | Blob | string | Uint8Array | undefined =
    (resp as any).file ?? (resp as any).data ?? (resp as any).payload ?? resp;

  function normalizeBase64(s: string): string {
    let str = s.replaceAll(/\s+/g, '');
    str = str.replaceAll('-', '+').replaceAll('_', '/');
    while (str.length % 4 !== 0) str += '=';
    return str;
  }

  function toBlob(data: any, type = contentType): Blob {
    if (!data) return new Blob([], { type });
    if (data instanceof Blob) return data;
    if (data instanceof ArrayBuffer) return new Blob([data], { type });
    if (ArrayBuffer.isView(data))
      return new Blob([data as BufferSource], { type });

    if (typeof data === 'string') {
      // Supports data URI or plain base64 (handles URL-safe base64)
      const maybeBase64 = data.includes('base64,')
        ? data.split('base64,')[1]
        : data;
      const base64 = normalizeBase64(maybeBase64 ?? '');

      let binary: string;
      try {
        binary = atob(base64);
      } catch {
        // If it still fails, return an empty Blob (could also throw or fall back to async fetch)
        return new Blob([], { type });
      }

      const len = binary.length;
      const arr = new Uint8Array(len);
      for (let i = 0; i < len; i++) {
        arr[i] = (binary.codePointAt(i) ?? 0) & 0xff;
      }
      return new Blob([arr], { type });
    }

    // fallback
    return new Blob([data], { type });
  }

  const blob = toBlob(payload, contentType);
  const objectUrl = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = objectUrl;
  a.download = 'download';
  document.body.append(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(objectUrl);
}

/**
 * Upload a file to MinIO
 * @param bucketName File bucket name
 * @param fileDirectory Remote storage directory
 * @param fileData File data
 * @param method Upload method, supports 'post' and 'put'
 * @param onUploadProgress Upload progress callback
 */
export async function uploadFile(
  bucketName: string,
  fileDirectory: string,
  fileData: File,
  method: 'post' | 'put' = 'post',
  onUploadProgress?: (progressEvent: any) => void,
) {
  const storageObject = JSON.stringify({
    bucketName,
    fileDirectory,
  });

  await RequestClient.getInstance().upload(
    'admin/v1/file/upload',
    {
      file: fileData,
      storageObject,
      sourceFileName: fileData.name,
      mime: fileData.type,
      size: fileData.size,
      method,
    },
    { onUploadProgress },
  );
}

/**
 * Upload a media asset file
 */
export async function uploadMediaAsset(
  data: {
    altText?: string;
    caption?: string;
    fileDirectory?: string;
    title?: string;
  },
  fileData: File,
  onUploadProgress?: (progressEvent: any) => void,
) {
  return RequestClient.getInstance().upload(
    'admin/v1/file/asset/upload',
    {
      file: fileData,
      ...data,
      sourceFileName: fileData.name,
      mime: fileData.type,
      size: fileData.size,
    },
    { onUploadProgress },
  );
}

// -----------------------------------------------------------------------------
// File download hook
// -----------------------------------------------------------------------------
export function useDownloadFile(
  options?: UseMutationOptions<
    void,
    Error,
    {
      fileId: number;
      preferPresignedUrl?: boolean;
    }
  >,
) {
  return useMutation({
    mutationFn: async ({
      fileId,
      preferPresignedUrl = false,
    }) => {
      return downloadFile(fileId, preferPresignedUrl);
    },
    ...options,
  });
}

// -----------------------------------------------------------------------------
// File upload hook (with progress support)
// -----------------------------------------------------------------------------
export function useUploadFile(
  options?: UseMutationOptions<
    void,
    Error,
    {
      bucketName: string;
      file: File;
      fileDirectory: string;
      method?: 'post' | 'put';
      onUploadProgress?: (progressEvent: any) => void;
    }
  >,
) {
  return useMutation({
    mutationFn: async ({
      bucketName,
      fileDirectory,
      file,
      method = 'post',
      onUploadProgress,
    }) => {
      return uploadFile(
        bucketName,
        fileDirectory,
        file,
        method,
        onUploadProgress,
      );
    },
    ...options,
  });
}
