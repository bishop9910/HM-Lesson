<script setup lang="ts">
defineProps<{ page: number; pages: number; total: number; disabled?: boolean }>();
defineEmits<{ change: [page: number] }>();
</script>

<template>
  <view v-if="pages > 1" class="pager">
    <button class="step" :disabled="disabled || page <= 1" @tap="$emit('change', page - 1)">
      <wd-icon name="arrow-left" size="14px" />上一页
    </button>
    <text>{{ page }} / {{ pages }} · 共 {{ total }} 条</text>
    <button class="step" :disabled="disabled || page >= pages" @tap="$emit('change', page + 1)">
      下一页<wd-icon name="arrow-right" size="14px" />
    </button>
  </view>
</template>

<style lang="scss" scoped>
@use "@/styles/tokens.scss" as *;
.pager {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: $hm-caption;
  color: $hm-subtle;
  text-align: center;
}
.step {
  flex-shrink: 0;
  margin: 0;
  padding: 0 6px;
  color: $hm-primary;
  background: transparent;
  line-height: 44px;
  font-size: 14px;
}
.step[disabled] { color: $hm-muted; }
.step::after { border: 0; }
</style>
