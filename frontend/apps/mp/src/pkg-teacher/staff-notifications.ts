import { request } from "../utils/request";

export async function getUnreadCount(): Promise<number> {
  const { unread } = await request<{ unread: number }>("/api/v1/staff/notifications/unread-count", "GET");
  return unread;
}
