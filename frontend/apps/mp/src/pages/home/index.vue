<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import HmRow from "@/components/HmRow.vue";
import { useSessionStore } from "@/stores/session";

const session = useSessionStore();
const hasGuardian = ref(false);

onShow(() => {
  hasGuardian.value = Boolean(uni.getStorageSync("hm_guardian_token"));
});

function goBind(): void {
  uni.navigateTo({ url: "/pages/bind/index" });
}

function goGuardian(): void {
  if (hasGuardian.value) {
    uni.navigateTo({ url: "/pages/portal/index" });
    return;
  }
  uni.navigateTo({ url: "/pages/guardian-login/index" });
}

function goTeacher(): void {
  if (!session.isTeacher) {
    uni.navigateTo({ url: "/pkg-teacher/pages/login/index" });
    return;
  }
  uni.navigateTo({ url: "/pkg-teacher/pages/workbench/index" });
}
</script>

<template>
  <view class="hm-root">
    <view class="hm-section">家长</view>
    <HmRow :title="hasGuardian ? '进入家长首页' : '家长登录'" icon="home" @open="goGuardian" />
    <HmRow title="申请绑定学员" icon="user-add" @open="goBind" />
    <view class="hm-section">教师</view>
    <HmRow :title="session.isTeacher ? '进入工作台' : '教师登录'" icon="books" @open="goTeacher" />
  </view>
</template>
