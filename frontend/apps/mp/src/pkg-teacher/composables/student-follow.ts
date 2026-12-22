import { ref } from "vue";
import { ApiError, request } from "../../utils/request";

export const methodLabels = { wechat: "微信", phone: "电话", offline: "面谈", other: "其他" } as const;
type Method = keyof typeof methodLabels;
export const followMethods = Object.keys(methodLabels) as Method[];

interface FollowDraft {
  method: Method;
  content: string;
  concern: string;
  next_action: string;
}

export interface FollowUp extends FollowDraft {
  id: string;
  created_at: string;
}

export function useStudentFollow(studentId: string, onSaved: () => void) {
  const draft = ref<FollowDraft | null>(null);
  const saving = ref(false);
  const error = ref("");

  function open() {
    if (draft.value || !studentId) return;
    error.value = "";
    draft.value = { method: "wechat", content: "", concern: "", next_action: "" };
  }

  function close() {
    if (!saving.value) draft.value = null;
  }

  async function submit() {
    const form = draft.value;
    if (!form || saving.value) return;
    if (!form.content.trim()) {
      error.value = "请填写沟通内容";
      return;
    }
    error.value = "";
    saving.value = true;
    try {
      await request(`/api/v1/students/${studentId}/follow-ups`, "POST", {
        method: form.method,
        content: form.content.trim(),
        concern: form.concern.trim(),
        next_action: form.next_action.trim(),
      });
    } catch (err) {
      error.value = err instanceof ApiError ? err.message : "保存失败，请重试";
      return;
    } finally {
      saving.value = false;
    }
    draft.value = null;
    onSaved();
  }

  return { draft, saving, error, open, close, submit };
}
