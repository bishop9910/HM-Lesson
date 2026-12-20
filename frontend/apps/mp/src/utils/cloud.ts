import { request } from "./request";
interface UploadResult {
  fileID: string;
}

interface UploadOptions {
  cloudPath: string;
  filePath: string;
  success: (res: UploadResult) => void;
  fail: (err: { errMsg: string }) => void;
}

interface CloudUploadApi {
  init?(options: { env?: string }): void;
  uploadFile(options: UploadOptions): void;
}

const cloud = (globalThis as unknown as { wx?: { cloud?: CloudUploadApi } }).wx?.cloud;
const cloudEnv = (import.meta.env.VITE_WX_CLOUD_ENV_ID as string | undefined) || "prod-d8gq8vzftc39caa5b";
let cloudReady = false;

function ensureCloud(): CloudUploadApi {
  if (!cloud) throw new Error("当前环境不支持云存储上传");
  if (!cloudReady) {
    cloud.init?.({ env: cloudEnv });
    cloudReady = true;
  }
  return cloud;
}

async function uploadTo(folder: string, filePath: string, name?: string, guardian = false): Promise<string> {
  const api = ensureCloud();
  const ext = (name || filePath).split(".").pop()?.toLowerCase() || "bin";
  const { cloud_path: cloudPath } = await request<{ cloud_path: string }>("/api/v1/uploads", "POST",
    { purpose: folder, ext, guardian }, guardian ? "guardian" : "staff");
  return new Promise<string>((resolve, reject) => {
    api.uploadFile({
      cloudPath,
      filePath,
      success: (res) => resolve(res.fileID),
      fail: (err) => reject(new Error(err.errMsg || "上传失败")),
    });
  });
}

/** 上传图片到云存储，返回 fileID；H5/本地调试无云能力时抛错。 */
export function uploadImage(filePath: string, guardian = false): Promise<string> {
  return uploadTo("submissions", filePath, undefined, guardian);
}

/** 上传讲义/资料文件到云存储（对象键由服务端签发）。 */
export function uploadMaterial(filePath: string, name?: string): Promise<string> {
  return uploadTo("materials", filePath, name);
}
