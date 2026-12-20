<script setup lang="ts">
defineProps<{ title: string; note?: string; value?: string | number; icon?: string }>();
defineEmits<{ open: [] }>();
</script>

<template>
  <view class="entry" hover-class="pressed" role="button" @tap="$emit('open')">
    <wd-icon v-if="icon" :name="icon" size="20px" />
    <view class="copy">
      <text>{{ title }}</text>
      <text v-if="note" class="note">{{ note }}</text>
    </view>
    <text v-if="value !== undefined" :class="{ zero: value === 0 }">{{ value }}</text>
    <wd-icon name="arrow-right" size="16px" />
  </view>
</template>

<style scoped lang="scss">
@use "@/styles/tokens.scss" as *;
.entry {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: $hm-row;
  padding: 12px $hm-inset;
  box-sizing: border-box;
  color: $hm-primary;
  font-size: $hm-body;
  font-variant-numeric: tabular-nums;
  background: $hm-surface;
  border-bottom: 1rpx solid $hm-bg;
}
.copy { flex: 1; min-width: 0; color: $hm-text; word-break: break-all; }
.note { display: block; font-size: $hm-caption; margin-top: 4px; color: $hm-subtle; }
.zero { color: $hm-subtle; }
.pressed { background: $hm-selected; }
</style>
