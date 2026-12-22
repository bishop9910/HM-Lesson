import { ref } from "vue";
import { uploadMaterial } from "../../utils/cloud";
import { wechatActionError } from "../../utils/wechat-privacy";

export interface MaterialFile {
  name: string;
  file_id: string;
  size?: number;
}

export const fileLimit = 9;

export function useMaterialFiles(files: MaterialFile[]) {
  const choosing = ref(false);
  const uploading = ref(false);
  const fileError = ref("");
  let choice = 0;

  function cancelChoice() {
    choice++;
    choosing.value = false;
  }

  function chooseFiles() {
    const count = fileLimit - files.length;
    if (choosing.value || uploading.value || count <= 0) return;
    const current = ++choice;
    choosing.value = true;
    fileError.value = "";
    function fail(error: unknown) {
      if (current !== choice) return;
      cancelChoice();
      fileError.value = wechatActionError(error, "file");
    }
    try {
      uni.chooseMessageFile({
        count,
        type: "file",
        extension: ["pdf", "doc", "docx", "ppt", "pptx", "xls", "xlsx", "jpg", "jpeg", "png", "zip"],
        fail,
        success: async ({ tempFiles }) => {
          if (current !== choice) return;
          cancelChoice();
          if (!tempFiles?.length) {
            fileError.value = "未获取到文件，请重新选择。";
            return;
          }
          uploading.value = true;
          let failed = 0;
          try {
            for (const file of tempFiles.slice(0, count)) {
              try {
                const fileID = await uploadMaterial(file.path, file.name);
                files.push({ name: file.name, file_id: fileID, size: file.size });
              } catch {
                failed++;
              }
            }
            if (failed) fileError.value = `${failed} 个文件上传失败，请检查文件格式、大小和网络后重新添加。`;
          } finally {
            uploading.value = false;
          }
        },
      });
    } catch (error) {
      fail(error);
    }
  }
  return { choosing, uploading, fileError, chooseFiles, cancelChoice };
}
