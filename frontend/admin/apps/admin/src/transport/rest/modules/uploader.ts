import type { AxiosRequestConfig, AxiosResponse } from 'axios';

import type { RequestClient } from '../request-client';

class FileUploader {
  private client: RequestClient;

  constructor(client: RequestClient) {
    this.client = client;
  }

  public async upload(
    url: string,
    data: { file: Blob | File } & Record<string, any>,
    config?: AxiosRequestConfig,
  ): Promise<AxiosResponse> {
    const formData = new FormData();

    Object.entries(data).forEach(([key, value]) => {
      formData.append(key, value);
    });

    // RequestClient punya default global Content-Type: application/json.
    // Harus dihapus supaya axios bisa mengisi multipart + boundary-nya sendiri.
    const headers: Record<string, any> = { ...(config?.headers as Record<string, any> ?? {}) };
    delete headers['Content-Type'];
    delete headers['content-type'];
    const finalConfig: AxiosRequestConfig = {
      ...config,
      headers,
    };

    // Use the request method instead of post to avoid type inference issues
    return this.client.request(url, {
      method: 'POST',
      data: formData,
      ...finalConfig,
    });
  }
}

export { FileUploader };
