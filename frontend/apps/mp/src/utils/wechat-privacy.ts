import { ref } from "vue";

type Action = "image" | "file" | "reminder";
const actions = { image: "选择图片", file: "选择文件", reminder: "开启作业提醒" };

export function wechatActionError(error: unknown, action: Action): string {
  const detail = typeof error === "object" && error !== null ? error : null;
  const message = detail && "errMsg" in detail ? String(detail.errMsg)
    : error instanceof Error ? error.message : typeof error === "string" ? error : "";
  const errno = detail && "errno" in detail ? Number(detail.errno) : undefined;
  if (errno === 112 || /not declared in the privacy agreement/i.test(message)) {
    const scope = { file: "声明“选中的文件”", image: "声明“选中的照片或视频”", reminder: "补充相关声明" }[action];
    return `微信已阻止${actions[action]}。请联系小程序管理员，在隐私保护指引中${scope}后重试。`;
  }
  if (/cancel/i.test(message)) return "";
  if (/privacy/i.test(message)) return `微信未授权${actions[action]}，请确认隐私授权后重试。`;
  if (/auth deny|auth denied|permission denied|authorize:fail|system permission/i.test(message)) {
    return action === "image" ? "无法选择图片，请检查微信的相机或相册权限后重试。"
      : `微信未授权${actions[action]}，请检查授权设置后重试。`;
  }
  if (action === "file") return "无法打开微信文件选择器，请重试或更新微信。";
  return `${actions[action]}失败，请稍后重试。`;
}

export function useImagePicker() {
  const imageError = ref("");
  function pickImages(options: Pick<UniNamespace.ChooseImageOptions, "count" | "success">) {
    imageError.value = "";
    const fail = (error: unknown) => { imageError.value = wechatActionError(error, "image"); };
    try {
      uni.chooseImage({ ...options, sizeType: ["compressed"], sourceType: ["camera", "album"], fail });
    } catch (error) {
      fail(error);
    }
  }
  return { imageError, pickImages };
}
