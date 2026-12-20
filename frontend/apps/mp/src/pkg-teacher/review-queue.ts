import { defineStore } from "pinia";

interface Target { id: string; task_id: string }

export const useReviewQueue = defineStore("reviewQueue", {
  state: () => ({ targets: [] as Target[] }),
  actions: {
    start(items: Target[], id: string) {
      const index = items.findIndex(item => item.id === id);
      this.targets = index < 0 ? [] : items.slice(index).map(item => ({ id: item.id, task_id: item.task_id }));
    },
    advance() {
      this.targets.shift();
      return this.targets[0];
    },
  },
});
