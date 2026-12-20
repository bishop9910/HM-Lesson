<script setup lang="ts">
defineProps<{ items: string[]; active: string }>();
const emit = defineEmits<{ change: [name: string] }>();
const icons: Record<string, string> = {
  首页: "home", 学习: "read", 课表: "calendar", 我的: "user",
  工作台: "app", 教学: "books", 学员: "usergroup",
};

function switchTo(name: string) {
  emit("change", name);
  uni.pageScrollTo({ scrollTop: 0, duration: 0 });
  uni.setNavigationBarTitle({ title: name });
}
</script>

<template>
  <view class="dock">
    <view v-for="item in items" :key="item" class="destination" :class="{ active: item === active }"
      role="button" :aria-label="item" @tap="switchTo(item)">
      <wd-icon :name="icons[item]" size="22px" />
      <text>{{ item }}</text>
    </view>
  </view>
</template>

<style scoped lang="scss">
@use "@/styles/tokens.scss" as *;
.dock {
  position: fixed;
  z-index: 20;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  padding-bottom: env(safe-area-inset-bottom);
  background: $hm-surface;
  border-top: 1rpx solid $hm-border;
}
.destination {
  flex: 1;
  display: flex;
  align-items: center;
  flex-direction: column;
  justify-content: center;
  height: 56px;
  gap: 2px;
  color: $hm-subtle;
  font-size: 12px;
}
.active { color: $hm-primary; font-weight: 600; }
</style>
