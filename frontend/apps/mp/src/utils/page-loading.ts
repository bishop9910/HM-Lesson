import { PAGE_LOADING_ENABLED } from "../config/page-loading";

const LOADING_ROUTE = "/pages/loading/index";
const SKIP_PARAM = "hm_skip_loading=1";

type NavMethod = "navigateTo" | "redirectTo" | "reLaunch";

const NAV_METHODS: NavMethod[] = ["navigateTo", "redirectTo", "reLaunch"];

function appendSkip(url: string): string {
  return url.includes("?") ? `${url}&${SKIP_PARAM}` : `${url}?${SKIP_PARAM}`;
}

/**
 * 给 uni 的三个前进导航接口加拦截：
 * 原本的目标地址会被替换成加载页，加载页停留后再跳到真正的目标。
 *
 * 加载页自己跳转时带 hm_skip_loading=1，避免再次被拦截成死循环。
 */
export function installPageLoading(): void {
  if (!PAGE_LOADING_ENABLED) {
    // 同一次页面推入期间拦截连点，不影响返回、重定向和登录失效跳转。
    let pushing = false;
    uni.addInterceptor("navigateTo", {
      invoke() {
        if (pushing) return false;
        pushing = true;
      },
      complete() {
        pushing = false;
      },
    });
    return;
  }

  for (const method of NAV_METHODS) {
    uni.addInterceptor(method, {
      invoke(args: { url?: string }) {
        if (!args.url) return args;
        if (args.url.includes(SKIP_PARAM)) return args;
        if (args.url.startsWith(LOADING_ROUTE)) return args;
        args.url = `${LOADING_ROUTE}?mode=${method}&target=${encodeURIComponent(args.url)}`;
        return args;
      },
    });
  }
}

/** 加载页完成停留后调用，返回真正要跳转的地址（已带跳过标记）。 */
export function resolveLoadingTarget(target: string): string {
  return appendSkip(target);
}
