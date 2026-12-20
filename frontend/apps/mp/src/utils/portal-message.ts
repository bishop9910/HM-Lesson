export interface PortalMessage {
  id: string;
  kind: string;
  title: string;
  body: string;
  student_id?: string;
  student_name?: string;
  ref_type: string;
  ref_id: string;
  assignment_id?: string;
  schedule_date?: string;
  created_at: string;
  read_at?: string;
}

export function messageTarget(message: Pick<PortalMessage, "ref_type" | "ref_id" | "student_id" | "assignment_id" | "schedule_date">): string {
  const id = encodeURIComponent(message.ref_id);
  const student = encodeURIComponent(message.student_id || "");
  const portal = "/pages/portal/";
  switch (message.ref_type) {
    case "lesson":
      return student ? portal + "student?id=" + student : "";
    case "task":
      return message.assignment_id ? portal + "tasks/detail?id=" + encodeURIComponent(message.assignment_id) : "";
    case "assignment":
      return portal + "tasks/detail?id=" + id;
    case "observation":
      return student ? portal + "student?id=" + student + "&observation=" + id : "";
    case "booking":
      return student ? portal + "booking?student_id=" + student + "&focus=" + id : "";
    case "schedule":
      return student && message.schedule_date
        ? portal + "booking?student_id=" + student + "&focus=" + id + "&date=" + encodeURIComponent(message.schedule_date)
        : "";
    default:
      return "";
  }
}
