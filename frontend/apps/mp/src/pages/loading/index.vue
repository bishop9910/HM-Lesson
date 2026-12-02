<template>
  <view class="loading-page">
    <view class="brand">
      <text class="brand-mark">鹤鸣</text>
      <text class="brand-name">作业本</text>
    </view>

    <view class="loader" aria-label="正在加载">
      <view class="ring" />
      <view class="dot dot-a" />
      <view class="dot dot-b" />
      <view class="dot dot-c" />
    </view>

    <text class="hint">正在加载…</text>
  </view>
</template>

<script setup lang="ts">
import { onLoad, onUnload } from "@dcloudio/uni-app";
import { PAGE_LOADING_MS } from "@/config/page-loading";
import { resolveLoadingTarget } from "@/utils/page-loading";

let timer: ReturnType<typeof setTimeout> | undefined;

onLoad((options) => {
  let target = "/pages/home/index";
  let mode = "navigateTo";

  try {
    if (options?.target) target = decodeURIComponent(String(options.target));
    if (options?.mode) mode = String(options.mode);
  } catch {
    target = "/pages/home/index";
  }

  const url = resolveLoadingTarget(target);

  timer = setTimeout(() => {
    if (mode === "reLaunch") {
      uni.reLaunch({ url });
      return;
    }
    // navigateTo 也用 redirectTo 收尾：把加载页从栈里替换掉，
    // 这样返回时不会退到加载页。
    uni.redirectTo({ url });
  }, PAGE_LOADING_MS);
});

onUnload(() => {
  if (timer) clearTimeout(timer);
});
</script>

<style lang="scss" scoped>
@import "@/styles/tokens.scss";

.loading-page {
  position: relative;
  display: flex;
  min-height: 100vh;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: $hm-bg;
  color: $hm-ink;
}

.brand {
  display: flex;
  align-items: baseline;
  gap: 10rpx;
  margin-bottom: 56rpx;
}

.brand-mark {
  font-family: $hm-serif;
  font-size: 44rpx;
  font-weight: 700;
  letter-spacing: 4rpx;
}

.brand-name {
  font-family: $hm-serif;
  font-size: 26rpx;
  color: $hm-muted;
  letter-spacing: 2rpx;
}

.loader {
  position: relative;
  width: 96rpx;
  height: 96rpx;
  margin-bottom: 36rpx;
}

.ring {
  position: absolute;
  inset: 0;
  border: 4rpx solid rgba(15, 118, 110, 0.14);
  border-top-color: $hm-primary-strong;
  border-radius: 50%;
  animation: hm-spin 820ms linear infinite;
}

.dot {
  position: absolute;
  bottom: -28rpx;
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: $hm-primary-strong;
  opacity: 0.35;
  animation: hm-pulse 1.2s ease-in-out infinite;
}

.dot-a {
  left: 26rpx;
}

.dot-b {
  left: 44rpx;
  animation-delay: 160ms;
}

.dot-c {
  left: 62rpx;
  animation-delay: 320ms;
}

.hint {
  font-size: 24rpx;
  color: $hm-muted;
  letter-spacing: 2rpx;
}

@keyframes hm-spin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes hm-pulse {
  0%,
  100% {
    opacity: 0.25;
    transform: translateY(0);
  }
  50% {
    opacity: 1;
    transform: translateY(-6rpx);
  }
}
</style>
