/**
 * 全局页面加载动画配置。
 *
 * 每次进入新页面时，会先展示加载页并停留 PAGE_LOADING_MS 毫秒。
 * 需要调整停留时长，只改这里（单位：毫秒）。
 */
export const PAGE_LOADING_MS = 900;

/** 关掉后恢复为直接跳转，不再经过加载页。 */
export const PAGE_LOADING_ENABLED = true;
