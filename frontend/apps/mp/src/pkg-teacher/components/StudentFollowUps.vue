<script setup lang="ts">
import { followMethods, methodLabels, useStudentFollow, type FollowUp } from "../composables/student-follow";

const props = defineProps<{ studentId: string; studentName: string; records: FollowUp[] }>();
const emit = defineEmits<{ saved: [] }>();
const { draft, saving, error, open, close, submit } = useStudentFollow(props.studentId, () => {
  uni.showToast({ title: "已记录", icon: "success" });
  emit("saved");
});
</script>

<template>
  <view class="history">
    <view class="heading">
      <text>跟进记录</text>
      <button class="add" @tap="open">新增跟进</button>
    </view>
    <text v-if="!records.length" class="secondary">暂无跟进记录</text>
    <view v-for="record in records" :key="record.id" class="entry">
      <view class="heading">
        <text class="channel">{{ methodLabels[record.method] || "其他" }}</text>
        <text class="secondary">{{ record.created_at.slice(0, 10) }}</text>
      </view>
      <text class="content">{{ record.content }}</text>
      <text v-if="record.concern" class="secondary">顾虑：{{ record.concern }}</text>
      <text v-if="record.next_action" class="secondary">下一步：{{ record.next_action }}</text>
    </view>
  </view>

  <view v-if="draft" class="overlay" @tap="close">
    <view class="editor" @tap.stop>
      <view class="heading">
        <text class="title">新增跟进</text>
        <text class="student">{{ studentName }}</text>
      </view>
      <text class="label">沟通方式</text>
      <view class="methods">
        <button
          v-for="method in followMethods" :key="method"
          class="option" :class="{ selected: draft.method === method }"
          :disabled="saving" :aria-label="methodLabels[method] + (draft.method === method ? '，已选中' : '')"
          @tap="draft.method = method"
        >{{ methodLabels[method] }}</button>
      </view>
      <text class="label">沟通内容</text>
      <textarea
        v-model="draft.content" class="notes" placeholder="记录沟通重点或学情反馈"
        :disabled="saving" :cursor-spacing="24" @input="error = ''"
      />
      <view class="detail">
        <text>顾虑</text>
        <input v-model="draft.concern" placeholder="家长或学员的顾虑（选填）" :disabled="saving" :cursor-spacing="24" />
      </view>
      <view class="detail">
        <text>下一步</text>
        <input v-model="draft.next_action" placeholder="后续安排（选填）" :disabled="saving" :cursor-spacing="24" />
      </view>
      <text v-if="error" class="feedback">{{ error }}</text>
      <view class="actions">
        <button class="cancel" :disabled="saving" @tap="close">取消</button>
        <button class="save" :disabled="saving" :loading="saving" @tap="submit">保存跟进</button>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
@use "@/styles/tokens.scss" as *;

.history {
  margin-top: $hm-space;
  padding: 0 $hm-space $hm-space;
  border-radius: $hm-radius;
  background: $hm-surface;
  border: 1px solid $hm-rule;
}
.heading, .detail, .methods, .actions {
  display: flex;
  align-items: center;
  gap: calc($hm-inset / 2);
}
.heading {
  justify-content: space-between;
  font-size: $hm-body;
  font-weight: 600;
}
.entry {
  padding-top: $hm-inset;
  border-top: 1px solid $hm-rule;
  overflow-wrap: anywhere;
}
.entry + .entry { margin-top: $hm-inset; }
.secondary, .channel, .feedback {
  display: block;
  color: $hm-subtle;
  font-size: $hm-caption;
  font-weight: 400;
  line-height: 1.6;
}
.channel { color: $hm-primary-strong; font-weight: 600; }
.content {
  display: block;
  margin: calc($hm-inset / 2) 0;
  white-space: pre-wrap;
  line-height: 1.55;
}
button {
  margin: 0;
  padding: 0;
  color: $hm-ink;
  background: transparent;
  font-size: $hm-body;
  line-height: calc($hm-row - 8px);
  border-radius: $hm-radius;
}
button::after { border: 0; }
.add { color: $hm-primary; line-height: $hm-row; }
.overlay {
  position: fixed;
  inset: 0;
  z-index: 10;
  display: flex;
  align-items: flex-end;
  background: rgba($hm-console, 0.42);
}
.editor {
  width: 100%;
  box-sizing: border-box;
  max-height: 90vh;
  overflow-y: auto;
  background: $hm-surface;
  border-radius: $hm-inset $hm-inset 0 0;
  padding: $hm-inset $hm-inset calc($hm-inset + env(safe-area-inset-bottom));
  font-size: $hm-body;
}
.title { font-size: $hm-heading; }
.student {
  max-width: 50%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-weight: 400;
  color: $hm-subtle;
}
.label {
  display: block;
  margin: $hm-inset 0 calc($hm-inset / 2);
  font-weight: 600;
}
.methods {
  padding: calc($hm-inset / 4);
  background: $hm-bg;
  border-radius: $hm-radius;
  gap: 0;
}
.option, .cancel { flex: 1; }
.selected {
  background: $hm-surface;
  color: $hm-primary-strong;
  box-shadow: inset 0 0 0 1px $hm-primary;
  font-weight: 600;
}
.notes {
  width: 100%;
  height: calc($hm-row * 2);
  padding: $hm-space;
  border-radius: $hm-radius;
  border: 1px solid $hm-border;
  box-sizing: border-box;
  line-height: 1.5;
}
.detail {
  min-height: $hm-row;
  border-bottom: 1px solid $hm-rule;
}
.detail text { width: 4em; }
.detail input { flex: 1; min-width: 0; }
.feedback { margin-top: calc($hm-inset / 2); color: $hm-danger; }
.actions { margin-top: $hm-inset; }
.cancel { background: $hm-bg; }
.save { flex: 2; color: $hm-surface; background: $hm-primary-strong; font-weight: 600; }
</style>
