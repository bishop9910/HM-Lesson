// 工作 7 线上校验：资料 audience「同类型 OR、跨类型 AND」+ 归档后门户计数。
// 用法：HM_BASE=https://... node scripts/dev/probe-work7.mjs
const BASE = (process.env.HM_BASE || "https://hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com").replace(/\/$/, "");
const PHONE = process.env.HM_PROBE_PHONE || "18852390970";
const PASS = process.env.HM_PROBE_PASSWORD || "hm123456";

let passed = 0;
const failed = [];
const cleanup = { students: [], materials: [], guardians: [] };
let token = "";

function check(name, ok, detail) {
  if (ok) { passed++; console.log(`PASS  ${name}`); }
  else { failed.push(name); console.log(`FAIL  ${name}  ${detail ?? ""}`); }
}

async function api(method, path, body, auth = token) {
  const headers = { "content-type": "application/json" };
  if (auth) headers.authorization = `Bearer ${auth}`;
  const res = await fetch(BASE + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  let data = null;
  const text = await res.text();
  try { data = text ? JSON.parse(text) : null; } catch { data = text; }
  return { status: res.status, data };
}

async function loginOwner() {
  const r = await api("POST", "/api/v1/auth/login", { phone: PHONE, password: PASS }, "");
  if (r.status !== 200) throw new Error(`owner login ${r.status} ${JSON.stringify(r.data)}`);
  token = r.data.token;
}

async function createStudent(name, group, course) {
  const r = await api("POST", "/api/v1/students", {
    name,
    grade: "g3",
    school: "探针中学",
    group_code: group,
    status: "active",
    course_tags: [course],
    tags: [],
  });
  if (r.status !== 201) throw new Error(`create student ${r.status} ${JSON.stringify(r.data)}`);
  cleanup.students.push(r.data.student.id);
  return r.data.student;
}

async function bindingCode(studentID) {
  const r = await api("POST", `/api/v1/students/${studentID}/binding-codes`, {});
  if (r.status !== 201) throw new Error(`binding code ${r.status} ${JSON.stringify(r.data)}`);
  return r.data.code;
}

async function guardianLogin(phone, code) {
  const r = await api("POST", "/api/v1/auth/guardian/login", { phone, code, password: "12345678" }, "");
  if (r.status !== 200) throw new Error(`guardian login ${r.status} ${JSON.stringify(r.data)}`);
  return r.data.token;
}

async function createMaterial(title, audiences, categoryID) {
  const r = await api("POST", "/api/v1/materials", {
    category_id: categoryID,
    title,
    description: "probe",
    grade: "g3",
    files: [{ name: "probe.txt", file_id: "cloud://probe-work7/a.txt", size: 1 }],
  });
  if (r.status !== 201) throw new Error(`create material ${r.status} ${JSON.stringify(r.data)}`);
  const id = r.data.material.id;
  cleanup.materials.push(id);
  const a = await api("PUT", `/api/v1/materials/${id}/audiences`, { audiences });
  if (a.status !== 200) throw new Error(`set audiences ${a.status} ${JSON.stringify(a.data)}`);
  const p = await api("POST", `/api/v1/materials/${id}/publish`, {});
  if (p.status !== 200) throw new Error(`publish ${p.status} ${JSON.stringify(p.data)}`);
  return id;
}

const titles = (r) => (r.data?.items || []).map((m) => m.title);

async function main() {
  const h = await api("GET", "/healthz", undefined, "");
  check("healthz", h.status === 200, JSON.stringify(h.data));
  await loginOwner();

  const suffix = Date.now().toString(36).slice(-5);
  const A = await createStudent(`探针A${suffix}`, "one_on_one", "one_on_one");
  const B = await createStudent(`探针B${suffix}`, "class_active", "class");
  const cats = await api("GET", "/api/v1/material-categories");
  const categoryID = (cats.data?.items || cats.data?.categories || [])[0]?.id;
  if (!categoryID) throw new Error(`no material category: ${JSON.stringify(cats.data)}`);

  const m1 = await createMaterial(`探针-高三一对一-${suffix}`,
    [{ audience_type: "grade", audience_value: "g3" }, { audience_type: "course", audience_value: "one_on_one" }], categoryID);
  const m2 = await createMaterial(`探针-高三通用-${suffix}`,
    [{ audience_type: "grade", audience_value: "g3" }], categoryID);

  const codeA = await bindingCode(A.id);
  const codeB = await bindingCode(B.id);
  const g1 = await guardianLogin(`139${String(Date.now()).slice(-8)}`, codeA);
  const g2 = await guardianLogin(`138${String(Date.now()).slice(-8)}`, codeB);

  const g1Before = await api("GET", "/api/v1/portal/materials", undefined, g1);
  const t1 = titles(g1Before);
  check("G1 同时命中 grade+course", t1.includes(`探针-高三一对一-${suffix}`) && t1.includes(`探针-高三通用-${suffix}`), JSON.stringify(t1));

  const g2Before = await api("GET", "/api/v1/portal/materials", undefined, g2);
  const t2 = titles(g2Before);
  check("G2 不命中仅 grade+course 的资料", !t2.includes(`探针-高三一对一-${suffix}`), JSON.stringify(t2));
  check("G2 命中仅 grade 的资料", t2.includes(`探针-高三通用-${suffix}`), JSON.stringify(t2));

  const homeBefore = await api("GET", "/api/v1/portal/home", undefined, g1);
  check("归档前 G1 门户计数=2", homeBefore.data?.materials_count === 2, JSON.stringify(homeBefore.data?.materials_count));

  const ar = await api("POST", `/api/v1/materials/${m1}/archive`, {});
  check("归档资料 200", ar.status === 200, JSON.stringify(ar.data));

  const g1After = await api("GET", "/api/v1/portal/materials", undefined, g1);
  check("归档后 G1 列表只剩 1", titles(g1After).length === 1, JSON.stringify(titles(g1After)));
  const homeAfter = await api("GET", "/api/v1/portal/home", undefined, g1);
  check("归档后 G1 门户计数=1", homeAfter.data?.materials_count === 1, JSON.stringify(homeAfter.data?.materials_count));

  const g2After = await api("GET", "/api/v1/portal/materials", undefined, g2);
  const t2After = titles(g2After);
  check("G2 不受归档影响（仍见高三通用、不见高三一对一）",
    t2After.includes(`探针-高三通用-${suffix}`) && !t2After.includes(`探针-高三一对一-${suffix}`),
    JSON.stringify(t2After));
}

async function runCleanup() {
  for (const id of cleanup.materials) {
    await api("DELETE", `/api/v1/materials/${id}`, {});
  }
  for (const id of cleanup.students) {
    await api("DELETE", `/api/v1/students/${id}?force=1`, {});
  }
  console.log("cleanup done", cleanup);
}

main()
  .catch((e) => { console.error("ERROR", e.message || e); failed.push("fatal"); })
  .finally(async () => {
    try { await runCleanup(); } catch (e) { console.error("cleanup error", e.message); }
    console.log(`\n${passed} passed, ${failed.length} failed`);
    if (failed.length) console.log("failed:", failed.join(", "));
    process.exitCode = failed.length ? 1 : 0;
  });
