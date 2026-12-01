// 线上校验：录播自主提交写链路 + 任务课型拒绝 recording。
const BASE = (process.env.HM_BASE || "https://hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com").replace(/\/$/, "");
const PHONE = process.env.HM_PROBE_PHONE || "18852390970";
const PASS = process.env.HM_PROBE_PASSWORD || "hm123456";
let passed = 0; const failed = []; let owner = ""; let studentID = ""; let guardianID = "";
function check(n, ok, d) { if (ok) { passed++; console.log("PASS  " + n); } else { failed.push(n); console.log("FAIL  " + n + "  " + (d ?? "")); } }
async function api(method, path, body, token = owner) {
  const h = { "content-type": "application/json" }; if (token) h.authorization = "Bearer " + token;
  const r = await fetch(BASE + path, { method, headers: h, body: body === undefined ? undefined : JSON.stringify(body) });
  const t = await r.text(); let d = null; try { d = t ? JSON.parse(t) : null; } catch { d = t; }
  return { status: r.status, data: d };
}
async function main() {
  const l = await api("POST", "/api/v1/auth/login", { phone: PHONE, password: PASS }, "");
  check("owner login", l.status === 200, JSON.stringify(l.data)); owner = l.data.token;
  const st = await api("POST", "/api/v1/students", { name: "录播探针", grade: "g2", group_code: "one_on_one", status: "active", course_tags: ["recording"] });
  check("create recording student", st.status === 201, JSON.stringify(st.data)); studentID = st.data.student.id;
  const bad = await api("POST", "/api/v1/tasks", { title: "探针录播任务", type: "homework", course_type: "recording", due_at: "2026-12-05T20:00:00+08:00" });
  check("task recording rejected", bad.status === 400, `${bad.status} ${JSON.stringify(bad.data)}`);
  const code = await api("POST", `/api/v1/students/${studentID}/binding-codes`, {});
  check("binding code", code.status === 201, JSON.stringify(code.data));
  const phone = "137" + String(Date.now()).slice(-8);
  const gl = await api("POST", "/api/v1/auth/guardian/login", { phone, code: code.data.code, password: "12345678" }, "");
  check("guardian login", gl.status === 200, JSON.stringify(gl.data));
  const gt = gl.data.token;
  if (gl.data.guardian) guardianID = gl.data.guardian.id;
  const cr = await api("POST", "/api/v1/portal/recording-submissions", { student_id: studentID, title: "第一次练习", note: "probe", file_ids: [] }, gt);
  check("create submission 201", cr.status === 201, `${cr.status} ${JSON.stringify(cr.data)}`);
  const sid = cr.data?.submission?.id;
  const list = await api("GET", "/api/v1/recording-submissions?page=1&page_size=20&status=pending");
  check("teacher list contains", list.status === 200 && (list.data.items || []).some((x) => x.id === sid), JSON.stringify(list.data).slice(0, 200));
  const rv = await api("PATCH", `/api/v1/recording-submissions/${sid}/review`, { status: "reviewed", feedback: "不错", score: 90 });
  check("review 200", rv.status === 200, `${rv.status} ${JSON.stringify(rv.data)}`);
  const pl = await api("GET", `/api/v1/portal/recording-submissions?student_id=${studentID}&page=1&page_size=20`, undefined, gt);
  const row = (pl.data.items || []).find((x) => x.id === sid);
  check("portal sees feedback", row && row.status === "reviewed" && row.feedback === "不错" && row.score === 90, JSON.stringify(row));
  const delParent = await api("DELETE", `/api/v1/portal/recording-submissions/${sid}`, undefined, gt);
  check("parent cannot delete reviewed (409)", delParent.status === 409, `${delParent.status} ${JSON.stringify(delParent.data)}`);
  const delTeacher = await api("DELETE", `/api/v1/recording-submissions/${sid}`);
  check("teacher delete 200", delTeacher.status === 200, `${delTeacher.status} ${JSON.stringify(delTeacher.data)}`);
  const after = await api("GET", "/api/v1/recording-submissions?page=1&page_size=20");
  check("list no longer contains", !(after.data.items || []).some((x) => x.id === sid), "");
  globalThis.__gid = guardianID;
}
async function cleanup() {
  if (studentID) await api("DELETE", `/api/v1/students/${studentID}?force=1`);
  const gs = await api("GET", "/api/v1/guardians?page=1&page_size=50");
  for (const g of (gs.data?.items || [])) {
    if (String(g.phone).startsWith("137") && String(g.name || "") === "") {
      await api("DELETE", `/api/v1/guardians/${g.id}`);
    }
  }
}
main().catch((e) => { console.error("ERROR", e.message || e); failed.push("fatal"); }).finally(async () => {
  try { await cleanup(); } catch (e) { console.error("cleanup", e.message); }
  console.log(`\n${passed} passed, ${failed.length} failed`);
  if (failed.length) console.log("failed:", failed.join(", "));
  process.exitCode = failed.length ? 1 : 0;
});
