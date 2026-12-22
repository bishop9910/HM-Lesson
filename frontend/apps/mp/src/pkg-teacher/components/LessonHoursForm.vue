<script setup lang="ts">
import { ref } from "vue";
import { formatHours, hoursChange, type HoursAction } from "../lesson-hours";

const props = defineProps<{ action: HoursAction; balance: number; saving: boolean }>();
const emit = defineEmits<{
  cancel: [];
  confirm: [body: { hours: number; reason: string } | { delta_hours: number; reason: string }];
}>();
const deduct = ref(false);
const amount = ref("");
const reason = ref("");
const error = ref("");

function confirm() {
  if (props.saving) return;
  const change = hoursChange(props.action, amount.value, deduct.value, reason.value);
  if (!change.body) {
    error.value = change.error;
    return;
  }
  error.value = "";
  emit("confirm", change.body);
}
</script>

<template>
  <view class="form">
    <view class="line">
      <text class="heading">{{ action === "purchase" ? "充值课时" : "调整课时" }}</text>
      <text class="muted">剩余 {{ formatHours(balance) }} 课时</text>
    </view>
    <view v-if="action === 'adjust'" class="segments">
      <button :class="{ active: !deduct }" :disabled="saving" @tap="deduct = false">增加</button>
      <button :class="{ active: deduct }" :disabled="saving" @tap="deduct = true">扣减</button>
    </view>
    <view class="field">
      <text>课时数</text>
      <input v-model="amount" type="digit" :disabled="saving" placeholder="请输入课时数" :cursor-spacing="32" @input="error = ''" />
      <text class="muted">课时</text>
    </view>
    <view class="field">
      <text>{{ action === "purchase" ? "备注" : "原因" }}</text>
      <input v-model="reason" :disabled="saving" :placeholder="action === 'purchase' ? '充值备注（选填）' : '调整原因（必填）'" :cursor-spacing="32" @input="error = ''" />
    </view>
    <text v-if="error" class="error">{{ error }}</text>
    <view class="actions">
      <button :disabled="saving" @tap="emit('cancel')">取消</button>
      <button class="confirm" :disabled="saving" :loading="saving" @tap="confirm">
        {{ action === "purchase" ? "确认充值" : deduct ? "确认扣减" : "确认增加" }}
      </button>
    </view>
  </view>
</template>

<style lang="scss" scoped>
@use "@/styles/tokens.scss" as *;
.form { padding: 0 $hm-inset; font-size: $hm-body; }
.line, .field, .segments, .actions { display: flex; align-items: center; gap: 12px; }
.line { justify-content: space-between; margin-bottom: $hm-inset; }
.heading { font-weight: 600; }
.muted, .error { color: $hm-subtle; font-size: $hm-caption; }
.error { display: block; margin-top: 8px; color: $hm-danger; }
.field { min-height: $hm-row; border-bottom: 1px solid $hm-rule; }
.field text:first-child { width: 4em; }
input { flex: 1; min-width: 0; }
button {
  flex: 1; margin: 0; padding: 0; line-height: 44px; font-size: $hm-body;
  color: $hm-ink; background: $hm-bg; border-radius: 8px;
}
button::after { border: 0; }
.segments { padding: 4px; gap: 0; background: $hm-bg; border-radius: 8px; }
.active { background: $hm-surface; color: $hm-primary-strong; font-weight: 600; box-shadow: 0 1px 3px rgba($hm-console, 0.1); }
.actions { margin-top: 24px; }
.confirm { flex: 2; background: $hm-primary-strong; color: $hm-surface; font-weight: 600; }
</style>
