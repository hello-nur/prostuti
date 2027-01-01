/* Prostuti — SSC / HSC / Admission exam preparation app */
(function () {
"use strict";
const C = window.CATALOG, SUB = C.SUBJECTS, AI = window.AI;
const CFG = window.PROSTUTI_CONFIG || {};
const KEY = "prostuti_v1";

/* ---- several profiles on one phone (brothers and sisters sharing it): each keeps its own progress, sign-in and
   settings under its own storage key, and a 4-digit PIN guards opening it. Question packs are shared. ---- */
const PROF_KEY = "prostuti_profiles", UNLOCK_KEY = "prostuti_unlocked";
const profKey = id => (id === "p0" ? KEY : KEY + "_" + id);
function loadProfiles() {
  try {
    const j = JSON.parse(localStorage.getItem(PROF_KEY) || "null");
    if (j && Array.isArray(j.list) && j.list.length && j.list.some(x => x.id === j.cur)) return j;
  } catch (e) {}
  return { list: [{ id: "p0", name: "", pin: "" }], cur: "p0" };
}
let PROFS = loadProfiles();
const SKEY = profKey(PROFS.cur);
function saveProfiles() { try { localStorage.setItem(PROF_KEY, JSON.stringify(PROFS)); } catch (e) {} }
// A PIN is kept only as a hash. It keeps a sibling out of your progress; it is not a password.
function pinHash(id, pin) {
  let h = 2166136261 >>> 0;
  const s = "prostuti:" + id + ":" + pin;
  for (let round = 0; round < 500; round++) for (let i = 0; i < s.length; i++) { h ^= s.charCodeAt(i) + round; h = Math.imul(h, 16777619) >>> 0; }
  return h.toString(16);
}
let LOCKED = PROFS.list.length > 1 && (() => { try { return sessionStorage.getItem(UNLOCK_KEY) !== PROFS.cur; } catch (e) { return true; } })();

/* ---------------- storage ---------------- */
function defaults() {
  return {
    profile: null,
    settings: { lang: "en", theme: "system", apiKey: "", model: "", goal: 30, examDate: "" },
    stats: { ans: {}, days: {}, history: [] },
    bm: [], mis: [], ai: [], chat: [], chats: [], chatId: null,
    admin: { on: false, real: null, hash: "" }, reported: [], aiChecked: true, topics: {}, topicUse: {},
    acct: null, outbox: { ans: [], bm: {}, sending: null }, lastSync: 0
  };
}
function load() {
  let d = defaults();
  try {
    const j = JSON.parse(localStorage.getItem(SKEY) || "null");
    if (j) { d = Object.assign(d, j); d.settings = Object.assign(defaults().settings, j.settings || {}); d.stats = Object.assign(defaults().stats, j.stats || {}); }
    if (!Array.isArray(d.chats)) d.chats = [];
    d.admin = Object.assign({ on: false, real: null, hash: "" }, d.admin || {});
    if (!Array.isArray(d.reported)) d.reported = [];
    if (!d.topics || typeof d.topics !== "object") d.topics = {};
    if (!d.topicUse || typeof d.topicUse !== "object") d.topicUse = {};
    d.outbox = Object.assign({ ans: [], bm: {}, sending: null }, d.outbox || {});
    if (!j.aiChecked) { // AI questions made before answer-checking existed may have wrong keys: remove them once
      const old = new Set((d.ai || []).map(q => q.id));
      d.ai = []; d.bm = (d.bm || []).filter(i => !old.has(i)); d.mis = (d.mis || []).filter(i => !old.has(i));
      d.aiChecked = true;
    }
    if (d.chat && d.chat.length && !d.chats.length) { // move the old single chat into a session
      const first = d.chat.find(m => m.role === "user");
      d.chats = [{ id: "c0", title: first ? String(first.text).slice(0, 40) : "Chat", sub: "", topic: "", msgs: d.chat, t: Date.now() }];
      d.chatId = "c0"; d.chat = [];
    }
  } catch (e) {}
  return d;
}
let S = load();
(() => { // keep the profile list's name in step with the profile itself
  const me = PROFS.list.find(x => x.id === PROFS.cur);
  if (me && S.profile && S.profile.name && me.name !== S.profile.name && PROFS.list.length > 1) { me.name = S.profile.name; saveProfiles(); }
})();
function save() { try { localStorage.setItem(SKEY, JSON.stringify(S)); } catch (e) { toast(L("Storage is full — clear some AI questions in Settings.", "স্টোরেজ পূর্ণ — সেটিংস থেকে কিছু AI প্রশ্ন মুছুন।")); } }

/* ---------------- helpers ---------------- */
const $ = (s, r) => (r || document).querySelector(s);
const esc = s => String(s == null ? "" : s).replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const bn = () => S.settings.lang === "bn";
/* The site's name, which an admin can change on the website, takes the place of Prostuti in the app's own texts. In Bangla
   only the first "প্রস্তুতি" is the name, as in server/settings/website.go. */
const brandEn = t => (S.brand ? t.replace(/Prostuti/g, () => S.brand.en) : t);
const brandBn = t => (S.brand ? t.replace(/প্রস্তুতি(তে|র)?|Prostuti/, (_, end) =>
  S.brand.bn + (!end || /[\u09be-\u09cc]$/.test(S.brand.bn) ? end || "" : end === "র" ? "-এর" : "-এ")) : t);
const L = (en, b) => (!S.brand || !/Prostuti/.test(en) ? (bn() ? b : en) : bn() ? brandBn(b) : brandEn(en));
const BD = "০১২৩৪৫৬৭৮৯";
const N = x => (bn() ? String(x).replace(/\d/g, d => BD[d]) : String(x));
const sn = id => (SUB[id] ? (bn() ? SUB[id].bn : SUB[id].en) : id);
const today = () => { const d = new Date(); return d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0") + "-" + String(d.getDate()).padStart(2, "0"); };
const shuffle = a => { a = a.slice(); for (let i = a.length - 1; i > 0; i--) { const j = Math.floor(Math.random() * (i + 1)); [a[i], a[j]] = [a[j], a[i]]; } return a; };
const qn = n => N(n) + " " + (bn() ? "প্রশ্ন" : n === 1 ? "question" : "questions");
const pct = (a, b) => (b ? Math.round((a / b) * 100) : 0);
const LET_EN = ["A", "B", "C", "D"], LET_BN = ["ক", "খ", "গ", "ঘ"];
const letter = (i, q) => {
  const b = !q ? bn() : q.src === "bank" ? q.s === "ban" : contentLang(q.s) === "bn";
  return b ? LET_BN[i] : LET_EN[i];
};
function delatex(t) { // AI sometimes writes LaTeX; show it as plain Unicode math
  const sup = { "0": "⁰", "1": "¹", "2": "²", "3": "³", "4": "⁴", "5": "⁵", "6": "⁶", "7": "⁷", "8": "⁸", "9": "⁹", "-": "⁻", "+": "⁺", "n": "ⁿ" };
  const sub = { "0": "₀", "1": "₁", "2": "₂", "3": "₃", "4": "₄", "5": "₅", "6": "₆", "7": "₇", "8": "₈", "9": "₉" };
  let s = String(t == null ? "" : t);
  // LaTeX whose backslash was eaten as a JSON escape: \t-imes, \b-eta, \f-rac, \r-ightarrow, \v-ec …
  s = s.replace(/\x09(imes|heta|an|ext)/g, "\\t$1").replace(/\x08(eta|ar|oldsymbol)/g, "\\b$1").replace(/\x0c(rac)/g, "\\f$1").replace(/\x0d(ightarrow|ho)/g, "\\r$1").replace(/\x0b(ec)/g, "\\v$1");
  s = s.replace(/\\?(?<![A-Za-z])vec\s*\{?([A-Za-z])\}?(?![a-z])/g, "$1⃗").replace(/\\?(?<![A-Za-z])hat\s*\{?([ijk])\}?(?![a-z])/g, (m, c) => ({ i: "î", j: "ĵ", k: "k̂" })[c]);
  s = s.replace(/\^\s*\{?\\circ\}?/g, "°");
  s = s.replace(/\^\{([0-9n+-]+)\}|\^([0-9n])/g, (m, a, b) => (a || b).split("").map(c => sup[c] || c).join(""));
  s = s.replace(/_\{([0-9]+)\}|_([0-9])/g, (m, a, b) => (a || b).split("").map(c => sub[c] || c).join(""));
  const wrap = x => (/^[\w.²³⁻⁰¹⁴-⁹√]+$/.test(x) ? x : "(" + x + ")");
  for (let i = 0; i < 4; i++) {
    s = s.replace(/\\[dt]?frac\{([^{}]*)\}\{([^{}]*)\}/g, (m, p, q) => wrap(p) + "/" + wrap(q)).replace(/\\sqrt\{([^{}]*)\}/g, (m, p) => "√" + wrap(p));
    s = s.replace(/\\(?:text|mathrm|mathbf|operatorname|boxed)\{([^{}]*)\}/g, "$1").replace(/\\vec\{([^{}]*)\}/g, "$1⃗").replace(/\\hat\{([^{}]*)\}/g, "$1̂");
  }
  s = s.replace(/\\(?:mathbf|mathrm|boldsymbol|bf|rm|text)\s+([A-Za-z0-9])/g, "$1");
  s = s.replace(/\\vec\s*([A-Za-z])/g, "$1⃗").replace(/\\hat\s*([A-Za-z])/g, "$1̂").replace(/\\(?:overrightarrow|vec)\{?([A-Za-z]+)\}?/g, "$1⃗");
  const sym = { times: "×", cdot: "·", div: "÷", pm: "±", le: "≤", leq: "≤", ge: "≥", geq: "≥", ne: "≠", neq: "≠", approx: "≈", infty: "∞", pi: "π", theta: "θ", alpha: "α", beta: "β", gamma: "γ", Delta: "Δ", delta: "δ", lambda: "λ", mu: "μ", omega: "ω", Omega: "Ω", rho: "ρ", sigma: "σ", phi: "φ", circ: "°", degree: "°", rightarrow: "→", to: "→", Rightarrow: "⇒", leftarrow: "←", sum: "Σ", int: "∫", partial: "∂", sqrt: "√" };
  ["sin", "cos", "tan", "cot", "sec", "csc", "cosec", "log", "ln", "lim", "exp", "min", "max"].forEach(f => { sym[f] = f; });
  Object.keys(sym).sort((a, b) => b.length - a.length).forEach(k => { s = s.replace(new RegExp("\\\\" + k + "(?![a-z])", "g"), sym[k] + (/^[a-z]{2,}$/.test(sym[k]) ? " " : "")); });
  s = s.replace(/\\([A-Za-z]+)/g, (m, w) => (/^(left|right|quad|qquad|displaystyle|mathbf|mathrm)$/.test(w) ? " " : m));
  s = s.replace(/\\[\[\]()]/g, "").replace(/\$\$?/g, "").replace(/\\[,;! ]/g, " ").replace(/[{}]/g, "");
  return s;
}
function md(t) { // tiny, safe markdown for AI text
  return esc(delatex(t)).replace(/\*\*(.+?)\*\*/g, "<b>$1</b>").replace(/^#{1,4}\s*(.+)$/gm, "<b>$1</b>").replace(/^\s*[\*\-]\s+/gm, "• ");
}

/* ---------------- question pool ---------------- */
const BANK = window.QBANK.map((r, i) => ({ id: "b" + i, s: r[0], c: r[1], q: r[2], o: r[3], a: r[4], e: r[5], src: "bank" }));

/* Question packs from the Prostuti server, kept apart from S because they are large and change rarely.
   PACKS[subject] = { v: version, ch: [[number, name]], q: [[serverId, chapterIndex, stem, options, answer, explanation]] }.
   A server question with the same stem as a built-in one is that question: it keeps its built-in id (so saved
   progress stays) and takes the server's answer key, which the content team may have corrected. */
const PKEY = "prostuti_packs";
let PACKS = {};
try { PACKS = JSON.parse(localStorage.getItem(PKEY) || "{}") || {}; } catch (e) { PACKS = {}; }
let SRVQ = [], TO_SRV = {}, FROM_SRV = {};
const stemKey = (s, t) => s + "|" + String(t == null ? "" : t).replace(/\s+/g, " ").trim().toLowerCase();
const BANK_BY_STEM = {};
BANK.forEach(q => { BANK_BY_STEM[stemKey(q.s, q.q)] = q; });
/* Other question types (picture, match, fill-in, true/false, order, listening) come in packs too, for apps that ask for
   them. They live apart from the MCQ pool, which mock tests and the Daily Dose use, and have their own practice screen.
   A type this app does not know is skipped. */
const XTYPES = ["picture", "match", "fill", "truefalse", "order", "listening"];
let XQ = [];
function mergePacks() {
  SRVQ = []; TO_SRV = {}; FROM_SRV = {}; XQ = [];
  Object.keys(PACKS).forEach(sid => {
    const p = PACKS[sid], sub = SUB[sid]; if (!p || !sub) return;
    (p.ch || []).slice().sort((a, b) => a[0] - b[0]).forEach(c => { if (c[0] === sub.ch.length + 1) sub.ch.push(c[1]); });
    (p.q || []).forEach(r => {
      const [sv, c, q, o, a, e, past] = r;
      if (!(c >= 0 && c < sub.ch.length) || !Array.isArray(o) || o.length !== 4 || !(a >= 0 && a < 4)) return;
      const same = BANK_BY_STEM[stemKey(sid, q)];
      if (same) { same.o = o; same.a = a; same.past = past; if (e) same.e = e; }
      const id = same ? same.id : "s" + sv;
      TO_SRV[id] = sv; FROM_SRV[sv] = id;
      if (!same) SRVQ.push({ id, s: sid, c, q, o, a, e: e || "", src: "server", past });
    });
    (p.x || []).forEach(x => {
      if (XTYPES.indexOf(x.t) < 0 || !(x.c >= 0 && x.c < sub.ch.length) || !Array.isArray(x.o) || !x.o.length) return;
      XQ.push(Object.assign({ id: "x" + x.sv, s: sid }, x));
    });
  });
}
mergePacks();
let BYID = {};
function reindex() {
  BYID = {}; BANK.concat(SRVQ, S.ai).forEach(q => { BYID[q.id] = q; });
  Object.values(S.dose || {}).forEach(d => (d.qs || []).forEach(q => { if (!BYID[q.id]) BYID[q.id] = q; }));
}
reindex();
const pool = (filter) => BANK.concat(SRVQ, S.ai).filter(q => S.reported.indexOf(q.id) < 0 && filter(q));

/* ---------------- profile helpers ---------------- */
const P = () => S.profile || {};
const TGT = ex => !!(C.EXAMS[ex] && C.EXAMS[ex].targets);
const tgtOf = p => (TGT(p.exam) ? C.EXAMS[p.exam].targets[p.target] || null : null);
function mySubs() {
  const p = P();
  if (TGT(p.exam)) return (tgtOf(p) || Object.values(C.EXAMS[p.exam].targets)[0]).subs;
  const ex = C.EXAMS[p.exam] || C.EXAMS.SSC;
  return ex.groups[p.group] || ex.groups.science;
}
function examLabel() {
  const p = P();
  if (TGT(p.exam)) { const t = tgtOf(p); return t ? (bn() ? t.bn : t.en) : (bn() ? C.EXAMS[p.exam].bn : C.EXAMS[p.exam].en); }
  const g = C.GROUPS[p.group];
  return (bn() ? C.EXAMS[p.exam].bn : C.EXAMS[p.exam].en) + " " + N(p.year || "") + (g ? " · " + (bn() ? g.bn : g.en) : "");
}
const examDate = () => S.settings.examDate || C.DEFAULT_DATES[P().exam] || "";
const defaultNeg = () => ((tgtOf(P()) || {}).neg || 0);
const apiKey = () => S.settings.apiKey || CFG.apiKey || "";
const groqKey = () => S.settings.groqKey || CFG.groqKey || "";
const hasAI = () => !!(apiKey() || groqKey());
const saveModel = (p, m) => { if (p === "groq") S.settings.groqModel = m; else S.settings.model = m; save(); };
const aiKeys = () => ({ key: apiKey(), groqKey: groqKey(), model: S.settings.model, groqModel: S.settings.groqModel, onModel: saveModel });
const contentLang = (sid) => (sid === "ban" ? "bn" : sid === "eng" ? "en" : (P().version || "bn"));

/* ---------------- stats ---------------- */
/* The real exams a question came in, as badges such as RU-2021 or SSC · Dhaka Board 2023. The website's PastExamBadges writes the same. */
const BOARD_BN = { Dhaka: "ঢাকা", Rajshahi: "রাজশাহী", Cumilla: "কুমিল্লা", Jashore: "যশোর", Chattogram: "চট্টগ্রাম", Barishal: "বরিশাল", Sylhet: "সিলেট", Dinajpur: "দিনাজপুর", Mymensingh: "ময়মনসিংহ", Madrasah: "মাদ্রাসা", Technical: "কারিগরি" };
function pastExam(x) {
  if (x.board) {
    const exam = x.exam === "SSC" ? L("SSC", "এসএসসি") : x.exam === "HSC" ? L("HSC", "এইচএসসি") : x.exam;
    return exam + " · " + L(x.board + " Board ", (BOARD_BN[x.board] || x.board) + " বোর্ড ") + x.year;
  }
  const name = (x.institution || x.exam) + "-" + x.year + (x.unit ? " · " + (/unit|ইউনিট/i.test(x.unit) ? x.unit : x.unit + L(" unit", " ইউনিট")) : "");
  return x.exam === "Test exam" ? L("Test exam", "টেস্ট পরীক্ষা") + " · " + name : name;
}
const examBadges = list => (Array.isArray(list) && list.length ? '<div style="display:flex;flex-wrap:wrap;gap:6px;margin:6px 0">' + list.map(x => '<span class="pill sun">' + esc(pastExam(x)) + "</span>").join("") + "</div>" : "");
function record(q, ok, choice) {
  const sv = TO_SRV[q.id];
  if (S.acct && sv && choice != null) { // sent with the next sync, so the website and leaderboards count it
    S.outbox.ans.push({ question_id: sv, choice: choice, answered_at: new Date().toISOString() });
    if (S.outbox.ans.length > 3000) S.outbox.ans.splice(0, S.outbox.ans.length - 3000);
  }
  const a = S.stats.ans[q.id] || { c: 0, w: 0 };
  ok ? a.c++ : a.w++; a.t = Date.now(); S.stats.ans[q.id] = a;
  const d = today(); S.stats.days[d] = (S.stats.days[d] || 0) + 1;
  if (ok) { S.stats.right = S.stats.right || {}; S.stats.right[d] = (S.stats.right[d] || 0) + 1; }
  review(q.id, ok, d);
}
/* spaced review: a wrong answer comes back after 1, 3, 7 and 21 days (the server's gaps when signed in); right each
   time and it leaves the mistakes list */
const addDays = (k, n) => { const d = new Date(k + "T00:00:00"); d.setDate(d.getDate() + n); return d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0") + "-" + String(d.getDate()).padStart(2, "0"); };
const revSteps = () => (S.srv && S.srv.steps) || [1, 3, 7, 21];
function review(id, ok, day) {
  S.rev = S.rev || {};
  const mi = S.mis.indexOf(id), it = S.rev[id], steps = revSteps();
  if (!ok) {
    if (mi < 0) S.mis.unshift(id);
    S.rev[id] = { s: 1, d: addDays(day, steps[0]) };
    return;
  }
  if (!it) { if (mi >= 0) S.mis.splice(mi, 1); return; } // a mistake from before spaced review: right once is enough
  if (it.d > day) return;
  if (it.s >= steps.length) { delete S.rev[id]; if (mi >= 0) S.mis.splice(mi, 1); return; }
  S.rev[id] = { s: it.s + 1, d: addDays(day, steps[it.s]) };
}
const dueIds = () => { const k = today(), r = S.rev || {}; return S.mis.filter(id => BYID[id] && (!r[id] || r[id].d <= k)); };
function streak() {
  if (S.acct && S.srv && S.srv.streak) return S.srv.streak.current;
  let n = 0; const d = new Date();
  if (!S.stats.days[today()]) d.setDate(d.getDate() - 1);
  for (;;) {
    const k = d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0") + "-" + String(d.getDate()).padStart(2, "0");
    if (S.stats.days[k]) { n++; d.setDate(d.getDate() - 1); } else break;
  }
  return n;
}
function subStats(sid, ch) {
  let c = 0, w = 0;
  for (const id in S.stats.ans) { const q = BYID[id]; if (!q || q.s !== sid || (ch != null && q.c !== ch)) continue; c += S.stats.ans[id].c; w += S.stats.ans[id].w; }
  return { c, w, n: c + w, p: pct(c, c + w) };
}
function weakChapters(limit) {
  const m = {};
  for (const id in S.stats.ans) {
    const q = BYID[id]; if (!q || mySubs().indexOf(q.s) < 0) continue;
    const k = q.s + "|" + q.c; m[k] = m[k] || { s: q.s, c: q.c, ok: 0, n: 0 };
    m[k].ok += S.stats.ans[id].c; m[k].n += S.stats.ans[id].c + S.stats.ans[id].w;
  }
  return Object.values(m).filter(x => x.n >= 3).map(x => Object.assign(x, { p: pct(x.ok, x.n) })).filter(x => x.p < 70).sort((a, b) => a.p - b.p).slice(0, limit || 5);
}
function smartPick(list, n) { // wrong first, then unseen, then the rest
  const t = [[], [], []];
  shuffle(list).forEach(q => { const a = S.stats.ans[q.id]; t[!a ? 1 : (a.w > a.c ? 0 : 2)].push(q); });
  return t[0].concat(t[1], t[2]).slice(0, n);
}

/* ---------------- router ---------------- */
let stack = [];
let quiz = null, timerId = null, modalOpen = null;
function go(v, p) { stack.push({ v, p: p || {} }); render(); window.scrollTo(0, 0); }
function replace(v, p) { stack[stack.length - 1] = { v, p: p || {} }; render(); window.scrollTo(0, 0); }
function tab(v) { if (v === "mock") mockCfg = null; stack = [{ v, p: {} }]; render(); window.scrollTo(0, 0); }
function back() {
  if (modalOpen) { closeModal(); return true; }
  const cur = stack[stack.length - 1];
  if (cur && cur.v === "quiz" && quiz && !quiz.done) { confirmLeave(); return true; }
  if (stack.length > 1) { stack.pop(); stopTimer(); render(); return true; }
  if (cur && cur.v !== "home" && S.profile) { tab("home"); return true; }
  return false;
}
window.appBack = back; // called by Android back button

/* ---------------- UI primitives ---------------- */
let toastT;
function toast(m) {
  let t = $(".toast"); if (!t) { t = document.createElement("div"); t.className = "toast"; t.setAttribute("role", "status"); document.body.appendChild(t); }
  t.textContent = m; t.style.display = "block"; clearTimeout(toastT); toastT = setTimeout(() => { t.style.display = "none"; }, 2600);
}
function modal(html, onClose) {
  closeModal();
  const m = document.createElement("div"); m.className = "modal";
  m.innerHTML = '<div class="sheet" role="dialog" aria-modal="true">' + html + "</div>";
  m.addEventListener("click", e => { if (e.target === m) closeModal(); });
  document.body.appendChild(m); modalOpen = { el: m, onClose };
}
function closeModal() { if (modalOpen) { modalOpen.el.remove(); const f = modalOpen.onClose; modalOpen = null; if (f) f(); } }
function ask(title, body, okText, onOk, danger) {
  modal('<h2 style="margin:0 0 6px;font-size:19px">' + esc(title) + '</h2><p class="mute" style="margin:0 0 16px">' + esc(body) + '</p><div class="row"><button class="btn line grow" data-a="closeModal">' + L("Cancel", "বাতিল") + '</button><button class="btn grow ' + (danger ? "red" : "") + '" id="askOk">' + esc(okText) + "</button></div>");
  $("#askOk").onclick = () => { closeModal(); onOk(); };
}
const ICON = {
  home: '<path d="M3 11l9-7 9 7v9a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z"/>',
  book: '<path d="M4 4h6a3 3 0 0 1 3 3v13a2 2 0 0 0-2-2H4zM20 4h-6a3 3 0 0 0-3 3v13a2 2 0 0 1 2-2h7z"/>',
  mock: '<circle cx="12" cy="13" r="8"/><path d="M12 9v4l3 2M9 2h6"/>',
  ai: '<path d="M12 3l1.8 4.7L18.5 9.5l-4.7 1.8L12 16l-1.8-4.7L5.5 9.5l4.7-1.8z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8z"/>',
  prog: '<path d="M4 20V10M10 20V4M16 20v-7M22 20H2"/>'
};
const svg = k => '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' + ICON[k] + "</svg>";

/* ---------------- render ---------------- */
function applyTheme() {
  const t = S.settings.theme;
  if (t === "system") document.documentElement.removeAttribute("data-theme"); else document.documentElement.setAttribute("data-theme", t);
  document.documentElement.setAttribute("data-color", S.settings.color || "green");
  document.documentElement.lang = bn() ? "bn" : "en";
}
function render() {
  applyTheme();
  closeLab();
  if (LOCKED) stack = [{ v: "who", p: (stack[0] && stack[0].v === "who" && stack[0].p) || {} }]; // nothing else opens until a PIN is given
  if (!LOCKED && !S.profile && (!stack.length || stack[0].v !== "onboard")) stack = [{ v: "onboard", p: { step: 0 } }];
  if (!stack.length) stack = [{ v: "home", p: {} }];
  const cur = stack[stack.length - 1];
  const V = VIEWS[cur.v] || VIEWS.home;
  const out = V(cur.p);
  const tabs = [["home", L("Home", "হোম")], ["subjects", L("Subjects", "বিষয়")], ["mock", L("Mock Test", "মডেল টেস্ট")], ["tutor", L("AI Tutor", "AI শিক্ষক")], ["progress", L("Progress", "অগ্রগতি")]];
  const root = stack[0].v;
  const lead = stack.length > 1 || out.backBtn ? '<button class="iconbtn" data-a="back" aria-label="' + L("Back", "পেছনে") + '">‹</button>'
    : S.profile && cur.v !== "onboard" && cur.v !== "who" ? '<button class="iconbtn" data-a="drawer" aria-label="' + L("Menu", "মেনু") + '">' + MENU + "</button>" : "";
  $("#app").innerHTML =
    (out.top === false ? "" : '<header class="top">' + lead + "<h1>" + (out.title || "") + "</h1>" + (out.right || "") + "</header>") +
    '<main class="' + (out.nav === false ? "noNav" : "") + '">' + out.html + "</main>" +
    (out.nav === false ? "" : '<nav class="nav"><div class="in">' + tabs.map(t => '<button data-a="tab" data-v="' + t[0] + '" class="' + (root === t[0] ? "on" : "") + '">' + svg(t[0] === "subjects" ? "book" : t[0] === "progress" ? "prog" : t[0] === "tutor" ? "ai" : t[0]) + "<span>" + t[1] + "</span></button>").join("") + "</div></nav>" + (S.acct && cur.v !== "tutor" ? chatBubble() : ""));
  if (out.after) out.after();
  syncBars();
}
/* Colour the Android status bar to match the app bar (or the page when there is none). */
let lastBar = "";
function syncBars() {
  const B = window.AndroidBridge; if (!B || !B.setStatusBar) return;
  const top = $(".top"), cs = getComputedStyle(top || document.body);
  const m = (cs.backgroundColor || "").match(/\d+(\.\d+)?/g); if (!m || m.length < 3) return;
  const [r, g, b] = m.slice(0, 3).map(Number);
  const hex = "#" + [r, g, b].map(x => Math.round(x).toString(16).padStart(2, "0")).join("");
  const darkIcons = (0.299 * r + 0.587 * g + 0.114 * b) > 150;
  const k = hex + darkIcons; if (k === lastBar) return; lastBar = k;
  try { B.setStatusBar(hex, darkIcons); } catch (e) { /* older app shell */ }
}

/* ---------------- side menu ---------------- */
const MENU = '<svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="M4 7h16M4 12h16M4 17h16"/></svg>';
function openDrawer() {
  closeModal();
  const p = P(), cur = stack[0].v;
  const it = (ic, t, a, v, on) => '<button class="di' + (on ? " on" : "") + '" data-a="dr" data-x="' + a + '"' + (v ? ' data-v="' + v + '"' : "") + '><span class="ic" aria-hidden="true">' + ic + "</span><span>" + t + "</span></button>";
  const m = document.createElement("div"); m.className = "drawer";
  m.innerHTML = '<nav role="dialog" aria-modal="true" aria-label="' + L("Menu", "মেনু") + '"><div class="dh"><div class="lg" aria-hidden="true">' + ((S.brand && S.brand.letters) || "প্র") + '</div><b>' + (p.name ? esc(p.name) : brandEn("Prostuti")) + "</b><span>" + esc(examLabel()) + "</span></div>" +
    it("🏠", L("Home", "হোম"), "tab", "home", cur === "home") +
    it("📚", L("Subjects", "বিষয়সমূহ"), "tab", "subjects", cur === "subjects") +
    it("⏱", L("Mock test", "মডেল টেস্ট"), "tab", "mock", cur === "mock") +
    it("✨", L("AI tutor", "AI শিক্ষক"), "tab", "tutor", cur === "tutor") +
    it("📊", L("Progress", "অগ্রগতি"), "tab", "progress", cur === "progress") + "<hr>" +
    it("⚡", L("Quick practice", "দ্রুত অনুশীলন"), "quick") +
    (p.exam !== "JOB" ? it("✍", L("Creative questions (CQ)", "সৃজনশীল প্রশ্ন"), "pickCQ") : "") +
    it("✗", L("My mistakes", "আমার ভুলগুলো"), "mistakes") +
    it("★", L("Bookmarks", "বুকমার্ক"), "bookmarks") +
    (labSubjects().length ? it("🧪", L("Science lab", "বিজ্ঞান ল্যাব"), "go", "lab") : "") +
    it("💬", L("Tutor chats", "শিক্ষক চ্যাট"), "openChats") + "<hr>" +
    (serverUrl() ? (S.acct
      ? it("🏆", L("Live exams", "লাইভ পরীক্ষা"), "go", "exams") + it("📈", L("League & leaderboard", "লিগ ও লিডারবোর্ড"), "go", "league") + it("🎯", L("Quests & badges", "কোয়েস্ট ও ব্যাজ"), "go", "quests") + it("🤝", L("Friends", "বন্ধুরা"), "go", "friends") + it("👥", L("Study groups", "স্টাডি গ্রুপ"), "go", "groups") + it("💬", L("Messages", "বার্তা") + (S.acct.chats ? " (" + N(S.acct.chats) + ")" : ""), "go", "dms") + it("⚔️", L("Live battle", "লাইভ ব্যাটল"), "go", "battles") + it("🏫", L("School battle", "স্কুল প্রতিযোগিতা"), "go", "schools") + it("📝", L("Write & get marked", "লিখে মূল্যায়ন"), "go", "cqbank") + it("📷", L("Snap a question", "প্রশ্নের ছবি তোলো"), "go", "snap") + it("🧑‍🏫", L("My classes", "আমার ক্লাস"), "go", "classes") +
        it("✉️", L("Notifications", "নোটিফিকেশন") + (S.acct.inbox ? " (" + N(S.acct.inbox) + ")" : ""), "go", "inbox") + it("🔔", L("Notices", "নোটিশ") + (S.acct.unread ? " (" + N(S.acct.unread) + ")" : ""), "go", "notices") + it("📄", L("Circulars", "বিজ্ঞপ্তি"), "go", "circulars") + it("🧩", L("More question types", "আরও ধরনের প্রশ্ন"), "go", "types") + it("✍️", L("IELTS Writing", "আইইএলটিএস রাইটিং"), "openWebPath", "/ielts/writing") + it("🎙", L("IELTS Speaking", "আইইএলটিএস স্পিকিং"), "openWebPath", "/ielts/speaking") + it("🙋", L("Ask a teacher", "শিক্ষককে প্রশ্ন"), "openWebPath", "/ask") + it("👪", L("For parents", "অভিভাবকদের জন্য"), "openWebPath", "/parent") + it("👤", L("Account & sync", "অ্যাকাউন্ট ও সিঙ্ক"), "toAccount")
      : it("👤", L("Sign in & sync", "সাইন ইন ও সিঙ্ক"), "toAccount")) + "<hr>" : "") +
    it("🎯", L("Change exam / class", "পরীক্ষা বা শ্রেণি বদলাও"), "editProfile") +
    it("অ/A", bn() ? "Switch to English" : "বাংলায় দেখো", "langFlip") +
    it("⚙", L("Settings & AI keys", "সেটিংস ও AI কী"), "toSettings") +
    (isAdmin() ? it("🛡", L("Admin", "অ্যাডমিন"), "go", "admin") : "") + "</nav>";
  m.addEventListener("click", e => { if (e.target === m) closeModal(); });
  document.body.appendChild(m); modalOpen = { el: m };
  const f = m.querySelector(".di"); if (f) f.focus();
}

/* ---------------- actions (delegated) ---------------- */
const ACT = {
  back: () => back(), tab: d => tab(d.v), closeModal: () => closeModal(),
  go: d => go(d.v, Object.assign({}, d)),
};
document.addEventListener("click", e => {
  const b = e.target.closest("[data-a]"); if (!b) return;
  const f = ACT[b.dataset.a]; if (f) { e.preventDefault(); f(b.dataset, b); }
});
ACT.drawer = () => openDrawer();
ACT.dr = (d, el) => {
  closeModal();
  const f = ACT[d.x]; if (f) f(d, el);
};
ACT.langFlip = () => { S.settings.lang = bn() ? "en" : "bn"; save(); render(); };

/* =================================================================
   VIEWS
   ================================================================= */
const VIEWS = {};

/* ---------- Onboarding ---------- */
let draft = null;
VIEWS.onboard = function (p) {
  draft = draft || Object.assign({ name: S.draftName || "", exam: "", group: "", target: "", board: "Dhaka", year: "2027", version: "bn" }, S.profile || {});
  const st = p.step || 0;
  const steps = '<div class="steps">' + [0, 1, 2, 3].map(i => '<i class="' + (i <= st ? "on" : "") + '"></i>').join("") + "</div>";
  let h = "";
  if (st === 0) {
    h = '<div style="padding-top:10px"><div style="display:flex;gap:8px;margin-bottom:14px" aria-hidden="true">' + [0, 1, 2, 3].map(i => '<span class="num" style="width:40px;height:40px;' + (i === 1 ? "background:var(--pri);border-color:var(--pri);color:var(--pri-ink)" : "") + '">' + LET_BN[i] + "</span>").join("") + "</div>" +
      '<div class="ob-hero">' + L("Your exam, prepared — one bubble at a time.", "তোমার পরীক্ষার পূর্ণ প্রস্তুতি — এক একটি বৃত্ত ভরাট করে।") + "</div>" +
      '<p class="mute">' + L("Chapter-wise MCQ practice, mock tests, AI-made questions and an AI tutor for SSC, HSC, university admission and job exams (BCS, bank, primary, NTRCA).", "SSC, HSC, ভর্তি ও চাকরির পরীক্ষার (বিসিএস, ব্যাংক, প্রাথমিক, NTRCA) জন্য অধ্যায়ভিত্তিক MCQ, মডেল টেস্ট, AI প্রশ্ন ও AI শিক্ষক।") + "</p>" +
      '<label class="f">App language / অ্যাপের ভাষা</label><div class="chips">' +
      '<button class="chip ' + (!bn() ? "on" : "") + '" data-a="setLang" data-l="en">English</button><button class="chip ' + (bn() ? "on" : "") + '" data-a="setLang" data-l="bn">বাংলা</button></div>' +
      '<label class="f" for="obName">' + L("Your name", "তোমার নাম") + '</label><input class="in" id="obName" autocomplete="given-name" value="' + esc(draft.name) + '" placeholder="' + L("e.g. Nusrat", "যেমন: নুসরাত") + '"></div>';
  } else if (st === 1) {
    h = '<div class="ob-hero" style="font-size:24px">' + L("Which exam are you preparing for?", "কোন পরীক্ষার প্রস্তুতি নিচ্ছ?") + '</div><div style="display:grid;gap:10px;margin-top:14px">' +
      [["SSC", L("SSC / Dakhil", "এসএসসি / দাখিল"), L("Class 9–10 syllabus", "নবম–দশম শ্রেণির সিলেবাস")], ["HSC", L("HSC / Alim", "এইচএসসি / আলিম"), L("Class 11–12 syllabus", "একাদশ–দ্বাদশ শ্রেণির সিলেবাস")], ["ADM", L("University / Medical / Engineering admission", "বিশ্ববিদ্যালয় / মেডিকেল / ইঞ্জিনিয়ারিং ভর্তি"), L("HSC syllabus + GK, with negative marking", "HSC সিলেবাস + সাধারণ জ্ঞান, নেগেটিভ মার্কিংসহ")], ["JOB", L("Job preparation: BCS, bank, primary, NTRCA", "চাকরির প্রস্তুতি: বিসিএস, ব্যাংক, প্রাথমিক, NTRCA"), L("For Honours/Masters students and graduates", "অনার্স/মাস্টার্স শিক্ষার্থী ও গ্র্যাজুয়েটদের জন্য")]]
        .map(x => '<button class="li card" style="margin:0;border:2px solid ' + (draft.exam === x[0] ? "var(--pri)" : "transparent") + '" data-a="obSet" data-k="exam" data-val="' + x[0] + '"><span class="num">' + (draft.exam === x[0] ? "✓" : "") + '</span><span class="t"><b>' + x[1] + "</b><span>" + x[2] + "</span></span></button>").join("") + "</div>";
  } else if (st === 2) {
    if (TGT(draft.exam)) {
      h = '<div class="ob-hero" style="font-size:24px">' + (draft.exam === "JOB" ? L("Which job exam?", "কোন চাকরির পরীক্ষা?") : L("Target admission test", "লক্ষ্য ভর্তি পরীক্ষা")) + '</div><div class="chips" style="margin-top:14px">' +
        Object.entries(C.EXAMS[draft.exam].targets).map(([k, t]) => '<button class="chip ' + (draft.target === k ? "on" : "") + '" data-a="obSet" data-k="target" data-val="' + k + '">' + (bn() ? t.bn : t.en) + "</button>").join("") + "</div>";
    } else {
      h = '<div class="ob-hero" style="font-size:24px">' + L("Your group", "তোমার বিভাগ") + '</div><div style="display:grid;gap:10px;margin-top:14px">' +
        Object.entries(C.GROUPS).map(([k, g]) => '<button class="li card" style="margin:0;border:2px solid ' + (draft.group === k ? "var(--pri)" : "transparent") + '" data-a="obSet" data-k="group" data-val="' + k + '"><span class="num">' + (draft.group === k ? "✓" : "") + '</span><span class="t"><b>' + (bn() ? g.bn : g.en) + "</b><span>" + C.EXAMS[draft.exam].groups[k].map(sn).join(", ") + "</span></span></button>").join("") + "</div>";
    }
  } else {
    h = '<div class="ob-hero" style="font-size:24px">' + L("A few last details", "শেষ কয়েকটি তথ্য") + "</div>" +
      (!TGT(draft.exam) ? '<label class="f" for="obBoard">' + L("Education board", "শিক্ষা বোর্ড") + '</label><select class="in" id="obBoard">' + C.BOARDS.map(b => '<option ' + (draft.board === b ? "selected" : "") + ">" + b + "</option>").join("") + "</select>" : "") +
      '<label class="f" for="obYear">' + L("Exam year", "পরীক্ষার বছর") + '</label><select class="in" id="obYear">' + ["2026", "2027", "2028", "2029"].map(y => '<option ' + (draft.year === y ? "selected" : "") + ">" + y + "</option>").join("") + "</select>" +
      '<label class="f">' + L("Your version (language of AI questions)", "তোমার ভার্সন (AI প্রশ্নের ভাষা)") + '</label><div class="chips"><button class="chip ' + (draft.version === "bn" ? "on" : "") + '" data-a="obSet" data-k="version" data-val="bn" data-stay="1">বাংলা ভার্সন</button><button class="chip ' + (draft.version === "en" ? "on" : "") + '" data-a="obSet" data-k="version" data-val="en" data-stay="1">English Version</button></div>' +
      '<p class="tiny mute" style="margin-top:14px">' + L("You can change all of this later in Settings.", "পরে সেটিংস থেকে সব পরিবর্তন করা যাবে।") + "</p>";
  }
  const canNext = st === 0 ? true : st === 1 ? !!draft.exam : st === 2 ? !!(TGT(draft.exam) ? draft.target : draft.group) : true;
  return {
    title: "", nav: false, top: false,
    html: '<div style="padding-top:calc(var(--sat) + 18px)">' + steps + h +
      '<div class="row" style="margin-top:24px">' + (st > 0 ? '<button class="btn line" data-a="obStep" data-d="-1">' + L("Back", "পেছনে") + "</button>" : "") +
      '<button class="btn grow" data-a="obStep" data-d="1" ' + (canNext ? "" : "disabled") + ">" + (st === 3 ? L("Start preparing", "প্রস্তুতি শুরু করো") : L("Continue", "পরবর্তী")) + "</button></div></div>"
  };
};
function obCapture() {
  const n = $("#obName"); if (n) draft.name = n.value.trim();
  const b = $("#obBoard"); if (b) draft.board = b.value;
  const y = $("#obYear"); if (y) draft.year = y.value;
}
ACT.setLang = d => { obCapture(); S.settings.lang = d.l; save(); render(); };
ACT.obSet = d => { obCapture(); draft[d.k] = d.val; if (d.k === "exam") { draft.group = ""; draft.target = ""; } render(); };
ACT.obStep = d => {
  obCapture();
  const cur = stack[stack.length - 1]; const st = (cur.p.step || 0) + Number(d.d);
  if (st > 3) {
    const first = !S.profile, locked = !(S.admin && S.admin.real) && accountTrack();
    // A signed-in student's group changes only once an admin approves it, so the account's group stays in force.
    const held = locked && trackSlug(draft) !== locked && (trackProfile(locked) || (S.profile && { exam: S.profile.exam, group: S.profile.group, target: S.profile.target }));
    if (held) Object.assign(draft, held);
    S.profile = draft; draft = null;
    if (!first) S.settings.examDate = "";
    save(); stack = [{ v: "home", p: {} }]; render();
    toast(held ? L("Changing your study group needs admin approval. Request it with a reason from your profile on the Prostuti website.", "পড়ার গ্রুপ বদলাতে অ্যাডমিনের অনুমোদন লাগে। প্রস্তুতি ওয়েবসাইটে প্রোফাইল থেকে কারণসহ অনুরোধ করো।") : L("All set! Good luck 🎯", "সব প্রস্তুত! শুভকামনা 🎯"));
    syncAll(false); // new subjects' packs, and the group on the student's account

    return;
  }
  if (st < 0) { if (S.profile) { draft = null; tab("settings"); } return; }
  cur.p.step = st; render(); window.scrollTo(0, 0);
};

/* ---------- Home ---------- */
VIEWS.home = function () {
  const p = P(), ed = examDate();
  let days = null;
  if (ed) { const t = new Date(ed + "T10:00:00"); days = Math.ceil((t - new Date()) / 86400000); }
  const done = S.stats.days[today()] || 0, goal = S.settings.goal || 30;
  const totalAns = Object.values(S.stats.ans).reduce((s, a) => s + a.c + a.w, 0);
  const totalOk = Object.values(S.stats.ans).reduce((s, a) => s + a.c, 0);
  const h = new Date().getHours();
  const hello = h < 12 ? L("Good morning", "শুভ সকাল") : h < 17 ? L("Good afternoon", "শুভ অপরাহ্ন") : L("Good evening", "শুভ সন্ধ্যা");
  const qod = qOfDay();
  const weak = weakChapters(3);
  const ringR = 26, ringC = 2 * Math.PI * ringR, ringP = Math.min(1, done / goal);
  const html =
    '<div class="admit"><div class="bub" aria-hidden="true">' + Array.from({ length: 16 }, (_, i) => '<i class="' + ([1, 6, 8, 15].indexOf(i) >= 0 ? "f" : "") + '"></i>').join("") + "</div>" +
    '<div class="k">' + esc(examLabel()) + (p.board && !TGT(p.exam) ? " · " + esc(p.board) : "") + "</div>" +
    (days == null ? '<div style="font-size:22px;font-weight:700;margin:6px 0">' + L("Set your exam date", "পরীক্ষার তারিখ দাও") + '</div><button class="btn ghost" style="min-height:40px" data-a="go" data-v="settings">' + L("Set date", "তারিখ ঠিক করো") + "</button>"
      : days > 0 ? '<div class="row" style="align-items:flex-end;gap:8px;margin-top:6px"><span class="big">' + N(days) + '</span><span style="padding-bottom:6px">' + L("days left", "দিন বাকি") + '</span></div><div class="k" style="margin-top:4px">' + L("Exam starts", "পরীক্ষা শুরু") + " " + esc(new Date(ed + "T10:00:00").toLocaleDateString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "long", year: "numeric" })) + "</div>"
      : '<div style="font-size:22px;font-weight:700;margin:6px 0">' + L("Exam time — you've got this!", "পরীক্ষা চলছে — তুমি পারবে!") + "</div>") + "</div>" +
    (isAdmin() ? '<button class="card row" style="width:100%;border:2px dashed var(--amber);text-align:start" data-a="go" data-v="admin"><span class="pill a">ADMIN</span><span class="grow small">' + L("Viewing as ", "দেখছ: ") + "<b>" + esc(examLabel()) + '</b></span><span class="small" style="color:var(--pri);font-weight:600">' + L("Switch ›", "বদলাও ›") + "</span></button>" : "") +
    updateBanner() + homeServer() + routineCard() + doseCard() +
    '<div class="card row"><svg class="ring" viewBox="0 0 64 64" aria-hidden="true"><circle cx="32" cy="32" r="' + ringR + '" fill="none" stroke="var(--line)" stroke-width="7"/><circle cx="32" cy="32" r="' + ringR + '" fill="none" stroke="var(--pri)" stroke-width="7" stroke-linecap="round" stroke-dasharray="' + ringC + '" stroke-dashoffset="' + ringC * (1 - ringP) + '" transform="rotate(-90 32 32)"/><text x="32" y="37" text-anchor="middle" font-size="15" font-weight="700" fill="currentColor">' + N(Math.round(ringP * 100)) + '%</text></svg>' +
    '<div class="grow"><b>' + esc(hello) + (p.name ? ", " + esc(p.name) : "") + '!</b><div class="small mute">' + L("Today", "আজ") + " " + N(done) + "/" + N(goal) + " " + L("questions", "প্রশ্ন") + " · 🔥 " + N(streak()) + " " + L("day streak", "দিনের ধারাবাহিকতা") + "</div></div></div>" +
    '<div class="qa">' +
    qaBtn("⚡", "#f59f00", L("Quick practice", "দ্রুত অনুশীলন"), "quick") +
    qaBtn("⏱", "#1a5fd0", L("Mock test", "মডেল টেস্ট"), "tabMock") +
    qaBtn("✨", "#7048e8", L("AI tutor", "AI শিক্ষক"), "tabTutor") +
    (p.exam === "JOB" ? qaBtn("📊", "#0ca678", L("Progress", "অগ্রগতি"), "tabProgress") : qaBtn("✍", "#0ca678", L("Creative (CQ)", "সৃজনশীল"), "pickCQ")) +
    (labSubjects().length ? qaBtn("🧪", "#7048e8", L("Science lab", "বিজ্ঞান ল্যাব"), "openLab") : "") +
    qaBtn("✗", "#e03131", L("Mistakes", "ভুলগুলো"), "mistakes", dueIds().length) +
    qaBtn("★", "#f08c00", L("Bookmarks", "বুকমার্ক"), "bookmarks", S.bm.length) +
    qaBtn("💬", "#1098ad", L("Tutor chats", "শিক্ষক চ্যাট"), "openChats") +
    qaBtn("⚙", "#495057", L("Settings", "সেটিংস"), "toSettings") +
    "</div>" +
    '<div class="sec link"><span>' + L("Your subjects", "তোমার বিষয়সমূহ") + '</span><button data-a="tabSubjects">' + L("Chapters ›", "অধ্যায় ›") + "</button></div>" +
    subjectGrid(mySubs(), false) +
    (qod ? '<div class="sec">' + L("Question of the day", "আজকের প্রশ্ন") + '</div><button class="card li" style="margin:0 0 12px" data-a="qod"><span class="t"><span>' + esc(sn(qod.s)) + "</span><b>" + esc(qod.q) + '</b></span><span class="pill">' + L("Answer", "উত্তর দাও") + "</span></button>" : "") +
    (weak.length ? '<div class="sec">' + L("Needs work", "দুর্বল অধ্যায়") + '</div><div class="list">' + weak.map(w => '<button class="li" data-a="practiceCh" data-s="' + w.s + '" data-c="' + w.c + '"><span class="t"><b>' + esc(SUB[w.s].ch[w.c]) + "</b><span>" + esc(sn(w.s)) + " · " + N(w.p) + "% " + L("correct", "সঠিক") + '</span></span><span class="pill r">' + L("Practice", "অনুশীলন") + "</span></button>").join("") + "</div>" : "") +
    '<div class="stat"><div><b>' + N(totalAns) + "</b><span>" + L("answered", "উত্তর দিয়েছ") + "</span></div><div><b>" + N(pct(totalOk, totalAns)) + "%</b><span>" + L("accuracy", "সঠিকতা") + "</span></div><div><b>" + N(S.stats.history.length) + "</b><span>" + L("tests taken", "টেস্ট দিয়েছ") + "</span></div></div>";
  return { title: L("Prostuti", "প্রস্তুতি"), html };
};
/* ---- Daily Dose: the server's short daily set, cached for today and tomorrow so it works offline ---- */
const bdDay = (plus) => new Date(Date.now() + 6 * 3600000 + (plus || 0) * 86400000).toISOString().slice(0, 10);
function doseCard() {
  const d = S.acct && S.dose && S.dose[bdDay()];
  if (!d || !(d.qs || []).length) return "";
  const xp = S.srv && S.srv.xp ? " · ⭐ " + N(S.srv.xp.total) + " XP" : "";
  return '<button class="card row" style="width:100%;text-align:start" data-a="dose"><span style="font-size:24px" aria-hidden="true">🔥</span><span class="grow"><b>' +
    (d.done ? L("Daily Dose done for today", "আজকের ডোজ শেষ") : L("Your Daily Dose", "আজকের ডোজ") + " · " + N(d.qs.length) + " " + L("questions", "প্রশ্ন")) +
    '</b><span class="small mute" style="display:block">' + N(streak()) + " " + L("day streak", "দিনের ধারাবাহিকতা") + xp + "</span></span>" +
    '<span class="small" style="color:var(--pri);font-weight:600">' + (d.done ? "✓" : L("Start ›", "শুরু ›")) + "</span></button>";
}
ACT.dose = () => {
  const day = bdDay(), d = S.dose && S.dose[day];
  if (!d) return;
  if (d.done) return toast(L("Done for today — come back tomorrow!", "আজকের ডোজ শেষ — কাল আবার এসো!"));
  startQuiz({ mode: "practice", title: L("Daily Dose", "আজকের ডোজ"), qs: d.qs.map(q => BYID[q.id] || q), meta: { dose: day } });
};
function doseAnswer(day, q, choice) {
  const d = S.dose && S.dose[day]; if (!d) return;
  const sv = TO_SRV[q.id] || (String(q.id)[0] === "d" ? Number(String(q.id).slice(1)) : null);
  if (sv) { d.ans = d.ans || []; if (!d.ans.some(a => a.question_id === sv)) d.ans.push({ question_id: sv, choice: choice }); }
  if ((d.ans || []).length >= d.qs.length) { d.done = true; d.unsent = true; }
}
async function syncDose() {
  const r = await api("GET", "/daily");
  if (r.status !== 200 || !r.data) return;
  S.srv = { streak: r.data.streak, xp: r.data.xp, steps: r.data.review_steps };
  S.dose = S.dose || {};
  (r.data.sets || []).forEach(set => {
    const have = S.dose[set.day] || {};
    const qs = (set.questions || []).map(x => {
      const local = FROM_SRV[x.id];
      return local && BYID[local] ? { id: local } : { id: "d" + x.id, s: x.subject, c: x.chapter - 1, q: x.q, o: x.options, a: x.answer, e: x.explanation || "", src: "server", past: x.sources };
    }).filter(q => q.id[0] !== "d" || (SUB[q.s] && Array.isArray(q.o) && q.o.length === 4));
    S.dose[set.day] = { qs, done: set.finished || !!have.done, ans: have.ans || [], unsent: !!have.unsent && !set.finished };
  });
  Object.keys(S.dose).forEach(k => { if (k < bdDay(-8)) delete S.dose[k]; });
  reindex();
}
/* ---- exam routine: the group's next paper as a countdown, kept for offline use ---- */
async function syncRoutine() {
  const r = await api("GET", "/routine");
  if (r.status === 200 && r.data) S.routine = r.data.papers || [];
}
function routineCard() {
  const next = S.acct && (S.routine || []).find(p => Date.parse(p.starts_at) > Date.now());
  if (!next) return "";
  const left = Date.parse(next.starts_at) - Date.now(), days = Math.floor(left / 86400000), hours = Math.floor(left % 86400000 / 3600000);
  const when = new Date(next.starts_at).toLocaleString(bn() ? "bn-BD" : "en-GB", { timeZone: "Asia/Dhaka", weekday: "short", day: "numeric", month: "short", hour: "numeric", minute: "2-digit" });
  return '<div class="card row"><span style="font-size:22px;min-width:44px;text-align:center"><b>' + N(days) + '</b><span class="tiny mute" style="display:block">' + L("days", "দিন") + '</span></span><span class="grow"><span class="tiny mute">' + L("Next paper", "পরবর্তী পরীক্ষা") + "</span><b style=\"display:block\">" + esc(bn() ? next.paper_name_bn : next.paper_name_en) + '</b><span class="small mute">' + esc(when) + " · " + L(days + " days " + hours + " hours left", N(days) + " দিন " + N(hours) + " ঘণ্টা বাকি") + "</span></span></div>";
}
/* ---- mastery map: the server's level for each chapter, shown on the subject page when signed in ---- */
async function syncMastery() {
  const r = await api("GET", "/mastery");
  if (r.status !== 200 || !r.data) return;
  const m = {};
  (r.data.chapters || []).forEach(c => { m[c.subject + ":" + (c.chapter - 1)] = c.level; });
  S.mast = { levels: r.data.levels || [], ch: m };
}
const LEVEL_PILL = ["", "", "a", "", ""];
function levelPill(sub, i) {
  const m = S.acct && S.mast, lv = m && m.ch[sub + ":" + i];
  if (!lv || !m.levels[lv]) return "";
  return ' <span class="pill ' + LEVEL_PILL[lv] + '">' + (lv === 4 ? "★ " : "") + esc(m.levels[lv][bn() ? 1 : 0]) + "</span>";
}
function homeServer() {
  if (!serverUrl()) return "";
  if (!S.acct) return '<button class="card row" style="width:100%;text-align:start" data-a="toAccount"><span style="font-size:22px" aria-hidden="true">🏆</span><span class="grow"><b>' + L("Join live exams", "লাইভ পরীক্ষায় অংশ নাও") + '</b><span class="small mute" style="display:block">' + L("Sign in free to sync across phones and see your rank", "ফ্রি সাইন ইন করে সব ফোনে সিঙ্ক করো ও র‍্যাঙ্ক দেখো") + '</span></span><span class="small" style="color:var(--pri);font-weight:600">›</span></button>';
  const n = S.acct.unread || 0;
  return '<div class="grid2" style="margin-bottom:12px"><button class="btn line" data-a="go" data-v="exams">🏆 ' + L("Live exams", "লাইভ পরীক্ষা") + '</button><button class="btn line" data-a="go" data-v="notices">🔔 ' + L("Notices", "নোটিশ") + (n ? ' <span class="pill r">' + N(n) + "</span>" : "") + "</button></div>";
}
function qaBtn(ic, col, t, a, badge) { return '<button data-a="' + a + '"><i style="background:' + col + '" aria-hidden="true">' + ic + "</i><span>" + t + "</span>" + (badge ? "<em>" + N(badge) + "</em>" : "") + "</button>"; }
function subjectGrid(subs, detail) {
  return '<div class="sgrid">' + subs.map(id => {
    const s = SUB[id]; if (!s) return "";
    const st = subStats(id);
    return '<button class="scard" data-a="go" data-v="subject" data-id="' + id + '">' + window.subjectArt(id, s.icon) + "<b>" + esc(sn(id)) + "</b>" +
      (detail ? "<small>" + N(s.ch.length) + " " + L("chapters", "অধ্যায়") + " · " + qn(pool(q => q.s === id).length) + "</small>" : "") +
      (st.n ? '<small>' + N(st.p) + "% " + L("correct", "সঠিক") + '</small><div class="bar"><i style="width:' + st.p + '%"></i></div>' : "") + "</button>";
  }).join("") + "</div>";
}
ACT.tabTutor = () => tab("tutor");
ACT.tabProgress = () => tab("progress");
function tileBtn(ic, t, s, a) { return '<button class="tile" data-a="' + a + '"><span class="ic">' + ic + "</span><b>" + t + "</b><span>" + s + "</span></button>"; }
function qOfDay() {
  const list = BANK.filter(q => mySubs().indexOf(q.s) >= 0); if (!list.length) return null;
  let h = 0; const k = today(); for (let i = 0; i < k.length; i++) h = (h * 31 + k.charCodeAt(i)) >>> 0;
  return list[h % list.length];
}
ACT.qod = () => startQuiz({ mode: "practice", title: L("Question of the day", "আজকের প্রশ্ন"), qs: [qOfDay()] });
ACT.quick = () => {
  const list = smartPick(pool(q => mySubs().indexOf(q.s) >= 0), 10);
  startQuiz({ mode: "practice", title: L("Quick practice", "দ্রুত অনুশীলন"), qs: list });
};
ACT.tabMock = () => tab("mock");
ACT.tabSubjects = () => tab("subjects");
ACT.mistakes = () => go("saved", { kind: "mis" });
ACT.bookmarks = () => go("saved", { kind: "bm" });

/* ---------- Subjects ---------- */
VIEWS.subjects = function () {
  const subs = mySubs();
  const html = '<p class="small mute" style="margin:0 2px 12px">' + esc(examLabel()) + " · " + N(subs.length) + " " + L("subjects", "টি বিষয়") + "</p>" + subjectGrid(subs, true);
  return { title: L("Subjects", "বিষয়সমূহ"), html };
};
VIEWS.subject = function (p) {
  const s = SUB[p.id];
  const st = subStats(p.id);
  const html =
    '<div class="card"><div class="shead">' + window.subjectArt(p.id, s.icon) + '<div class="grow"><div class="small mute">' + N(s.ch.length) + " " + L("chapters", "অধ্যায়") + " · " + L("Your accuracy", "তোমার সঠিকতা") + '</div><b style="font-size:26px">' + (st.n ? N(st.p) + "%" : "—") + '</b><div class="small mute">' + N(st.n) + " " + L("answered", "উত্তর") + "</div></div></div>" + (st.n ? '<div class="bar" style="margin-top:8px"><i style="width:' + st.p + '%"></i></div>' : "") + "</div>" +
    '<div class="grid2" style="margin-bottom:6px">' +
    '<button class="btn" data-a="practiceSub" data-s="' + p.id + '">' + L("Practice all", "সব অনুশীলন") + "</button>" +
    '<button class="btn ghost" data-a="mockSub" data-s="' + p.id + '">' + L("Subject mock", "বিষয় মডেল টেস্ট") + "</button></div>" +
    '<div class="sec">' + L("Chapters", "অধ্যায়সমূহ") + '</div><div class="list">' +
    s.ch.map((c, i) => {
      const n = pool(q => q.s === p.id && q.c === i).length, cs = subStats(p.id, i);
      return '<button class="li" data-a="chapter" data-s="' + p.id + '" data-c="' + i + '"><span class="num">' + N(i + 1) + '</span><span class="t"><b>' + esc(c) + levelPill(p.id, i) + "</b><span>" + (n ? qn(n) : L("AI questions only", "শুধু AI প্রশ্ন")) + (cs.n ? " · " + N(cs.p) + "% " + L("correct", "সঠিক") : "") + "</span></span>" + (cs.n ? '<span class="pill ' + (cs.p < 50 ? "r" : cs.p < 75 ? "a" : "") + '">' + N(cs.p) + "%</span>" : '<span class="mute">›</span>') + "</button>";
    }).join("") + "</div>";
  return { title: esc(sn(p.id)), html };
};
ACT.practiceSub = d => {
  const list = smartPick(pool(q => q.s === d.s), 20);
  if (!list.length) return toast(L("No saved questions yet — generate some with AI from a chapter.", "এখনো প্রশ্ন নেই — অধ্যায় থেকে AI দিয়ে তৈরি করো।"));
  startQuiz({ mode: "practice", title: sn(d.s), qs: list });
};
ACT.mockSub = d => go("mocksetup", { subs: d.s });
ACT.practiceCh = d => {
  const s = d.s, c = Number(d.c);
  const list = smartPick(pool(q => q.s === s && q.c === c), 15);
  if (!list.length) return aiGenerate(s, c, 10, "medium");
  startQuiz({ mode: "practice", title: SUB[s].ch[c], qs: list });
};
/* ---- concept cards: each topic's short idea and key formula, from the subject's offline pack ---- */
const chCards = (s, c) => ((PACKS[s] && PACKS[s].cards) || []).filter(k => k[0] === c);
// The chapter's one-page formula and summary sheet, a PDF the phone opens or saves.
const chSheet = (s, c) => { const x = ((PACKS[s] && PACKS[s].sheets) || []).find(k => k[0] === c); return x ? x[1] : ""; };
ACT.chSheet = d => openLink(chSheet(d.s, Number(d.c)));
// A topic's video explainer opens outside the app (YouTube or the browser), so it streams only when asked.
ACT.cardVideo = d => openLink(d.u);
function cardsHtml(list) {
  return list.map(k => '<div class="card" style="margin:0 0 10px;border-color:var(--pri)"><div class="small mute">📖 ' + L("Concept card", "ধারণা কার্ড") + '</div><b>' + esc(k[1]) + "</b>" +
    '<p style="margin:6px 0 0">' + mathHtml(bn() ? k[3] : k[2]) + "</p>" +
    '<p class="small mute" style="margin:6px 0 0">' + mathHtml(bn() ? k[2] : k[3]) + "</p>" +
    (k[4] ? '<p class="formula" style="margin:8px 0 0;text-align:center;font-weight:600">' + mathHtml(k[4].indexOf("$") < 0 ? "$$" + k[4] + "$$" : k[4]) + "</p>" : "") +
    (k[5] ? '<button class="chip" style="margin-top:8px" data-a="cardVideo" data-u="' + esc(k[5]) + '">▶ ' + L("Watch the video explainer", "ভিডিও ব্যাখ্যা দেখো") + "</button>" : "") + "</div>").join("");
}
ACT.chCards = d => {
  const s = d.s, c = Number(d.c);
  modal('<h2 style="margin:0 0 12px;font-size:19px">' + L("Revise", "রিভাইস") + ": " + esc(SUB[s].ch[c]) + "</h2>" + cardsHtml(chCards(s, c)) +
    (d.start ? '<button class="btn block" data-a="chCardsDone" data-s="' + s + '" data-c="' + c + '">' + L("Start practice", "অনুশীলন শুরু করো") + "</button>" : ""));
};
ACT.chCardsDone = d => { S.cardsSeen = S.cardsSeen || {}; S.cardsSeen[d.s + "|" + d.c] = 1; save(); closeModal(); ACT.practiceCh(d); };
ACT.chapter = d => {
  const s = d.s, c = Number(d.c), n = pool(q => q.s === s && q.c === c).length, cards = chCards(s, c).length;
  modal('<div class="small mute">' + esc(sn(s)) + '</div><h2 style="margin:2px 0 14px;font-size:19px">' + esc(SUB[s].ch[c]) + "</h2>" +
    (cards ? '<button class="btn block line" style="margin-bottom:8px" data-a="chCards" data-s="' + s + '" data-c="' + c + '">📖 ' + L("Revise concept cards", "ধারণা কার্ড রিভাইস") + " (" + N(cards) + ")</button>" : "") +
    (chSheet(s, c) ? '<button class="btn block line" style="margin-bottom:8px" data-a="chSheet" data-s="' + s + '" data-c="' + c + '">📄 ' + L("Formula sheet (PDF)", "সূত্র শিট (PDF)") + "</button>" : "") +
    (n ? '<button class="btn block" data-a="chPractice" data-s="' + s + '" data-c="' + c + '">' + L("Practice", "অনুশীলন") + " (" + qn(n) + ")</button>" : '<p class="small mute">' + L("No built-in questions for this chapter yet. Let AI make some!", "এই অধ্যায়ে এখনো প্রশ্ন নেই। AI দিয়ে তৈরি করো!") + "</p>") +
    '<div class="sec" style="margin-top:16px">✨ ' + L("Generate new MCQs with AI", "AI দিয়ে নতুন MCQ তৈরি") + "</div>" +
    '<label class="f" style="margin-top:4px">' + L("How many", "কতটি") + '</label><div class="chips" id="gN">' + [5, 10, 15, 20].map(x => '<button class="chip ' + (x === 10 ? "on" : "") + '" data-a="pickChip" data-g="gN" data-val="' + x + '">' + N(x) + "</button>").join("") + "</div>" +
    '<label class="f">' + L("Difficulty", "কাঠিন্য") + '</label><div class="chips" id="gD">' + [["easy", L("Easy", "সহজ")], ["medium", L("Board standard", "বোর্ড মান")], ["hard", L("Hard / Admission", "কঠিন / ভর্তি")]].map(x => '<button class="chip ' + (x[0] === "medium" ? "on" : "") + '" data-a="pickChip" data-g="gD" data-val="' + x[0] + '">' + x[1] + "</button>").join("") + "</div>" +
    '<button class="btn block ghost" style="margin-top:14px" data-a="chGen" data-s="' + s + '" data-c="' + c + '">' + L("Generate & start", "তৈরি করে শুরু করো") + "</button>" +
    '<div class="grid2" style="margin-top:10px"><button class="btn line" data-a="chCQ" data-s="' + s + '" data-c="' + c + '">✍ ' + L("Creative Q", "সৃজনশীল") + '</button><button class="btn line" data-a="chAsk" data-s="' + s + '" data-c="' + c + '">💬 ' + L("Ask tutor", "শিক্ষককে প্রশ্ন") + "</button></div>" +
    '<div class="sec" style="margin-top:16px">📚 ' + L("Study material (AI, save as PDF)", "পড়ার উপকরণ (AI, PDF করা যায়)") + '</div><div class="chips">' +
    '<button class="chip" data-a="chNotes" data-k="notes" data-s="' + s + '" data-c="' + c + '">📝 ' + L("Short notes", "সংক্ষিপ্ত নোট") + "</button>" +
    '<button class="chip" data-a="chNotes" data-k="formula" data-s="' + s + '" data-c="' + c + '">📐 ' + L("Formulas & key facts", "সূত্র ও মূল তথ্য") + "</button>" +
    '<button class="chip" data-a="chNotes" data-k="suggest" data-s="' + s + '" data-c="' + c + '">🎯 ' + L("Likely questions", "সাজেশন") + "</button></div>");
};
ACT.pickChip = (d, b) => { const g = $("#" + d.g); g.querySelectorAll(".chip").forEach(x => x.classList.remove("on")); b.classList.add("on"); };
const chipVal = id => { const b = $("#" + id + " .chip.on"); return b ? b.dataset.val : null; };
ACT.chPractice = d => {
  closeModal();
  // The first practice of a chapter opens with its concept cards.
  if (chCards(d.s, Number(d.c)).length && !(S.cardsSeen || {})[d.s + "|" + d.c]) return ACT.chCards({ s: d.s, c: d.c, start: 1 });
  ACT.practiceCh(d);
};
ACT.chGen = d => { const n = Number(chipVal("gN") || 10), df = chipVal("gD") || "medium"; closeModal(); aiGenerate(d.s, Number(d.c), n, df); };
ACT.chCQ = d => { closeModal(); go("cq", { s: d.s, c: Number(d.c) }); };
ACT.chAsk = d => {
  closeModal(); newChat(d.s, SUB[d.s].ch[d.c]); tab("tutor");
  setTimeout(() => { const t = $("#chatIn"); if (t) { t.value = L("Explain the key concepts of ", "এই অধ্যায়ের মূল বিষয়গুলো সহজভাবে বুঝিয়ে দাও: ") + SUB[d.s].ch[d.c]; t.focus(); } }, 50);
};
ACT.chNotes = d => {
  if (needKey()) return;
  const s = d.s, ch = SUB[s].ch[Number(d.c)], subj = SUB[s].en;
  const kinds = {
    notes: [L("Notes", "নোট"), "Write concise, exam-focused short notes for " + subj + ", chapter '" + ch + "'. Use clear headings and bullet points: key definitions, core concepts, laws/rules, important examples and common mistakes. About 400–500 words."],
    formula: [L("Formulas", "সূত্র"), "List every important formula, law, definition and key fact for " + subj + ", chapter '" + ch + "'. For each formula give the meaning of every symbol and its SI unit. Group them under headings. Short lines only."],
    suggest: [L("Suggestion", "সাজেশন"), "Give an exam suggestion for " + subj + ", chapter '" + ch + "': 10 most likely short questions (knowledge/comprehension) each with a one-line answer, then 3 likely creative-question (CQ) topics with what each part might ask."]
  };
  const k = kinds[d.k] || kinds.notes;
  closeModal(); newChat(s, ch, ch + " — " + k[0]); tab("tutor");
  sendChat(k[1], L(k[0] + ": " + ch, k[0] + ": " + ch));
};
ACT.pickCQ = () => {
  modal('<h2 style="margin:0 0 12px;font-size:19px">' + L("Creative question — pick a subject", "সৃজনশীল প্রশ্ন — বিষয় বাছাই") + '</h2><div class="list">' + mySubs().filter(x => x !== "eng" && x.indexOf("gk_") !== 0).map(id => '<button class="li" data-a="cqSub" data-s="' + id + '"><span class="t"><b>' + esc(sn(id)) + '</b></span><span class="mute">›</span></button>').join("") + "</div>");
};
ACT.cqSub = d => { closeModal(); go("subject", { id: d.s }); toast(L("Tap a chapter, then 'Creative Q'", "একটি অধ্যায়ে চাপ দাও, তারপর 'সৃজনশীল'")); };

/* ---------- AI: generate MCQs ---------- */
function needKey() {
  if (hasAI()) return false;
  modal('<h2 style="margin:0 0 6px;font-size:19px">✨ ' + L("Turn on AI (free)", "AI চালু করো (ফ্রি)") + '</h2><p class="small mute" style="margin:0 0 10px">' + L("AI features use free AI services (Groq and Google Gemini). You need a free key once:", "AI ফিচার ফ্রি AI সার্ভিস (Groq ও Google Gemini) ব্যবহার করে। একবার একটি ফ্রি কী লাগবে:") + "</p>" + keySteps() +
    '<button class="btn block" style="margin-top:12px" data-a="toSettings">' + L("Add my key", "কী যোগ করো") + "</button>");
  return true;
}
function keySteps() {
  return '<p class="small" style="margin:0 0 6px"><b>' + L("Recommended: Groq (fast, free)", "প্রস্তাবিত: Groq (দ্রুত, ফ্রি)") + "</b></p>" +
    '<ol class="small" style="padding-inline-start:20px;margin:0 0 8px">' +
    "<li>" + L("Open", "খোলো") + ' <a href="https://console.groq.com/keys" target="_blank" rel="noopener">console.groq.com/keys</a> ' + L("and sign in with Google", "এবং Google দিয়ে সাইন ইন করো") + "</li>" +
    "<li>" + L("Tap “Create API Key” and copy it", "“Create API Key” চাপো এবং কপি করো") + "</li>" +
    "<li>" + L("Paste it in Settings → Groq key", "সেটিংস → Groq কী-তে পেস্ট করো") + "</li></ol>" +
    '<p class="tiny mute" style="margin:0">' + L("Optional backup: a Google Gemini key from", "ঐচ্ছিক ব্যাকআপ: Google Gemini কী —") + ' <a href="https://aistudio.google.com/apikey" target="_blank" rel="noopener">aistudio.google.com/apikey</a></p>';
}
ACT.toSettings = () => { closeModal(); go("settings"); };
function aiErr(e) {
  const m = String(e && e.message || e);
  if (m === "NOKEY") return L("Add a free AI key (Groq or Gemini) in Settings.", "সেটিংসে একটি ফ্রি AI কী (Groq বা Gemini) দাও।");
  if (m === "BADKEY_GROQ") return L("Your Groq key is not valid. Check it in Settings.", "Groq কী সঠিক নয়। সেটিংসে দেখো।");
  if (m === "BADKEY") return L("Your Gemini key is not valid. Check it in Settings.", "Gemini কী সঠিক নয়। সেটিংসে দেখো।");
  if (m === "BUSY") return L("The free AI is very busy right now. Please try again in a minute." + (groqKey() ? "" : " Tip: add a free Groq key in Settings — it is faster and more reliable."), "ফ্রি AI এখন খুব ব্যস্ত। এক মিনিট পর আবার চেষ্টা করো।" + (groqKey() ? "" : " পরামর্শ: সেটিংসে একটি ফ্রি Groq কী দাও — এটি দ্রুত ও বেশি নির্ভরযোগ্য।"));
  if (m === "RATE") return L("Free AI limit reached for now. Try again in a minute (or tomorrow)." + (groqKey() && apiKey() ? "" : " Adding a second free key (Groq or Gemini) in Settings helps."), "এখনকার ফ্রি সীমা শেষ। এক মিনিট পর (বা কাল) আবার চেষ্টা করো।" + (groqKey() && apiKey() ? "" : " সেটিংসে দ্বিতীয় একটি ফ্রি কী (Groq বা Gemini) দিলে সুবিধা হবে।"));
  if ((m === "NETWORK" || /fetch|network/i.test(m)) && !AI.isNative() && navigator.onLine) return L("AI can't connect from this web preview — it works in the Android app.", "এই ওয়েব প্রিভিউ থেকে AI সংযোগ হয় না — অ্যান্ড্রয়েড অ্যাপে কাজ করবে।");
  if (m === "NETWORK" || /fetch|network|timeout/i.test(m)) return L("No internet connection. Built-in questions still work offline.", "ইন্টারনেট সংযোগ নেই। বিল্ট-ইন প্রশ্ন অফলাইনে চলবে।");
  return L("AI error: ", "AI সমস্যা: ") + m;
}
function busy(msg) { modal('<div class="row" style="padding:8px 0"><span class="spin"></span><b id="busyMsg">' + esc(msg) + '</b></div><p class="small mute" style="margin:8px 0 0">' + L("This usually takes 5–20 seconds.", "সাধারণত ৫–২০ সেকেন্ড লাগে।") + "</p>"); }
function sysPrompt(sid) {
  const p = P(), lang = contentLang(sid);
  const job = p.exam === "JOB", lvl = job ? "Bangladesh government job recruitment exam (" + ((tgtOf(p) || {}).en || "BCS") + ")" : p.exam === "ADM" ? "university admission test (" + ((tgtOf(p) || {}).en || "") + ")" : p.exam + " (" + ((C.GROUPS[p.group] || {}).en || "") + " group)";
  return "You are an expert " + (job ? "job-exam coach and question setter for Bangladesh recruitment exams (BPSC/BCS, bank, primary teacher, NTRCA), following the official syllabus" : "teacher and question setter for the Bangladesh NCTB curriculum") + ", preparing a candidate for the " + lvl + " exam. " +
    "Write accurate, exam-standard content exactly like " + (job ? "real BCS preliminary and government job exam" : "Bangladesh education board" + (p.exam === "ADM" ? " and university admission" : "")) + " questions. " +
    "Write everything in " + (lang === "bn" ? "Bangla (standard Bangla script, NCTB Bangla-version terminology)" : "English (NCTB English-version terminology)") + ". " +
    "Use Unicode symbols for math and chemistry (x², √, π, H₂O, →), never LaTeX. Double-check every fact and calculation before answering.";
}
const mcqList = out => (Array.isArray(out) ? out : (Object.values(out || {}).find(Array.isArray) || []));
const mcqOK = out => mcqList(out).some(x => x && x.q && Array.isArray(x.options) && x.options.length === 4);
/* Accurate AI MCQs: 1) strict writing rules  2) the written answer must exactly match one option
   3) a second AI model solves every question independently; only questions it agrees on are kept. */
const MCQ_SCHEMA2 = { type: "ARRAY", items: { type: "OBJECT", properties: { subject: { type: "STRING" }, chapter: { type: "INTEGER" }, q: { type: "STRING" }, options: { type: "ARRAY", items: { type: "STRING" } }, answer: { type: "INTEGER" }, answer_text: { type: "STRING" }, explanation: { type: "STRING" } }, required: ["q", "options", "answer", "answer_text", "explanation"] } };
const MCQ_RULES = " Rules for EVERY question: (1) every fact must match the NCTB textbook for this level exactly — if unsure about a fact, write a different question; " +
  "(2) exactly ONE option is correct, and that correct answer MUST be one of the 4 options; (3) the other 3 options are plausible but definitely wrong; " +
  "(4) never use 'all of the above', 'none of the above' or 'both'; (5) no ambiguous, trick or opinion questions; (6) answer_text = the correct option copied exactly; " +
  "(7) before writing each question, solve it yourself and confirm the marked option is right and the others are wrong; " +
  "(8) never use LaTeX or backslashes — write math directly with Unicode: A⃗, î, ĵ, k̂, ×, ·, θ, √, ², π, →.";
const sig = x => x.options.map(normT).sort().join("|") + "#" + normT(x.options[x.answer]) + "#" + (String(x.q).match(/[0-9০-৯]+/g) || []).join(",");
const normT = t => String(t == null ? "" : t).replace(/\s+/g, " ").replace(/[।.,;:!?'"“”‘’()\[\]{}]/g, "").trim().toLowerCase();
function consistent(x) {
  if (!x || !x.q || !Array.isArray(x.options) || x.options.length !== 4) return null;
  const opts = x.options.map(o => String(o).replace(/^\s*[(]?[A-Da-dকখগঘ][).:]\s+/, "").trim());
  if (opts.some(o => !o) || new Set(opts.map(normT)).size !== 4) return null;           // empty or duplicate options
  if (opts.some(o => /(all|none) of (the )?above|উপরের সবগুলো|কোনোটিই নয়|উভয়/i.test(o))) return null;
  let a = Number(x.answer);
  const at = normT(x.answer_text);
  if (at) { const k = opts.map(normT).indexOf(at); if (k < 0) return null; a = k; }       // the written answer must be one of the options
  if (!(a >= 0 && a <= 3)) return null;
  return Object.assign({}, x, { options: opts, answer: a });
}
function styleExamples(subs) {
  const ex = shuffle(BANK.filter(q => subs.indexOf(q.s) >= 0)).slice(0, 2);
  return ex.length ? " Style examples only (do not copy them): " + ex.map(q => JSON.stringify({ q: q.q, options: q.o, answer: q.a, answer_text: q.o[q.a] })).join(" ") : "";
}
window.__aiStats = { written: 0, consistent: 0, kept: 0, unchecked: 0, similar: 0 };
/* ---------- Variety: topic map per chapter + question styles + memory of earlier questions ---------- */
const STYLES = [
  "direct fact or definition",
  "numerical calculation with new numbers you choose (if the topic has no calculation, use an application question)",
  "application to a real-life or lab situation",
  "multi-statement board format: write three statements i, ii, iii in the question and ask which are correct; options like 'i ও ii', 'i ও iii', 'ii ও iii', 'i, ii ও iii' (or 'i and ii' etc. in English)",
  "cause and effect / why something happens",
  "comparison or difference between two ideas",
  "formula, unit, symbol or law",
  "identify the correct (or incorrect) statement about the topic",
  "interpreting a short described graph, table or experiment",
  "example or exception"
];
const simText = t => normT(String(t == null ? "" : t).normalize("NFKD").replace(/[\u0300-\u036f]/g, "")).replace(/[+\-*/=<>^_|×÷·→]/g, " ").replace(/\s+/g, " ").trim();
const words = t => new Set(simText(t).split(" ").filter(w => w.length > 1 || /[0-9০-৯]/.test(w)));
const grams = t => { const x = simText(t).replace(/ /g, ""), g = new Set(); for (let i = 0; i + 3 <= x.length; i++) g.add(x.slice(i, i + 3)); return g; };
const jac = (A, B) => { if (!A.size || !B.size) return 0; let n = 0; A.forEach(w => { if (B.has(w)) n++; }); return n / (A.size + B.size - n); };
function similar(a, b) { return Math.max(jac(words(a), words(b)), jac(grams(a), grams(b))); }
const tooSimilar = (q, list) => list.some(o => similar(q, o) >= 0.6);
async function chapterTopics(s, c) {
  const k = s + "|" + c;
  if (Array.isArray(S.topics[k]) && S.topics[k].length >= 8) return S.topics[k];
  try {
    const out = await AI.generate({
      ...aiKeys(), reasoning: "low", json: true, temperature: 0.3, timeout: 30000,
      schema: { type: "ARRAY", items: { type: "STRING" } }, validate: o => mcqList(o).length >= 8,
      system: sysPrompt(s),
      prompt: "List 25 to 35 distinct subtopics, concepts, laws, formulas, definitions, processes, examples and calculation types that the NCTB textbook covers in " + SUB[s].en + ", chapter '" + SUB[s].ch[c] + "'. Go through the whole chapter from start to end. Short phrases only (max 8 words each), no numbering."
    });
    const seen = new Set();
    const arr = mcqList(out).map(t => String(t).replace(/^\s*[0-9০-৯]+[.)]\s*/, "").trim()).filter(t => t && t.length < 90 && !seen.has(normT(t)) && seen.add(normT(t)));
    if (arr.length >= 8) { S.topics[k] = arr.slice(0, 40); save(); return S.topics[k]; }
  } catch (e) {}
  return [];
}
function pickTopics(s, c, n) { // least-used topics first, random among equals
  const k = s + "|" + c, list = S.topics[k] || [];
  if (!list.length) return [];
  const used = i => S.topicUse[k + "|" + i] || 0;
  const order = shuffle(list.map((t, i) => i)).sort((a, b) => used(a) - used(b));
  const out = [];
  for (let j = 0; j < n; j++) { const i = order[j % order.length]; out.push(list[i]); S.topicUse[k + "|" + i] = used(i) + 1; }
  return out;
}
function planLines(plan) { // plan: [{topic, style, label}]
  return plan.map((p, i) => "Q" + (i + 1) + ": " + (p.label ? p.label + " — " : "") + (p.topic ? "topic: " + p.topic + "; " : "") + "style: " + p.style).join("\n");
}
function memoryOf(subs, chFilter, max) { // earlier questions the AI must not repeat
  const old = BANK.concat(S.ai).filter(q => subs.indexOf(q.s) >= 0 && (!chFilter || chFilter(q)));
  return shuffle(old).slice(0, max).map(q => "“" + String(q.q).replace(/\s+/g, " ").slice(0, 70) + "”");
}
async function examine(items, subjOf) {
  if (!items.length) return [];
  const list = items.map((x, i) => ({ i, subject: (SUB[subjOf(x)] || {}).en || "", q: x.q, options: x.options }));
  const call = () => AI.generate({
    ...aiKeys(), groqStart: 0, reasoning: "medium", json: true, temperature: 0, timeout: 45000,
    schema: { type: "ARRAY", items: { type: "OBJECT", properties: { i: { type: "INTEGER" }, correct: { type: "INTEGER" }, subject_ok: { type: "BOOLEAN" } }, required: ["i", "correct", "subject_ok"] } },
    validate: o => mcqList(o).length > 0,
    system: "You are a strict Bangladesh education-board examiner and subject expert (NCTB curriculum). Students will learn from these answer keys, so a wrong key harms them: work carefully and be honest.",
    prompt: "Solve each MCQ below yourself, without assuming any answer is given. For each item return: i (same number), correct (0-based index of the ONE correct option; use -1 if no option is correct, more than one option could be argued correct, the question is factually wrong, or its wording is unclear, awkward or not standard NCTB textbook language), subject_ok (true only if the question belongs to the given subject).\n" + JSON.stringify(list)
  });
  let out = null;
  try { out = await call(); } catch (e) { await new Promise(r => setTimeout(r, 4000)); try { out = await call(); } catch (e2) { out = null; } }
  if (!out) { window.__aiStats.unchecked += items.length; return items.map(x => Object.assign({}, x, { uv: true })); } // checker unavailable: keep, marked unchecked
  const v = {}; mcqList(out).forEach(r => { if (r && r.i != null) v[Number(r.i)] = r; });
  return items.filter((x, i) => v[i] && Number(v[i].correct) === Number(x.answer) && v[i].subject_ok !== false);
}
async function aiGenerate(s, c, n, diff) {
  if (needKey()) return;
  busy(L("Making " + n + " new checked questions…", N(n) + "টি নতুন যাচাই করা প্রশ্ন তৈরি হচ্ছে…"));
  const prog = t => { const b = $("#busyMsg"); if (b) b.textContent = t; };
  const dmap = { easy: "easy, knowledge-level", medium: "board-exam standard (mix of knowledge, comprehension and application)", hard: "hard, admission-test standard with tricky but fair distractors" };
  prog(L("Mapping the chapter's topics…", "অধ্যায়ের টপিক সাজানো হচ্ছে…"));
  await chapterTopics(s, c);
  const existing = BANK.concat(S.ai).filter(q => q.s === s && q.c === c).map(q => q.q);
  const ask = (k, avoid, attempt) => {
    const topics = pickTopics(s, c, k);
    const plan = Array.from({ length: k }, (_, i) => ({ topic: topics[i] || "", style: STYLES[(i + attempt * 3 + Math.floor(Math.random() * STYLES.length)) % STYLES.length] }));
    const mem = memoryOf([s], q => q.c === c, 30).concat(avoid.slice(-15).map(x => "“" + String(x.q).slice(0, 70) + "”"));
    return AI.generate({
      ...aiKeys(), groqStart: attempt, reasoning: "medium", system: sysPrompt(s), json: true, schema: MCQ_SCHEMA2, temperature: 0.85, timeout: 70000, validate: mcqOK,
      prompt: "Create exactly " + k + " NEW " + dmap[diff] + " multiple-choice questions (the list must contain " + k + " items) for the subject '" + SUB[s].en + "', chapter '" + SUB[s].ch[c] + "' only. " +
        "Follow this plan exactly, one question per line — each on its own topic and in its own style:\n" + planLines(plan) + "\n" + MCQ_RULES +
        " Each item: q, options (exactly 4, no letter prefixes), answer (0-based index of the correct option), answer_text, explanation (1–3 sentences stating the fact that makes it correct). Vary the position of the correct answer." +
        (mem.length ? " The student has ALREADY seen these questions — do NOT repeat them or ask the same thing in other words: " + mem.join("; ") : "") +
        " Variation code: " + Math.random().toString(36).slice(2, 8) + "."
    }).then(out => { const raw = mcqList(out); window.__aiStats.written += raw.length; const ok = raw.map(consistent).filter(Boolean); window.__aiStats.consistent += ok.length; return ok; });
  };
  try {
    let arr = [], lastErr = null, rate = 0.75;
    for (let round = 0; round < 5 && arr.length < n; round++) {
      const need = n - arr.length, sizes = [];
      for (let left = Math.min(30, Math.ceil(need / Math.max(rate, 0.3)) + 1); left > 0; left -= 10) sizes.push(Math.min(10, left));
      prog(L("Writing questions… (" + arr.length + "/" + n + " checked)", "প্রশ্ন লেখা হচ্ছে… (" + N(arr.length) + "/" + N(n) + " যাচাই হয়েছে)"));
      const got = await Promise.all(sizes.map((k, j) => ask(k, arr, round * 2 + j).catch(e => { lastErr = e; return []; })));
      const seen = new Set(arr.map(x => normT(x.q)).concat(arr.map(sig)));
      const fresh = [].concat(...got).filter(x => {
        const a = normT(x.q), b = sig(x);
        if (seen.has(a) || seen.has(b)) return false;
        if (tooSimilar(x.q, existing) || tooSimilar(x.q, arr.map(y => y.q))) { window.__aiStats.similar++; return false; }
        seen.add(a); seen.add(b); return true;
      });
      prog(L("Checking answers with a second AI… (" + arr.length + "/" + n + ")", "দ্বিতীয় AI দিয়ে উত্তর যাচাই হচ্ছে… (" + N(arr.length) + "/" + N(n) + ")"));
      const good = await examine(fresh, () => s);
      window.__aiStats.kept += good.length;
      const asked = sizes.reduce((a, b) => a + b, 0); if (asked) rate = Math.max(0.2, good.length / asked);
      good.forEach(x => { if (arr.length < n && !tooSimilar(x.q, arr.map(y => y.q))) arr.push(x); });
      if (lastErr && !arr.length && !fresh.length) throw lastErr;
      if (lastErr && /NETWORK|BADKEY/.test(String(lastErr.message))) break;
    }
    save();
    if (!arr.length) throw new Error(L("AI could not write new questions that passed the checks. Please try again.", "AI এমন নতুন প্রশ্ন দিতে পারেনি যা যাচাইয়ে পাস করে। আবার চেষ্টা করো।"));
    const stamp = Date.now().toString(36);
    const qs = arr.map((x, i) => ({ id: "a" + stamp + i, s, c, q: delatex(x.q), o: x.options.map(o => delatex(o)), a: Number(x.answer), e: delatex(x.explanation || ""), src: "ai", d: diff, uv: !!x.uv }));
    S.ai = qs.concat(S.ai).slice(0, 3000); reindex(); save();
    closeModal();
    if (qs.length < n) toast(L(qs.length + " of " + n + " new questions passed the checks.", N(n) + "টির মধ্যে " + N(qs.length) + "টি নতুন প্রশ্ন যাচাইয়ে পাস করেছে।"));
    startQuiz({ mode: "practice", title: "✨ " + SUB[s].ch[c], qs });
  } catch (e) { closeModal(); toast(aiErr(e)); }
}

/* ---------- Quiz engine ---------- */
function startQuiz(o) {
  const qs = (o.qs || []).filter(Boolean);
  if (!qs.length) return toast(L("No questions available.", "কোনো প্রশ্ন পাওয়া যায়নি।"));
  quiz = {
    mode: o.mode, title: o.title, i: 0, done: false,
    items: qs.map(q => ({ id: q.id, perm: shuffle([0, 1, 2, 3]) })),
    ans: {}, shown: {}, ai: {},
    limit: o.limit || 0, neg: o.neg || 0, start: Date.now(), meta: o.meta || {}
  };
  stopTimer();
  go("quiz", {});
  if (quiz.limit) timerId = setInterval(tick, 1000);
}
function stopTimer() { if (timerId) { clearInterval(timerId); timerId = null; } }
function remaining() { return Math.max(0, quiz.limit - Math.floor((Date.now() - quiz.start) / 1000)); }
const mmss = s => N(String(Math.floor(s / 60)).padStart(2, "0") + ":" + String(s % 60).padStart(2, "0"));
function tick() {
  if (!quiz || quiz.done) return stopTimer();
  const r = remaining(), el = $("#timer");
  if (el) { el.textContent = "⏱ " + mmss(r); el.classList.toggle("low", r < 60); }
  if (r <= 0) { stopTimer(); toast(L("Time's up! Submitting…", "সময় শেষ! জমা দেওয়া হচ্ছে…")); finishQuiz(); }
}
VIEWS.quiz = function () {
  if (!quiz) return VIEWS.home();
  const it = quiz.items[quiz.i], q = BYID[it.id];
  const practice = quiz.mode === "practice";
  const chosen = quiz.ans[quiz.i];
  const reveal = practice ? quiz.shown[quiz.i] : false;
  const isBm = S.bm.indexOf(q.id) >= 0;
  const answered = Object.keys(quiz.ans).length;
  let html = '<div class="qhead"><span class="pill">' + N(quiz.i + 1) + " / " + N(quiz.items.length) + "</span>" +
    '<span class="small mute grow" style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + esc(sn(q.s)) + " · " + esc(SUB[q.s].ch[q.c] || "") + "</span>" +
    (quiz.limit ? '<span class="timer" id="timer">⏱ ' + mmss(remaining()) + "</span>" : "") + "</div>";
  if (quiz.items.length > 1) {
    html += '<div class="qnav" id="qnav">' + quiz.items.map((x, k) => {
      let cls = "";
      if (practice && quiz.shown[k]) cls = BYID[x.id].a === x.perm[quiz.ans[k]] ? "okk" : "nok";
      else if (quiz.ans[k] != null) cls = "d";
      return '<button class="' + cls + (k === quiz.i ? " c" : "") + '" data-a="qJump" data-k="' + k + '" aria-label="Question ' + (k + 1) + '">' + N(k + 1) + "</button>";
    }).join("") + "</div>";
  }
  if (q.src === "ai") html += '<div class="tiny mute" style="margin-bottom:-6px">✨ ' + (q.uv ? L("AI question", "AI প্রশ্ন") : L("AI question · answer checked by a second AI", "AI প্রশ্ন · উত্তর দ্বিতীয় AI দিয়ে যাচাই করা")) + "</div>";
  if (practice || reveal) html += examBadges(q.past); // a running mock test does not say, since its answers could be looked up
  html += '<div class="qtext">' + mathHtml(q.q) + "</div>";
  it.perm.forEach((oi, k) => {
    let cls = "";
    if (reveal) { if (oi === q.a) cls = "ok"; else if (k === chosen) cls = "no"; }
    else if (k === chosen) cls = "sel";
    html += '<button class="opt ' + cls + '" data-a="qPick" data-k="' + k + '" ' + (reveal ? "disabled" : "") + '><span class="b">' + letter(k, q) + "</span><span>" + mathHtml(q.o[oi]) + "</span></button>";
  });
  if (reveal) {
    const ok = q.a === it.perm[chosen];
    html += '<div class="explain"><b>' + (ok ? "✓ " + L("Correct!", "সঠিক!") : "✗ " + L("Correct answer: ", "সঠিক উত্তর: ") + letter(it.perm.indexOf(q.a), q)) + "</b>" + mathHtml(q.e) + "</div>";
    if (quiz.ai[quiz.i]) html += '<div class="card small" style="white-space:pre-wrap">' + (quiz.ai[quiz.i] === 1 ? '<span class="spin"></span>' : md(quiz.ai[quiz.i])) + "</div>";
    else html += '<button class="btn line block" style="margin-bottom:6px" data-a="qExplain">✨ ' + L("Explain in detail with AI", "AI দিয়ে বিস্তারিত ব্যাখ্যা") + "</button>";
  }
  const last = quiz.i === quiz.items.length - 1;
  html += '<div class="footbar">' +
    '<button class="btn line" data-a="qBm" aria-label="Bookmark" style="min-width:52px">' + (isBm ? "★" : "☆") + "</button>" +
    '<button class="btn line" data-a="qReport" aria-label="Report wrong question" title="Report wrong question" style="min-width:52px">⚑</button>' +
    (quiz.i > 0 ? '<button class="btn line" data-a="qMove" data-d="-1">‹</button>' : "") +
    (practice
      ? (last && reveal ? '<button class="btn grow" data-a="qFinish">' + L("Finish", "শেষ করো") + "</button>" : '<button class="btn grow" data-a="qMove" data-d="1" ' + (reveal ? "" : "disabled") + ">" + L("Next", "পরবর্তী") + " ›</button>")
      : (last ? '<button class="btn grow red" data-a="qSubmit">' + L("Submit", "জমা দাও") + " (" + N(answered) + "/" + N(quiz.items.length) + ")</button>" : '<button class="btn grow" data-a="qMove" data-d="1">' + L("Next", "পরবর্তী") + " ›</button>")) +
    "</div>";
  if (!practice && !last) html += '<button class="btn line block" data-a="qSubmit" style="margin-top:4px">' + L("Submit now", "এখনই জমা দাও") + "</button>";
  return {
    title: esc(quiz.title), nav: false, html,
    after: () => { const n = $("#qnav .c"); if (n) n.scrollIntoView({ block: "nearest", inline: "center" }); }
  };
};
ACT.qPick = d => {
  const k = Number(d.k);
  if (quiz.mode === "practice") {
    if (quiz.shown[quiz.i]) return;
    quiz.ans[quiz.i] = k; quiz.shown[quiz.i] = true;
    const it = quiz.items[quiz.i], q = BYID[it.id];
    record(q, q.a === it.perm[k], it.perm[k]);
    if (quiz.meta && quiz.meta.dose) doseAnswer(quiz.meta.dose, q, it.perm[k]);
    save();
  } else {
    quiz.ans[quiz.i] = quiz.ans[quiz.i] === k ? undefined : k;
    if (quiz.ans[quiz.i] === undefined) delete quiz.ans[quiz.i];
  }
  render();
};
ACT.qMove = d => { quiz.i = Math.max(0, Math.min(quiz.items.length - 1, quiz.i + Number(d.d))); render(); window.scrollTo(0, 0); };
ACT.qJump = d => { quiz.i = Number(d.k); render(); window.scrollTo(0, 0); };
ACT.qBm = () => {
  const id = quiz.items[quiz.i].id, k = S.bm.indexOf(id);
  if (k >= 0) S.bm.splice(k, 1); else S.bm.unshift(id);
  if (S.acct && TO_SRV[id]) S.outbox.bm[TO_SRV[id]] = k >= 0 ? "x" : "+";
  save(); render(); toast(k >= 0 ? L("Removed from bookmarks", "বুকমার্ক থেকে সরানো হয়েছে") : L("Bookmarked ★", "বুকমার্ক করা হয়েছে ★"));
};
ACT.qReport = () => {
  const it = quiz.items[quiz.i], q = BYID[it.id];
  ask(L("Report this question as wrong?", "প্রশ্নটি ভুল হিসেবে রিপোর্ট করবে?"), L("It will be removed from your practice and mock tests.", "এটি তোমার অনুশীলন ও মডেল টেস্ট থেকে সরিয়ে দেওয়া হবে।"), L("Report", "রিপোর্ট"), () => {
    if (S.reported.indexOf(q.id) < 0) S.reported.unshift(q.id);
    if (TO_SRV[q.id]) api("POST", "/reports", { question_id: TO_SRV[q.id], reason: "wrong_answer", note: "Reported from the app" });
    S.bm = S.bm.filter(i => i !== q.id); S.mis = S.mis.filter(i => i !== q.id);
    save(); toast(L("Thanks — question removed", "ধন্যবাদ — প্রশ্নটি সরানো হয়েছে"));
    if (quiz.items.length > 1) { quiz.items.splice(quiz.i, 1); const old = quiz.ans, oldS = quiz.shown; quiz.ans = {}; quiz.shown = {};
      Object.keys(old).forEach(k => { k = Number(k); if (k !== quiz.i) quiz.ans[k > quiz.i ? k - 1 : k] = old[k]; });
      Object.keys(oldS).forEach(k => { k = Number(k); if (k !== quiz.i) quiz.shown[k > quiz.i ? k - 1 : k] = oldS[k]; });
      quiz.i = Math.min(quiz.i, quiz.items.length - 1); render(); }
    else { quiz.done = true; stopTimer(); back(); }
  }, true);
};
ACT.qExplain = async () => {
  if (needKey()) return;
  const i = quiz.i, it = quiz.items[i], q = BYID[it.id];
  quiz.ai[i] = 1; render();
  try {
    const opts = it.perm.map((oi, k) => letter(k, q) + ") " + q.o[oi]).join("\n");
    const mine = quiz.ans[i] != null ? letter(quiz.ans[i], q) : "-";
    const t = await AI.generate({
      ...aiKeys(), system: sysPrompt(q.s), temperature: 0.4,
      prompt: "Question: " + q.q + "\n" + opts + "\nCorrect answer: " + letter(it.perm.indexOf(q.a), q) + "\nStudent chose: " + mine +
        "\nExplain step by step why the correct answer is right" + (mine !== letter(it.perm.indexOf(q.a), q) ? " and why the student's choice is wrong" : "") +
        ". Add one quick memory tip. Keep it under 150 words, plain text, short lines."
    });
    quiz.ai[i] = t;
  } catch (e) { delete quiz.ai[i]; toast(aiErr(e)); }
  if (stack[stack.length - 1].v === "quiz" && quiz && quiz.i === i) render();
};
ACT.qFinish = () => finishQuiz();
ACT.qSubmit = () => {
  const left = quiz.items.length - Object.keys(quiz.ans).length;
  ask(L("Submit test?", "টেস্ট জমা দেবে?"), left ? L(left + " question(s) unanswered.", N(left) + "টি প্রশ্নের উত্তর দেওয়া হয়নি।") : L("All questions answered.", "সব প্রশ্নের উত্তর দেওয়া হয়েছে।"), L("Submit", "জমা দাও"), finishQuiz);
};
function confirmLeave() {
  ask(L("Leave this test?", "টেস্ট ছেড়ে যাবে?"), quiz.mode === "mock" ? L("Your answers will be lost.", "তোমার উত্তরগুলো হারিয়ে যাবে।") : L("Your progress so far is saved.", "এ পর্যন্ত অগ্রগতি সংরক্ষিত।"), L("Leave", "ছেড়ে যাও"), () => {
    if (quiz.mode === "practice" && Object.keys(quiz.shown).length) { finishQuiz(); return; }
    quiz.done = true; stopTimer(); back();
  }, true);
}
function finishQuiz() {
  stopTimer();
  if (!quiz || quiz.done) return;
  quiz.done = true;
  let c = 0, w = 0, sk = 0; const subs = {};
  quiz.items.forEach((it, k) => {
    const q = BYID[it.id], ch = quiz.ans[k];
    subs[q.s] = subs[q.s] || [0, 0]; subs[q.s][1]++;
    if (ch == null) { sk++; return; }
    const ok = q.a === it.perm[ch];
    if (ok) { c++; subs[q.s][0]++; } else w++;
    if (quiz.mode === "mock") record(q, ok, it.perm[ch]);
  });
  const score = Math.max(0, c - w * quiz.neg);
  const res = { t: Date.now(), mode: quiz.mode, title: quiz.title, n: quiz.items.length, c, w, sk, neg: quiz.neg, score: Math.round(score * 100) / 100, dur: Math.round((Date.now() - quiz.start) / 1000), subs, items: quiz.items.map((it, k) => [it.id, it.perm, quiz.ans[k] == null ? -1 : quiz.ans[k]]) };
  if (quiz.mode === "mock" || quiz.items.length >= 5) { S.stats.history.unshift(res); S.stats.history = S.stats.history.slice(0, 40); }
  save();
  stack = stack.filter(x => x.v !== "quiz");
  go("result", { res });
}

/* ---------- Result & review ---------- */
VIEWS.result = function (p) {
  const r = p.res, acc = pct(r.c, r.c + r.w);
  const msg = acc >= 80 ? L("Excellent! A+ form 🎉", "অসাধারণ! A+ প্রস্তুতি 🎉") : acc >= 60 ? L("Good work — keep going 💪", "ভালো হয়েছে — চালিয়ে যাও 💪") : L("Keep practising — review your mistakes 📘", "আরও অনুশীলন দরকার — ভুলগুলো দেখে নাও 📘");
  const html = '<div class="card" style="text-align:center"><div class="small mute">' + esc(r.title) + '</div><div class="score" style="margin:10px 0 4px">' + N(r.score) + '<span style="font-size:24px;color:var(--mute)">/' + N(r.n) + "</span></div><b>" + msg + "</b>" +
    '<div class="stat" style="margin:16px 0 0"><div><b style="color:var(--ok)">' + N(r.c) + "</b><span>" + L("correct", "সঠিক") + '</span></div><div><b style="color:var(--red)">' + N(r.w) + "</b><span>" + L("wrong", "ভুল") + "</span></div><div><b>" + N(r.sk) + "</b><span>" + L("skipped", "বাদ") + "</span></div></div>" +
    '<p class="small mute" style="margin:12px 0 0">' + L("Accuracy", "সঠিকতা") + " " + N(acc) + "% · " + L("Time", "সময়") + " " + mmss(r.dur) + (r.neg ? " · " + L("Negative", "নেগেটিভ") + " −" + N(r.neg) + "/" + L("wrong", "ভুল") : "") + "</p></div>" +
    (Object.keys(r.subs).length > 1 ? '<div class="sec">' + L("By subject", "বিষয়ভিত্তিক") + '</div><div class="card">' + Object.entries(r.subs).map(([s, v]) => '<div style="margin-bottom:10px"><div class="row small"><span class="grow">' + esc(sn(s)) + "</span><b>" + N(v[0]) + "/" + N(v[1]) + '</b></div><div class="bar ' + (pct(v[0], v[1]) < 50 ? "r" : "") + '"><i style="width:' + pct(v[0], v[1]) + '%"></i></div></div>').join("") + "</div>" : "") +
    '<div class="grid2"><button class="btn ghost" data-a="review">' + L("Review answers", "উত্তর দেখো") + '</button><button class="btn" data-a="tab" data-v="home">' + L("Done", "শেষ") + "</button></div>" +
    (r.w ? '<button class="btn line block" style="margin-top:10px" data-a="retryWrong">' + L("Retry wrong ones", "ভুলগুলো আবার") + " (" + N(r.w) + ")</button>" : "");
  return { title: L("Result", "ফলাফল"), html, nav: false };
};
ACT.review = () => { const r = stack[stack.length - 1].p.res; go("review", { res: r }); };
ACT.retryWrong = () => {
  const r = stack[stack.length - 1].p.res;
  const qs = r.items.filter(x => x[2] >= 0 && BYID[x[0]] && BYID[x[0]].a !== x[1][x[2]]).map(x => BYID[x[0]]);
  startQuiz({ mode: "practice", title: L("Retry mistakes", "ভুলগুলো আবার"), qs });
};
VIEWS.review = function (p) {
  const r = p.res;
  const html = r.items.map((x, k) => {
    const q = BYID[x[0]]; if (!q) return "";
    const ch = x[2], ok = ch >= 0 && q.a === x[1][ch];
    return '<div class="card"><div class="row small" style="margin-bottom:6px"><span class="pill ' + (ch < 0 ? "a" : ok ? "" : "r") + '">' + N(k + 1) + " · " + (ch < 0 ? L("Skipped", "বাদ") : ok ? L("Correct", "সঠিক") : L("Wrong", "ভুল")) + '</span><span class="mute grow" style="text-align:end">' + esc(sn(q.s)) + "</span></div>" + examBadges(q.past) + '<b style="display:block;margin-bottom:8px;white-space:pre-wrap">' + mathHtml(q.q) + "</b>" +
      x[1].map((oi, j) => '<div class="small" style="padding:4px 0;' + (oi === q.a ? "color:var(--ok);font-weight:700" : j === ch ? "color:var(--red);text-decoration:line-through" : "") + '">' + letter(j, q) + ") " + mathHtml(q.o[oi]) + "</div>").join("") +
      '<div class="explain small" style="margin-bottom:0">' + mathHtml(q.e) + "</div></div>";
  }).join("");
  return { title: L("Review", "পর্যালোচনা"), html: '<button class="btn line block" style="margin-bottom:12px" data-a="reviewPdf">📄 ' + L("Save questions & answers as PDF", "প্রশ্ন ও উত্তর PDF করো") + "</button>" + html, nav: false };
};

ACT.reviewPdf = () => {
  const r = stack[stack.length - 1].p.res;
  const body = '<p>' + L("Score", "স্কোর") + ": <b>" + esc(r.score) + "/" + esc(r.n) + "</b> · " + L("Correct", "সঠিক") + " " + esc(r.c) + " · " + L("Wrong", "ভুল") + " " + esc(r.w) + " · " + L("Skipped", "বাদ") + " " + esc(r.sk) + "</p>" +
    r.items.map((x, k) => {
      const q = BYID[x[0]]; if (!q) return "";
      return '<div class="box"><div class="q" style="margin-top:0">' + (k + 1) + ". " + esc(q.q) + "</div>" +
        x[1].map((oi, j) => '<div class="' + (oi === q.a ? "ok" : j === x[2] ? "no" : "") + '">' + letter(j, q) + ") " + esc(q.o[oi]) + (oi === q.a ? " ✓" : "") + "</div>").join("") +
        '<div style="margin-top:4px;color:#555">' + esc(q.e) + "</div></div>";
    }).join("");
  exportPDF(r.title, body);
};
ACT.savedPdf = d => {
  const ids = (d.k === "bm" ? S.bm : S.mis).filter(id => BYID[id]);
  exportPDF(d.k === "bm" ? L("Bookmarked questions", "বুকমার্ক করা প্রশ্ন") : L("My mistakes", "আমার ভুলগুলো"),
    ids.map((id, k) => { const q = BYID[id]; return '<div class="box"><div class="q" style="margin-top:0">' + (k + 1) + ". " + esc(q.q) + "</div>" + q.o.map((o, j) => '<div class="' + (j === q.a ? "ok" : "") + '">' + letter(j, q) + ") " + esc(o) + (j === q.a ? " ✓" : "") + "</div>").join("") + '<div style="margin-top:4px;color:#555">' + esc(q.e) + "</div></div>"; }).join(""));
};

/* ---------- Saved (mistakes / bookmarks) ---------- */
VIEWS.saved = function (p) {
  const ids = (p.kind === "bm" ? S.bm : S.mis).filter(id => BYID[id]);
  const title = p.kind === "bm" ? L("Bookmarks", "বুকমার্ক") : L("My mistakes", "আমার ভুলগুলো");
  if (!ids.length) return { title, html: '<div class="empty"><div class="art">' + (p.kind === "bm" ? "☆" : "✓") + "</div>" + (p.kind === "bm" ? L("Tap ☆ during practice to save hard questions here.", "অনুশীলনের সময় ☆ চাপলে কঠিন প্রশ্ন এখানে জমা হবে।") : L("No mistakes to fix. Wrong answers will appear here automatically.", "ঠিক করার মতো ভুল নেই। ভুল উত্তরগুলো এখানে নিজে থেকে আসবে।")) + "</div>" };
  const due = p.kind === "mis" ? dueIds() : [], r = S.rev || {}, k = today();
  const html = (p.kind === "mis" ? '<div class="card"><b>' + L("Due today: ", "আজকের রিভিউ: ") + N(due.length) + '</b><p class="small mute" style="margin:4px 0 10px">' + L("A wrong answer comes back after " + revSteps().join(", ") + " days. Get it right each time and it is learnt.", "ভুল প্রশ্ন " + revSteps().map(N).join(", ") + " দিন পরে আবার আসবে। প্রতিবার ঠিক করলে শেখা হয়ে যাবে।") + "</p>" +
      (due.length ? '<button class="btn block" data-a="practiceDue">' + L("Review due questions", "এখন রিভিউ করো") + " (" + N(Math.min(due.length, 30)) + ")</button>" : '<p class="small" style="margin:0">' + L("Nothing due today ✓", "আজ কিছু বাকি নেই ✓") + "</p>") + "</div>" : "") +
    '<div class="grid2" style="margin-bottom:12px"><button class="btn' + (p.kind === "mis" ? " line" : "") + '" data-a="practiceSaved" data-k="' + p.kind + '">' + L(p.kind === "mis" ? "Practise all" : "Practice", p.kind === "mis" ? "সব অনুশীলন" : "অনুশীলন") + " (" + N(Math.min(ids.length, 30)) + ')</button><button class="btn line" data-a="savedPdf" data-k="' + p.kind + '">📄 PDF</button></div>' +
    '<div class="list">' + ids.slice(0, 100).map(id => {
      const q = BYID[id], it = p.kind === "mis" && r[id];
      const when = !it ? "" : it.d <= k ? ' · <b style="color:var(--pri)">' + L("due", "আজ") + "</b>" : " · " + L("back " + it.d.slice(5), N(it.d.slice(8)) + " তারিখে");
      return '<div class="li"><span class="t">' + examBadges(q.past) + "<b>" + esc(q.q) + "</b><span>" + esc(sn(q.s)) + " · ✓ " + esc(q.o[q.a]) + when + "</span></span></div>";
    }).join("") + "</div>";
  return { title, html };
};
ACT.practiceDue = () => startQuiz({ mode: "practice", title: L("Review", "রিভিউ"), qs: dueIds().slice(0, 30).map(id => BYID[id]) });
ACT.practiceSaved = d => {
  const ids = (d.k === "bm" ? S.bm : S.mis).filter(id => BYID[id]);
  startQuiz({ mode: "practice", title: d.k === "bm" ? L("Bookmarks", "বুকমার্ক") : L("My mistakes", "আমার ভুলগুলো"), qs: shuffle(ids).slice(0, 30).map(id => BYID[id]) });
};

/* ---------- Mock test setup ---------- */
VIEWS.mock = function () { return VIEWS.mocksetup({ root: true }); };
let mockCfg = null;
const QN_OPTS = [10, 15, 20, 25, 30, 40, 50, 60, 75, 100, 150, 200], MIN_OPTS = [10, 15, 20, 25, 30, 45, 60, 75, 90, 120, 150, 180];
VIEWS.mocksetup = function (p) {
  const adm = TGT(P().exam), job = P().exam === "JOB";
  if (!mockCfg || p.subs) { mockCfg = { subs: p.subs ? [p.subs] : mySubs().slice(), n: adm ? 50 : 30, min: adm ? 45 : 30, neg: defaultNeg(), src: "auto" }; delete p.subs; }
  const m = mockCfg;
  const presets = [
    ["📝 " + L("Board MCQ", "বোর্ড MCQ"), L("30 questions · 30 min · no negative", "৩০ প্রশ্ন · ৩০ মিনিট · নেগেটিভ নেই"), 30, 30, 0],
    ["🎓 " + L("Admission style", "ভর্তি স্টাইল"), L("50 questions · 45 min · −0.25", "৫০ প্রশ্ন · ৪৫ মিনিট · −০.২৫"), 50, 45, 0.25],
    ["🏁 " + L("Full paper", "পূর্ণাঙ্গ পরীক্ষা"), L("100 questions · 90 min", "১০০ প্রশ্ন · ৯০ মিনিট"), 100, 90, 0],
    ["⚡ " + L("Quick test", "দ্রুত টেস্ট"), L("10 questions · 10 min", "১০ প্রশ্ন · ১০ মিনিট"), 10, 10, 0]
  ];
  if (job) presets.splice(0, 3,
    ["🏛 " + L("BCS preliminary", "বিসিএস প্রিলিমিনারি"), L("200 questions · 2 hours · −0.5", "২০০ প্রশ্ন · ২ ঘণ্টা · −০.৫"), 200, 120, 0.5],
    ["🏦 " + L("Job exam (bank / govt)", "চাকরির পরীক্ষা (ব্যাংক / সরকারি)"), L("100 questions · 1 hour · −0.25", "১০০ প্রশ্ন · ১ ঘণ্টা · −০.২৫"), 100, 60, 0.25],
    ["📝 " + L("Practice set", "অনুশীলন সেট"), L("50 questions · 30 min · no negative", "৫০ প্রশ্ন · ৩০ মিনিট · নেগেটিভ নেই"), 50, 30, 0]);
  const tpls = myTemplates();
  const tplOn = m.tpl ? tpls.find(t => t.id === m.tpl) : null;
  if (m.tpl && !tplOn) m.tpl = null;
  const avail = pool(q => m.subs.indexOf(q.s) >= 0).length;
  const srcs = [["auto", "✨ " + L("Saved + AI fills the rest", "সংরক্ষিত + বাকিটা AI")], ["bank", L("Saved only (offline)", "শুধু সংরক্ষিত (অফলাইন)")], ["ai", L("All new from AI", "সব নতুন AI প্রশ্ন")]];
  const note = m.src === "bank" ? L("Uses built-in and your saved AI questions — " + avail + " available for these subjects. Works offline.", "বিল্ট-ইন ও সংরক্ষিত AI প্রশ্ন — এই বিষয়গুলোতে " + N(avail) + "টি আছে। অফলাইনে চলে।")
    : m.src === "ai" ? L("AI writes a brand-new paper in batches of 10 (about 10–40 seconds). Needs internet.", "AI ১০টি করে নতুন প্রশ্নপত্র তৈরি করবে (প্রায় ১০–৪০ সেকেন্ড)। ইন্টারনেট লাগবে।")
    : L("Uses your " + avail + " saved questions first; AI writes any extra needed.", "আগে তোমার " + N(avail) + "টি সংরক্ষিত প্রশ্ন, বাকি প্রশ্ন AI তৈরি করবে।");
  const timeText = x => (x >= 60 && x % 30 === 0 ? N(x / 60) + " " + L("hr", "ঘণ্টা") : N(x) + " " + L("min", "মিনিট"));
  const qOpts = QN_OPTS.indexOf(m.n) < 0 ? QN_OPTS.concat(m.n).sort((a, b) => a - b) : QN_OPTS;
  const tOpts = MIN_OPTS.indexOf(m.min) < 0 ? MIN_OPTS.concat(m.min).sort((a, b) => a - b) : MIN_OPTS;
  const html =
    (tpls.length ? '<div class="sec" style="margin-top:4px">' + L("Real exam papers", "আসল পরীক্ষার মতো") + '</div><div class="list">' + tpls.map(t => '<button class="li" data-a="mockTpl" data-i="' + t.id + '"><span class="t"><b>🏛 ' + esc(bn() ? t.name_bn : t.name_en) + "</b><span>" + N(t.total) + " " + L("questions", "প্রশ্ন") + " · " + timeText(t.duration_minutes) + " · " + (t.negative_mark ? "−" + N(t.negative_mark) : L("no negative", "নেগেটিভ নেই")) + "</span></span>" + (m.tpl === t.id ? '<span class="pill">✓</span>' : "") + "</button>").join("") + "</div>" +
      (tplOn ? '<p class="tiny mute" style="margin:6px 2px 0">' + L("Questions per subject: ", "বিষয়ভিত্তিক প্রশ্ন: ") + tplOn.parts.map(x => esc(sn(x.subject)) + " " + N(x.count)).join(", ") + "</p>" : "") : "") +
    '<div class="sec" style="margin-top:4px">' + L("Format", "ফরম্যাট") + '</div><div class="list">' + presets.map(x => '<button class="li" data-a="mockPreset" data-n="' + x[2] + '" data-m="' + x[3] + '" data-g="' + x[4] + '"><span class="t"><b>' + x[0] + "</b><span>" + x[1] + "</span></span>" + (!m.tpl && m.n === x[2] && m.min === x[3] && m.neg === x[4] ? '<span class="pill">✓</span>' : "") + "</button>").join("") + "</div>" +
    '<div class="sec">' + L("Subjects", "বিষয়") + '</div><div class="chips">' + mySubs().map(id => '<button class="chip ' + (m.subs.indexOf(id) >= 0 ? "on" : "") + '" data-a="mockSub2" data-s="' + id + '">' + esc(sn(id)) + "</button>").join("") + "</div>" +
    '<div class="grid2" style="margin-top:6px"><div><label class="f" for="mN">' + L("Questions", "প্রশ্ন") + '</label><select class="in" id="mN">' + qOpts.map(x => "<option " + (x === m.n ? "selected" : "") + ' value="' + x + '">' + N(x) + "</option>").join("") + "</select></div>" +
    '<div><label class="f" for="mT">' + L("Time", "সময়") + '</label><select class="in" id="mT">' + tOpts.map(x => "<option " + (x === m.min ? "selected" : "") + ' value="' + x + '">' + timeText(x) + "</option>").join("") + "</select></div></div>" +
    '<label class="f" for="mG">' + L("Negative marking per wrong answer", "প্রতি ভুলে নেগেটিভ মার্ক") + '</label><select class="in" id="mG">' + [0, 0.25, 0.5].map(x => "<option " + (x === m.neg ? "selected" : "") + ' value="' + x + '">' + (x ? "−" + N(x) : L("None", "নেই")) + "</option>").join("") + "</select>" +
    '<label class="f">' + L("Questions from", "প্রশ্নের উৎস") + '</label><div class="chips" id="mS">' + srcs.map(x => '<button class="chip ' + (m.src === x[0] ? "on" : "") + '" data-a="mockSrc" data-v="' + x[0] + '">' + x[1] + "</button>").join("") + "</div>" +
    '<p class="tiny mute" style="margin:8px 0 0">' + note + "</p>" +
    '<button class="btn block" style="margin-top:18px" data-a="mockStart">' + L("Start mock test", "মডেল টেস্ট শুরু করো") + " · " + N(m.n) + " " + L("Q", "প্রশ্ন") + " · " + (m.min >= 60 && m.min % 30 === 0 ? N(m.min / 60) + " " + L("hr", "ঘণ্টা") : N(m.min) + " " + L("min", "মিনিট")) + "</button>";
  return { title: L("Mock Test", "মডেল টেস্ট"), html, after: () => ["#mN", "#mT", "#mG"].forEach(id => { const el = $(id); if (el) el.addEventListener("change", () => { mockRead(); render(); }); }) };
};
function mockRead() {
  const n = $("#mN"), t = $("#mT"), g = $("#mG"); if (n) mockCfg.n = Number(n.value); if (t) mockCfg.min = Number(t.value); if (g) mockCfg.neg = Number(g.value);
  const tp = mockCfg.tpl && myTemplates().find(x => x.id === mockCfg.tpl); // changing the size, time or marking makes it an ordinary mock
  if (tp && (tp.total !== mockCfg.n || tp.duration_minutes !== mockCfg.min || tp.negative_mark !== mockCfg.neg)) mockCfg.tpl = null;
}
// Ready-made papers from the server (such as the BCS preliminary's subject weights) for the student's exam. Cached for offline use;
// a paper is shown only when the app knows every one of its subjects.
function myTemplates() {
  const want = trackSlug();
  return (S.tpl || []).filter(t => (!t.track || t.track === want) && t.parts && t.parts.length && t.parts.every(x => SUB[x.subject]));
}
ACT.mockTpl = d => {
  const t = myTemplates().find(x => x.id === Number(d.i)); if (!t) return;
  Object.assign(mockCfg, { tpl: t.id, n: t.total, min: t.duration_minutes, neg: t.negative_mark, subs: t.parts.map(x => x.subject) }); render();
};
ACT.mockPreset = d => { mockCfg.tpl = null; mockCfg.n = Number(d.n); mockCfg.min = Number(d.m); mockCfg.neg = Number(d.g); render(); };
ACT.mockSub2 = d => { mockRead(); mockCfg.tpl = null; const k = mockCfg.subs.indexOf(d.s); if (k >= 0) { if (mockCfg.subs.length > 1) mockCfg.subs.splice(k, 1); } else mockCfg.subs.push(d.s); render(); };
ACT.mockSrc = d => { mockRead(); mockCfg.src = d.v; render(); };
function bankPick(subs, n, parts) { // spread evenly across subjects (or by a paper's per-subject counts), unseen/wrong first
  const per = {}; subs.forEach(s => { per[s] = smartPick(pool(q => q.s === s), 1000).reverse(); });
  if (parts) return [].concat(...parts.map(x => (per[x.subject] || []).slice(-x.count).reverse()));
  const out = []; let added = true;
  while (out.length < n && added) { added = false; subs.forEach(s => { if (out.length < n && per[s].length) { out.push(per[s].pop()); added = true; } }); }
  return out;
}
// Write `need` new, checked MCQs with AI. Every question gets its own subject, chapter, topic and style,
// spread over the chapters the student has seen least, and the AI is shown earlier questions to avoid.
async function aiMany(subsAll, need, neg, onProgress) {
  const schema = { type: "ARRAY", items: { type: "OBJECT", properties: { subject: { type: "STRING" }, chapter: { type: "INTEGER" }, q: { type: "STRING" }, options: { type: "ARRAY", items: { type: "STRING" } }, answer: { type: "INTEGER" }, answer_text: { type: "STRING" }, explanation: { type: "STRING" } }, required: ["subject", "chapter", "q", "options", "answer", "answer_text", "explanation"] } };
  const subjOf = x => {
    const t = String(x.subject || "").trim().toLowerCase();
    return subsAll.find(s => s === t) || subsAll.find(s => SUB[s].en.toLowerCase() === t || SUB[s].bn === String(x.subject || "").trim()) ||
      (t.length >= 4 ? subsAll.find(s => SUB[s].en.toLowerCase().startsWith(t) || SUB[s].bn.startsWith(String(x.subject || "").trim())) : null) || null;
  };
  const stamp = Date.now().toString(36);
  // chapter slots: every chapter of every chosen subject, least-practised first, shuffled
  const count = {}; BANK.concat(S.ai).forEach(q => { const k = q.s + "|" + q.c; count[k] = (count[k] || 0) + 1; });
  const slots = shuffle([].concat(...subsAll.map(s => SUB[s].ch.map((_, c) => ({ s, c }))))).sort((a, b) => (count[a.s + "|" + a.c] || 0) - (count[b.s + "|" + b.c] || 0));
  let slotI = 0;
  const nextSlot = () => slots[(slotI++) % slots.length];
  let got = [], lastErr = null, call = 0;
  const existingAll = BANK.concat(S.ai).filter(q => subsAll.indexOf(q.s) >= 0).map(q => q.q);
  const one = (size, k) => {
    const plan = Array.from({ length: size }, (_, i) => {
      const sl = nextSlot(), t = pickTopics(sl.s, sl.c, 1)[0] || "";
      return { s: sl.s, c: sl.c, topic: t, style: STYLES[(i + k * 3 + Math.floor(Math.random() * STYLES.length)) % STYLES.length], label: "subject " + sl.s + ", chapter " + sl.c + " (" + SUB[sl.s].ch[sl.c] + ")" };
    });
    const subsK = Array.from(new Set(plan.map(p => p.s)));
    const mem = memoryOf(subsK, q => plan.some(p => p.s === q.s && p.c === q.c), 25);
    return AI.generate({
      ...aiKeys(), groqStart: k, reasoning: "low", system: sysPrompt(subsK.length === 1 ? subsK[0] : "mix"), json: true, temperature: 0.85, timeout: 70000, schema, validate: mcqOK,
      prompt: "Create exactly " + size + " NEW MCQs (the list must contain " + size + " items) for a model test paper" + (neg ? " in university admission style" : " in Bangladesh board exam style") + ". " +
        "Follow this plan exactly — one question per line, each on its own subject, chapter, topic and style:\n" + planLines(plan) +
        "\nFor each item return: subject (the subject CODE from the plan, e.g. " + plan[0].s + "), chapter (the chapter number from the plan), q, options (exactly 4, no letter prefixes), answer (0-based index), answer_text, explanation (1–2 sentences stating the fact)." + MCQ_RULES +
        " Mix easy, medium and hard; vary the correct answer position." +
        (mem.length ? " The student has ALREADY seen these questions — do NOT repeat them or ask the same thing in other words: " + mem.join("; ") : "") +
        " Variation code: " + Math.random().toString(36).slice(2, 8) + "."
    }).then(out => { const raw = mcqList(out); window.__aiStats.written += raw.length; const ok = raw.map(consistent).filter(x => x && subjOf(x)); window.__aiStats.consistent += ok.length; return ok; });
  };
  // fetch topic maps for a few of the least-practised chapters first (cached after the first time)
  await Promise.all(slots.slice(0, Math.min(4, slots.length)).map(sl => chapterTopics(sl.s, sl.c).catch(() => [])));
  const seen = new Set();
  let rate = 0.75;
  for (let round = 0; round < 4 && got.length < need; round++) {
    const want = need - got.length, sizes = [];
    for (let left = Math.min(Math.ceil(want / Math.max(rate, 0.3)) + 2, 140); left > 0; left -= 10) sizes.push(Math.min(10, left));
    let askedR = 0, keptR = 0;
    for (let w = 0; w < sizes.length && got.length < need; w += 2) {
      const wave = sizes.slice(w, w + 2);
      const res = await Promise.all(wave.map(size => { const k = call++; return one(size, k).catch(async e => {
        lastErr = e; const m = String(e && e.message || e);
        if (m === "RATE" || m === "BUSY") { await new Promise(r => setTimeout(r, 6000)); return one(size, k + 1).catch(e2 => { lastErr = e2; return []; }); }
        return [];
      }); }));
      const fresh = [].concat(...res).filter(x => {
        const a = normT(x.q), b = sig(x);
        if (seen.has(a) || seen.has(b)) return false;
        if (tooSimilar(x.q, existingAll) || tooSimilar(x.q, got.map(y => y.q))) { window.__aiStats.similar++; return false; }
        seen.add(a); seen.add(b); return true;
      });
      const good = await examine(fresh, subjOf);
      window.__aiStats.kept += good.length;
      askedR += wave.reduce((a, b) => a + b, 0); keptR += good.length;
      good.forEach(x => { if (got.length < need && !tooSimilar(x.q, got.map(y => y.q))) got.push(x); });
      if (onProgress) onProgress(got.length, need);
      if (lastErr && /NETWORK|BADKEY/.test(String(lastErr.message))) { round = 99; break; }
    }
    if (askedR) rate = Math.max(0.2, keptR / askedR);
  }
  save();
  const qs = got.map((x, i) => {
    const s = subjOf(x);
    const c = Math.max(0, Math.min(SUB[s].ch.length - 1, Number(x.chapter) || 0));
    return { id: "a" + stamp + "m" + i, s, c, q: delatex(x.q), o: x.options.map(o => delatex(o)), a: Number(x.answer), e: delatex(x.explanation || ""), src: "ai", uv: !!x.uv };
  });
  if (!qs.length && lastErr) throw lastErr;
  return qs;
}
ACT.mockStart = async () => {
  mockRead(); const m = mockCfg, n = m.n;
  const tpT = m.tpl ? myTemplates().find(x => x.id === m.tpl) : null;
  const title = tpT ? (bn() ? tpT.name_bn : tpT.name_en) : L("Mock test", "মডেল টেস্ট") + (m.subs.length === 1 ? " · " + sn(m.subs[0]) : "");
  const tp = m.tpl ? myTemplates().find(x => x.id === m.tpl) : null;
  let qs = m.src === "ai" ? [] : bankPick(m.subs, n, tp && tp.parts);
  const need = n - qs.length;
  // for a real-exam paper, AI writes only for the subjects that are short of their share
  const aiSubs = tp ? tp.parts.filter(x => qs.filter(q => q.s === x.subject).length < x.count).map(x => x.subject) : m.subs;
  if (need > 0 && m.src !== "bank") {
    if (!hasAI()) {
      if (m.src === "ai" || !qs.length) { needKey(); return; }
      toast(L("Only " + qs.length + " saved questions — add a free AI key in Settings to get the full " + n + ".", "মাত্র " + N(qs.length) + "টি সংরক্ষিত প্রশ্ন — পূর্ণ " + N(n) + "টির জন্য সেটিংসে ফ্রি AI কী দাও।"));
    } else {
      busy(L("AI is writing " + need + " questions…", "AI " + N(need) + "টি প্রশ্ন তৈরি করছে…"));
      try {
        const got = await aiMany(aiSubs.length ? aiSubs : m.subs, need, m.neg, (k, t) => { const b = $("#busyMsg"); if (b) b.textContent = L("AI is writing and checking questions… " + k + " / " + t, "AI প্রশ্ন লিখছে ও যাচাই করছে… " + N(k) + " / " + N(t)); });
        S.ai = got.concat(S.ai).slice(0, 3000); reindex(); save();
        qs = qs.concat(got);
      } catch (e) { if (!qs.length) { closeModal(); return toast(aiErr(e)); } }
      closeModal();
    }
  }
  if (!qs.length) return toast(L("No questions available for these subjects yet.", "এই বিষয়গুলোতে এখনো প্রশ্ন নেই।"));
  if (qs.length < n) toast(L("Got " + qs.length + " of " + n + " questions — starting with those.", N(n) + "টির মধ্যে " + N(qs.length) + "টি প্রশ্ন পাওয়া গেছে — এগুলো দিয়ে শুরু হচ্ছে।"));
  startQuiz({ mode: "mock", title: (m.src === "bank" ? "" : "✨ ") + title, qs: shuffle(qs), limit: m.min * 60, neg: m.neg });
};

/* ---------- Creative question (CQ) ---------- */
VIEWS.cq = function (p) {
  const s = p.s, c = p.c, lang = contentLang(s);
  const after = () => { if (!p.data && !p.loading && !p.err) loadCQ(p); };
  let html = '<div class="small mute" style="margin-bottom:8px">' + esc(sn(s)) + " · " + esc(SUB[s].ch[c]) + "</div>";
  if (p.loading) html += '<div class="card row"><span class="spin"></span><b>' + L("Writing a creative question…", "সৃজনশীল প্রশ্ন তৈরি হচ্ছে…") + "</b></div>";
  else if (p.err) html += '<div class="card"><b>' + esc(p.err) + '</b><button class="btn block" style="margin-top:12px" data-a="cqAgain">' + L("Try again", "আবার চেষ্টা") + "</button></div>";
  else if (p.data) {
    const d = p.data;
    html += '<div class="card cq"><h3 style="margin-top:0">' + (lang === "bn" ? "উদ্দীপক" : "Stimulus") + "</h3>" + md(d.stem) + "</div>" +
      '<div class="card cq">' + (d.parts || []).map(x => "<h3>" + esc(x.label) + ") " + esc(x.question) + ' <span class="pill">' + N(x.marks) + "</span></h3>" + '<details class="ans"><summary>' + L("Show model answer", "নমুনা উত্তর দেখো") + "</summary><div>" + md(x.answer) + "</div></details>").join("") + "</div>" +
      '<p class="tiny mute">' + L("Write your own answer on paper first, then compare.", "আগে খাতায় নিজে উত্তর লেখো, তারপর মিলিয়ে নাও।") + "</p>" +
      '<button class="btn line block" style="margin-bottom:10px" data-a="cqPdf">📄 ' + L("Save as PDF (with answers)", "PDF করো (উত্তরসহ)") + "</button>" +
      '<button class="btn block" data-a="cqAgain">✨ ' + L("Another creative question", "আরেকটি সৃজনশীল প্রশ্ন") + "</button>";
  }
  return { title: L("Creative Question", "সৃজনশীল প্রশ্ন"), html, nav: false, after };
};
// AI models name the creative-question fields in different ways; bring them to {stem, parts:[{label,question,marks,answer}]}
function normCQ(d) {
  if (!d || typeof d !== "object") return null;
  if (Array.isArray(d)) d = { parts: d };
  const pick = (o, keys) => { for (const k of Object.keys(o)) if (keys.test(k)) return o[k]; return undefined; };
  let stem = pick(d, /^(stem|stimulus|uddipok|uddipak|scenario|passage|context|উদ্দীপক)$/i);
  let parts = pick(d, /^(parts|questions|items|subquestions|sub_questions|প্রশ্ন|প্রশ্নসমূহ)$/i);
  if (!parts) { const arr = Object.values(d).find(Array.isArray); if (arr) parts = arr; }
  if (stem && typeof stem === "object") stem = stem.text || stem.content || JSON.stringify(stem);
  parts = (parts || []).map((x, i) => {
    if (typeof x !== "object" || !x) return null;
    const q = pick(x, /^(question|q|prompt|text|প্রশ্ন)$/i), ans = pick(x, /^(answer|model_answer|modelAnswer|solution|ans|উত্তর)$/i);
    const marks = Number(pick(x, /^(marks|mark|score|নম্বর)$/i)) || [1, 2, 3, 4][i] || 1;
    const label = pick(x, /^(label|part|id|no)$/i) || ["ক", "খ", "গ", "ঘ"][i] || String(i + 1);
    return q ? { label: String(label).replace(/[).]$/, ""), question: String(q), marks, answer: String(ans || "") } : null;
  }).filter(Boolean);
  return stem && parts.length >= 3 ? { stem: String(stem), parts } : null;
}
async function loadCQ(p) {
  if (needKey()) { stack.pop(); render(); return; }
  p.loading = true; render();
  const lang = contentLang(p.s);
  try {
    const d = await AI.generate({
      ...aiKeys(), reasoning: "medium", system: sysPrompt(p.s), json: true, schema: AI.CQ_SCHEMA, temperature: 0.6, timeout: 70000, validate: normCQ,
      prompt: "Create one Bangladesh board-standard creative question (srijonshil prosno) for '" + SUB[p.s].en + "', chapter '" + SUB[p.s].ch[p.c] + "'. " +
        "stem: a realistic stimulus of 3–6 sentences (may include data, an experiment, a situation or a described figure). parts: exactly 4 items with labels " + (lang === "bn" ? "ক, খ, গ, ঘ" : "a, b, c, d") +
        " — knowledge (1 mark), comprehension (2 marks), application (3 marks), higher-order ability (4 marks). answer: a full model answer as an examiner expects for those marks, with steps for calculations. Every fact must match the NCTB textbook; check all numbers and calculations twice before answering."
    });
    p.data = normCQ(d); p.loading = false;
    if (!p.data) throw new Error("BUSY");
  } catch (e) { p.loading = false; p.err = aiErr(e); }
  const cur = stack[stack.length - 1]; if (cur && cur.p === p) render();
}
ACT.cqPdf = () => {
  const p = stack[stack.length - 1].p, d = p.data; if (!d) return;
  const lang = contentLang(p.s);
  exportPDF(sn(p.s) + " — " + SUB[p.s].ch[p.c], "<h2>" + L("Creative question", "সৃজনশীল প্রশ্ন") + "</h2>" +
    '<div class="box"><b>' + (lang === "bn" ? "উদ্দীপক" : "Stimulus") + ":</b><br>" + md(d.stem) + "</div>" +
    (d.parts || []).map(x => '<div class="q">' + esc(x.label) + ") " + esc(x.question) + " [" + esc(x.marks) + "]</div>").join("") +
    "<h2 style=\"page-break-before:always\">" + L("Model answers", "নমুনা উত্তর") + "</h2>" +
    (d.parts || []).map(x => '<div class="q">' + esc(x.label) + ") " + esc(x.question) + '</div><div class="box">' + md(x.answer) + "</div>").join(""));
};
ACT.cqAgain = () => { const cur = stack[stack.length - 1]; replace("cq", { s: cur.p.s, c: cur.p.c }); };

/* ---- written creative answers: bank CQs from the server; the student types or photographs each part and the AI
   marks it against the model answer. Photos come from the phone's picker (AndroidBridge.pickImage). ---- */
function pickPhoto(cb) {
  if (NB && NB.pickImage) { window.__imagePicked = d => { window.__imagePicked = null; cb(d); }; NB.pickImage(); return; }
  const inp = document.createElement("input"); inp.type = "file"; inp.accept = "image/*";
  inp.onchange = () => {
    const f = inp.files && inp.files[0]; if (!f) return cb(null);
    const img = new Image(), url = URL.createObjectURL(f);
    img.onload = () => {
      const k = Math.min(1, 1600 / Math.max(img.width, img.height)), c = document.createElement("canvas");
      c.width = Math.round(img.width * k); c.height = Math.round(img.height * k);
      c.getContext("2d").drawImage(img, 0, 0, c.width, c.height); URL.revokeObjectURL(url);
      cb(c.toDataURL("image/jpeg", 0.82));
    };
    img.onerror = () => cb(null); img.src = url;
  };
  inp.click();
}
let cqBankCache = null;
VIEWS.cqbank = function () {
  const title = L("Write & get marked", "লিখে মূল্যায়ন");
  if (!S.acct) return needAcct(title);
  const d = cqBankCache;
  let html = '<p class="small mute" style="margin:0 4px 10px">' + L("Pick a creative question, write or photograph your answer to each part, and the AI marks it like a board examiner.", "একটি সৃজনশীল প্রশ্ন বেছে নাও, প্রতিটি অংশের উত্তর লেখো বা ছবি তোলো, এআই বোর্ডের পরীক্ষকের মতো নম্বর দেবে।") + "</p>";
  if (d == null) html += '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html += '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else if (!d.list.length) html += '<div class="empty">' + L("No creative questions for your group yet.", "তোমার গ্রুপের জন্য এখনো সৃজনশীল প্রশ্ন নেই।") + "</div>";
  else html += d.list.map((q, i) => '<button class="card" style="width:100%;text-align:start;display:block" data-a="cqWrite" data-i="' + i + '"><span class="tiny mute">' + esc((bn() ? q.subject_bn || q.subject : q.subject) + " · " + q.chapter) + "</span>" + examBadges(q.past_exams) + '<div class="small" style="margin-top:4px">' + esc(preview(q.stem)) + "</div></button>").join("");
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", "/creative-questions").then(r => {
        const page = r.data || {};
        cqBankCache = r.status === 200 ? { list: page.data || page.items || [] } : { error: apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "cqbank") render();
      });
    }
  };
};
const preview = t => { t = delatex(t); return t.length > 160 ? t.slice(0, 160) + "…" : t; };
ACT.cqWrite = d => { const q = cqBankCache && cqBankCache.list[Number(d.i)]; if (q) go("cqwrite", { q, photos: {} }); };
VIEWS.cqwrite = function (p) {
  const q = p.q, title = L("Your answer", "তোমার উত্তর");
  if (p.result) return cqResult(p.result, title);
  const html = '<div class="card cq">' + examBadges(q.past_exams) + (q.stem.indexOf("$") < 0 ? md(q.stem) : mathHtml(q.stem)) + (q.image ? '<img src="' + esc(q.image) + '" alt="" style="max-width:100%;margin-top:8px">' : "") + "</div>" +
    (q.parts || []).map((x, i) => '<div class="card"><b>' + esc(x.label) + ") " + mathHtml(x.prompt) + ' <span class="pill">' + N(x.marks) + '</span></b><textarea class="in" id="cqa' + (i + 1) + '" rows="4" style="margin-top:8px" placeholder="' + L("Your answer", "তোমার উত্তর") + '"></textarea>' +
      '<button class="btn line" style="margin-top:6px" data-a="cqPhoto" data-n="' + (i + 1) + '">' + (p.photos[i + 1] ? "✅ " + L("Photo added", "ছবি যোগ হয়েছে") : "📷 " + L("Add a photo of your handwriting", "হাতের লেখার ছবি দাও")) + "</button></div>").join("") +
    (p.sending ? '<div class="card row"><span class="spin"></span><b>' + L("Marking your answer…", "মূল্যায়ন হচ্ছে…") + "</b></div>" : '<button class="btn block" data-a="cqSend">' + L("Mark my answer", "মূল্যায়ন করো") + "</button>");
  return { title, nav: false, html };
};
function cqResult(r, title) {
  const share = r.max ? r.total / r.max : 0, byId = {};
  (r.parts || []).forEach(x => { byId[x.cq_part_id] = x; });
  let html = r.answer.status === "pending" ? '<div class="card row"><span class="spin"></span><b>' + L("Marking your answer…", "মূল্যায়ন হচ্ছে…") + "</b></div>"
    : r.answer.status === "failed" ? '<div class="card">' + L("We could not mark this answer right now. It does not count against today's limit; please try again later.", "এখন মূল্যায়ন করা যায়নি। আজকের সীমায় গণনা হবে না, পরে আবার চেষ্টা করো।") + "</div>"
    : '<div class="card"><div style="font-size:30px;font-weight:700">' + N(r.total) + ' <span class="small mute">/ ' + N(r.max) + '</span></div><p class="small">' + (share >= 0.8 ? L("Excellent work!", "চমৎকার!") : share >= 0.5 ? L("Good effort. Read what was missing and you will get there.", "ভালো চেষ্টা! কী বাদ ছিল দেখে নাও।") : L("Every answer you write makes the next one better. Start with the smallest part, compare it with the model answer, and try again.", "প্রতিটি উত্তর পরেরটিকে ভালো করে। ছোট অংশ দিয়ে শুরু করো, আদর্শ উত্তরের সাথে মেলাও, আবার চেষ্টা করো।")) + "</p></div>";
  html += (r.question.parts || []).map(x => {
    const a = byId[x.id], m = a ? (a.teacher_marks != null ? a.teacher_marks : a.ai_marks) : 0;
    return '<div class="card"><b>' + esc((r.question.type === "structured" ? "abcdefgh" : "কখগঘ")[x.part - 1] || x.part) + ") " + mathHtml(x.prompt) + ' <span class="pill">' + N(m == null ? 0 : m) + " / " + N(x.marks) + "</span></b>" +
      (a && a.missing ? '<p class="small"><b>' + L("Missing: ", "যা ছিল না: ") + "</b>" + esc(a.missing) + "</p>" : "") + (a && a.feedback ? '<p class="small mute">💡 ' + esc(a.feedback) + "</p>" : "") +
      (x.model_answer ? '<details class="ans"><summary>' + L("Model answer", "আদর্শ উত্তর") + "</summary><div>" + (x.model_answer.indexOf("$") < 0 ? md(x.model_answer) : mathHtml(x.model_answer)) + "</div></details>" : "") + "</div>";
  }).join("");
  return { title, nav: false, html, after: () => { if (r.answer.status === "pending") setTimeout(cqPoll, 3000); } };
}
async function cqPoll() {
  const cur = stack[stack.length - 1]; if (!cur || cur.v !== "cqwrite" || !cur.p.result) return;
  const r = await api("GET", "/cq-answers/" + cur.p.result.answer.id);
  if (r.status === 200 && r.data) { cur.p.result = r.data; render(); }
}
ACT.cqPhoto = d => {
  const cur = stack[stack.length - 1];
  pickPhoto(data => { if (data && cur && cur.v === "cqwrite") { cur.p.photos[Number(d.n)] = data; cur.p.answers = cqTyped(cur.p.q); render(); cqRefill(cur.p.answers); } });
};
const cqTyped = q => (q.parts || []).map((x, i) => (($("#cqa" + (i + 1)) || {}).value || ""));
const cqRefill = vals => vals.forEach((v, i) => { const el = $("#cqa" + (i + 1)); if (el) el.value = v; });
ACT.cqSend = async () => {
  const cur = stack[stack.length - 1], p = cur.p, typed = cqTyped(p.q);
  const parts = typed.map((t, i) => ({ part: i + 1, answer: t.trim(), image: p.photos[i + 1] || "" })).filter(x => x.answer || x.image);
  if (!parts.length) { toast(L("Write or photograph at least one part.", "অন্তত একটি অংশ লেখো বা ছবি দাও।")); return; }
  p.sending = true; render(); cqRefill(typed);
  const r = await api("POST", "/creative-questions/" + p.q.id + "/answers", { parts });
  p.sending = false;
  if (r.status === 201 && r.data) { p.result = r.data; render(); window.scrollTo(0, 0); }
  else { render(); cqRefill(typed); toast(apiErr(r, "answer_1")); }
};

/* ---- snap a question: photograph any question, get a step-by-step explanation and three similar questions ---- */
VIEWS.snap = function (p) {
  const title = L("Snap a question", "প্রশ্নের ছবি তোলো");
  if (!S.acct) return needAcct(title);
  const s = p.snap;
  let html;
  if (!s) {
    html = '<div class="card"><p class="small" style="margin-top:0">' + L("Photograph a question from any book. You get the steps to solve it and three like it to practise.", "যেকোনো বইয়ের প্রশ্নের ছবি তোলো। সমাধানের ধাপ আর অনুশীলনের জন্য একই রকম তিনটি প্রশ্ন পাবে।") + "</p>" +
      (p.photo ? '<img src="' + p.photo + '" alt="" style="max-width:100%;border-radius:12px;margin-bottom:8px">' : "") +
      '<button class="btn line block" data-a="snapPick">📷 ' + (p.photo ? L("Choose another photo", "অন্য ছবি") : L("Take or choose a photo", "ছবি তোলো বা বেছে নাও")) + "</button>" +
      '<div class="grid2" style="margin-top:10px"><button class="btn' + (p.lang === "en" ? " line" : "") + '" data-a="snapLang" data-l="bn">বাংলায়</button><button class="btn' + (p.lang === "en" ? "" : " line") + '" data-a="snapLang" data-l="en">In English</button></div>' +
      (p.sending ? '<div class="row" style="margin-top:10px"><span class="spin"></span><b>' + L("Sending…", "পাঠানো হচ্ছে…") + "</b></div>" : '<button class="btn block" style="margin-top:10px" data-a="snapSend"' + (p.photo ? "" : " disabled") + ">" + L("Explain it", "ব্যাখ্যা করো") + "</button>") + "</div>";
  } else if (s.status === "pending") html = '<div class="card row"><span class="spin"></span><b>' + L("Reading your question…", "তোমার প্রশ্ন পড়া হচ্ছে…") + "</b></div>";
  else if (s.status === "failed") html = '<div class="card">' + L("We could not read a question in this photo. Try again with the page flat, in good light. It does not count against today's limit.", "এই ছবিতে প্রশ্ন পড়া যায়নি। পাতা সমান রেখে ভালো আলোয় আবার চেষ্টা করো। আজকের সীমায় গণনা হবে না।") + '</div><button class="btn block" data-a="snapNew">' + L("Try again", "আবার চেষ্টা") + "</button>";
  else {
    html = '<div class="card cq">' + (s.chapter ? '<div class="tiny mute">' + esc((s.subject ? (bn() ? s.subject.name_bn : s.subject.name_en) + " · " : "") + s.chapter.number + ". " + s.chapter.name) + "</div>" : "") + "<b>" + esc(s.read || "") + "</b><h3>" + L("Step by step", "ধাপে ধাপে") + "</h3>" + md(s.steps || "") +
      (s.answer ? '<p class="small" style="background:var(--pri-soft);padding:8px;border-radius:10px"><b>' + L("Answer: ", "উত্তর: ") + "</b>" + esc(s.answer) + "</p>" : "") + "</div>";
    html += (s.similar || []).map((it, i) => '<div class="card"><div class="small"><b>' + N(i + 1) + ".</b> " + esc(it.stem) + ' <span class="pill' + (it.unreviewed ? " r" : "") + '">' + (it.unreviewed ? L("AI-made", "এআই-তৈরি") : L("From the bank", "প্রশ্ন ব্যাংক")) + "</span></div>" +
      it.options.map((o, j) => '<button class="btn line block" style="margin-top:6px;text-align:start' + (p.picked && p.picked[i] != null ? (j === it.answer ? ";border-color:var(--pri);background:var(--pri-soft)" : j === p.picked[i] ? ";border-color:var(--red)" : "") : "") + '" data-a="snapTry" data-i="' + i + '" data-j="' + j + '">' + esc(o) + "</button>").join("") +
      (p.picked && p.picked[i] != null && it.explanation ? '<p class="small mute">💡 ' + esc(it.explanation) + "</p>" : "") + "</div>").join("");
    html += '<button class="btn block" data-a="snapNew">📷 ' + L("Snap another", "আরেকটি") + "</button>";
  }
  return { title, nav: false, html, after: () => { if (s && s.status === "pending") setTimeout(snapPoll, 3000); } };
};
async function snapPoll() {
  const cur = stack[stack.length - 1]; if (!cur || cur.v !== "snap" || !cur.p.snap) return;
  const r = await api("GET", "/snaps/" + cur.p.snap.id);
  if (r.status === 200 && r.data && r.data.snap) { cur.p.snap = r.data.snap; render(); }
}
ACT.snapPick = () => { const cur = stack[stack.length - 1]; pickPhoto(d => { if (d && cur.v === "snap") { cur.p.photo = d; render(); } }); };
ACT.snapLang = d => { const cur = stack[stack.length - 1]; cur.p.lang = d.l; render(); };
ACT.snapNew = () => replace("snap", { lang: (stack[stack.length - 1].p || {}).lang });
ACT.snapTry = d => { const cur = stack[stack.length - 1]; cur.p.picked = cur.p.picked || {}; if (cur.p.picked[d.i] == null) { cur.p.picked[d.i] = Number(d.j); render(); } };
ACT.snapSend = async () => {
  const cur = stack[stack.length - 1], p = cur.p; if (!p.photo) return;
  p.sending = true; render();
  const r = await api("POST", "/snaps", { photo: p.photo, language: p.lang || (bn() ? "bn" : "en") });
  p.sending = false;
  if (r.status === 201 && r.data && r.data.snap) { p.snap = r.data.snap; render(); } else { render(); toast(apiErr(r, "photo")); }
};

/* ---------- AI Tutor (separate chats by subject / topic) ---------- */
const curChat = () => S.chats.find(c => c.id === S.chatId) || null;
function newChat(sub, topic, title) {
  const c = { id: "c" + Date.now().toString(36) + Math.floor(Math.random() * 99), title: title || topic || (sub ? sn(sub) : L("New chat", "নতুন চ্যাট")), sub: sub || "", topic: topic || "", msgs: [], t: Date.now(), auto: !title && !topic };
  S.chats.unshift(c); S.chats = S.chats.slice(0, 60); S.chatId = c.id; save(); return c;
}
const chatDate = t => new Date(t).toLocaleString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
VIEWS.tutor = function () {
  const c = curChat();
  const chips = [
    L("Explain Newton's 3rd law with examples", "নিউটনের ৩য় সূত্র উদাহরণসহ বুঝিয়ে দাও"),
    L("Make me a 7-day study routine", "আমার জন্য ৭ দিনের পড়ার রুটিন বানাও"),
    L("Tips to score A+ in MCQ", "MCQ-তে A+ পাওয়ার টিপস দাও"),
    L("How do I solve a creative question?", "সৃজনশীল প্রশ্নের উত্তর কীভাবে লিখব?")
  ];
  let html = "";
  if (!hasAI()) html += '<div class="card"><h2>✨ ' + L("Turn on your AI tutor (free)", "তোমার AI শিক্ষক চালু করো (ফ্রি)") + "</h2>" + keySteps() + '<button class="btn block" style="margin-top:12px" data-a="go" data-v="settings">' + L("Add my key", "কী যোগ করো") + "</button></div>";
  html += '<div class="row" style="margin-bottom:10px;gap:8px"><button class="btn line grow" style="min-height:42px" data-a="openChats">☰ ' + L("All chats", "সব চ্যাট") + " (" + N(S.chats.length) + ')</button><button class="btn ghost grow" style="min-height:42px" data-a="newChatSheet">＋ ' + L("New chat", "নতুন চ্যাট") + "</button></div>";
  if (c && (c.sub || c.topic)) html += '<div class="small mute" style="margin:-2px 2px 10px">' + (c.sub ? esc(sn(c.sub)) : "") + (c.topic && c.topic !== c.title ? " · " + esc(c.topic) : "") + "</div>";
  const msgs = c ? c.msgs : [];
  if (!msgs.length) html += '<div class="empty" style="padding-top:12px"><div class="art">💬</div>' + L("Ask anything from your syllabus — in Bangla, English or Banglish.", "সিলেবাসের যেকোনো প্রশ্ন করো — বাংলা, ইংরেজি বা বাংলিশে।") + '</div><div class="chips" style="justify-content:center;margin-bottom:12px">' + chips.map(x => '<button class="chip" data-a="chatChip">' + esc(x) + "</button>").join("") + "</div>";
  html += '<div id="chat">' + msgs.map((m, i) => m.role === "user" ? '<div class="msg u">' + esc(m.text) + "</div>"
    : '<div class="msg a">' + md(m.text) + (String(m.text).charAt(0) === "⚠" ? "" : '<div class="mact"><button data-a="msgPdf" data-i="' + i + '">📄 PDF</button><button data-a="msgCopy" data-i="' + i + '">⧉ ' + L("Copy", "কপি") + "</button></div>") + "</div>").join("") + (chatBusy ? '<div class="msg a"><span class="spin"></span></div>' : "") + "</div>";
  if (msgs.length > 1) html += '<button class="btn line block" style="margin:4px 0 8px;min-height:42px" data-a="chatPdf">📄 ' + L("Save this whole chat as PDF", "পুরো চ্যাট PDF করো") + "</button>";
  html += '<div class="composer"><textarea class="in grow" id="chatIn" rows="1" placeholder="' + L("Type your question…", "তোমার প্রশ্ন লেখো…") + '"></textarea><button class="btn" data-a="chatSend" aria-label="Send" ' + (chatBusy ? "disabled" : "") + ">➤</button></div>";
  return {
    title: esc(c ? c.title : L("AI Tutor", "AI শিক্ষক")), html,
    after: () => { if (msgs.length) window.scrollTo(0, document.body.scrollHeight); }
  };
};
let chatBusy = false;
ACT.openChats = () => go("chats");
ACT.chatChip = (d, b) => { $("#chatIn").value = b.textContent; ACT.chatSend(); };
ACT.newChatSheet = () => {
  modal('<h2 style="margin:0 0 4px;font-size:19px">' + L("New chat", "নতুন চ্যাট") + '</h2><p class="small mute" style="margin:0 0 10px">' + L("Keep each subject or topic in its own chat.", "প্রতিটি বিষয় বা টপিক আলাদা চ্যাটে রাখো।") + "</p>" +
    '<label class="f" style="margin-top:4px">' + L("Subject", "বিষয়") + '</label><div class="chips" id="ncS"><button class="chip on" data-a="pickChip" data-g="ncS" data-val="">' + L("General", "সাধারণ") + "</button>" + mySubs().map(id => '<button class="chip" data-a="pickChip" data-g="ncS" data-val="' + id + '">' + esc(sn(id)) + "</button>").join("") + "</div>" +
    '<label class="f" for="ncT">' + L("Topic (optional)", "টপিক (ঐচ্ছিক)") + '</label><input class="in" id="ncT" placeholder="' + L("e.g. Vector, Organic chemistry, Routine", "যেমন: ভেক্টর, জৈব রসায়ন, রুটিন") + '">' +
    '<button class="btn block" style="margin-top:14px" data-a="newChatCreate">' + L("Start chat", "চ্যাট শুরু করো") + "</button>");
};
ACT.newChatCreate = () => { const sub = chipVal("ncS") || "", topic = ($("#ncT").value || "").trim(); closeModal(); newChat(sub, topic); tab("tutor"); };
function chatSystem(c) {
  const p = P();
  return "You are 'Prostuti Tutor', a friendly, encouraging expert teacher for a Bangladeshi student preparing for " + (p.exam === "JOB" ? "government job exams (" + ((tgtOf(p) || {}).en || "BCS") + "), following the official BPSC/recruitment syllabus" : p.exam === "ADM" ? "university admission tests" : p.exam + " (" + ((C.GROUPS[p.group] || {}).en || "") + " group, " + (p.version === "en" ? "English" : "Bangla") + " version)") +
    ". Follow the NCTB syllabus." + (c && c.sub ? " This chat is about " + SUB[c.sub].en + (c.topic ? " — " + c.topic : "") + "." : (c && c.topic ? " This chat is about: " + c.topic + "." : "")) +
    " Explain step by step with simple examples. Reply in the same language the student writes in (Bangla, English or Banglish→Bangla)" + (p.version === "en" ? "" : "; for generated study material use Bangla") +
    ". Keep answers clear for a phone screen; use plain text, short paragraphs, headings and simple lists, no tables, no LaTeX (use Unicode like x², √, H₂O). If the question is outside studies, gently guide back to studies.";
}
async function sendChat(text, shown) {
  if (!text || chatBusy) return;
  if (needKey()) return;
  let c = curChat(); if (!c) c = newChat("", "");
  const hist = c.msgs.slice(-12);
  c.msgs.push({ role: "user", text: shown || text, t: Date.now() });
  if (c.auto && c.msgs.filter(m => m.role === "user").length === 1) { c.title = String(shown || text).slice(0, 42); c.auto = false; }
  c.t = Date.now(); chatBusy = true; save(); if (stack[0].v === "tutor") render();
  try {
    const t = await AI.generate({ ...aiKeys(), history: hist, temperature: 0.6, timeout: 45000, system: chatSystem(c), prompt: text });
    c.msgs.push({ role: "model", text: delatex(t), t: Date.now() });
  } catch (e) { c.msgs.push({ role: "model", text: "⚠ " + aiErr(e), t: Date.now() }); }
  chatBusy = false; c.msgs = c.msgs.slice(-80); c.t = Date.now(); save();
  if (stack[0].v === "tutor") render();
}
ACT.chatSend = () => { const inp = $("#chatIn"); const text = (inp && inp.value || "").trim(); if (text) sendChat(text); };
const msgHTML = m => m.role === "user" ? '<div class="box u"><b>' + L("Question", "প্রশ্ন") + ":</b> " + esc(m.text) + "</div>" : '<div class="box">' + md(m.text) + "</div>";
ACT.msgPdf = d => {
  const c = curChat(); if (!c) return; const i = Number(d.i);
  const q = c.msgs.slice(0, i).reverse().find(m => m.role === "user");
  exportPDF(c.title, (q ? msgHTML(q) : "") + msgHTML(c.msgs[i]));
};
ACT.chatPdf = () => { const c = curChat(); if (c) exportPDF(c.title, c.msgs.filter(m => String(m.text).charAt(0) !== "⚠").map(msgHTML).join("")); };
ACT.msgCopy = d => { const c = curChat(); if (c) copyText(c.msgs[Number(d.i)].text); };

VIEWS.chats = function () {
  const list = S.chats.slice().sort((a, b) => b.t - a.t);
  const html = '<button class="btn block" style="margin-bottom:12px" data-a="newChatSheet">＋ ' + L("New chat", "নতুন চ্যাট") + "</button>" +
    (list.length ? '<div class="list">' + list.map(c => '<div class="li" style="padding-inline-end:4px"><button class="t" style="border:0;background:none;text-align:start;padding:0;min-height:44px" data-a="openChat" data-id="' + c.id + '"><b>' + (c.id === S.chatId ? "● " : "") + esc(c.title) + "</b><span>" + (c.sub ? esc(sn(c.sub)) + " · " : "") + N(c.msgs.length) + " " + L("messages", "বার্তা") + " · " + esc(chatDate(c.t)) + '</span></button><button class="iconbtn" data-a="chatMenu" data-id="' + c.id + '" aria-label="More">⋯</button></div>').join("") + "</div>"
      : '<div class="empty"><div class="art">💬</div>' + L("No chats yet.", "এখনো কোনো চ্যাট নেই।") + "</div>");
  return { title: L("Tutor chats", "শিক্ষক চ্যাট"), html };
};
ACT.openChat = d => { S.chatId = d.id; save(); tab("tutor"); };
ACT.chatMenu = d => {
  const c = S.chats.find(x => x.id === d.id); if (!c) return;
  modal('<h2 style="margin:0 0 12px;font-size:19px">' + esc(c.title) + "</h2>" +
    '<label class="f" for="rnT" style="margin-top:0">' + L("Rename", "নাম পরিবর্তন") + '</label><div class="row"><input class="in grow" id="rnT" value="' + esc(c.title) + '"><button class="btn" data-a="chatRename" data-id="' + c.id + '">' + L("Save", "সংরক্ষণ") + "</button></div>" +
    '<div class="grid2" style="margin-top:14px"><button class="btn line" data-a="chatPdfId" data-id="' + c.id + '">📄 PDF</button><button class="btn line" style="color:var(--red)" data-a="chatDelete" data-id="' + c.id + '">🗑 ' + L("Delete", "মুছো") + "</button></div>");
};
ACT.chatRename = d => { const c = S.chats.find(x => x.id === d.id); const v = ($("#rnT").value || "").trim(); if (c && v) { c.title = v.slice(0, 60); c.auto = false; save(); } closeModal(); render(); };
ACT.chatPdfId = d => { closeModal(); const c = S.chats.find(x => x.id === d.id); if (c) exportPDF(c.title, c.msgs.filter(m => String(m.text).charAt(0) !== "⚠").map(msgHTML).join("")); };
ACT.chatDelete = d => { closeModal(); ask(L("Delete this chat?", "চ্যাটটি মুছবে?"), L("This cannot be undone.", "এটি ফেরানো যাবে না।"), L("Delete", "মুছো"), () => { S.chats = S.chats.filter(x => x.id !== d.id); if (S.chatId === d.id) S.chatId = S.chats.length ? S.chats[0].id : null; save(); render(); }, true); };

/* ---------- PDF, copy, files (native bridge on Android, browser fallback) ---------- */
function pdfDoc(title, body) {
  const p = P();
  return '<!DOCTYPE html><html lang="' + (bn() ? "bn" : "en") + '"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>' + esc(title) + "</title><style>" +
    '@page{margin:16mm 14mm}body{font-family:"Hind Siliguri","Noto Sans Bengali","Noto Sans",sans-serif;color:#111;font-size:12pt;line-height:1.6;margin:0}' +
    "h1{font-size:17pt;margin:0 0 2px;color:#0b5d45}h2{font-size:14pt;margin:16px 0 6px}.meta{color:#555;font-size:9.5pt;margin-bottom:14px;border-bottom:2px solid #0b5d45;padding-bottom:6px}" +
    ".q{font-weight:700;margin-top:12px}.box{border:1px solid #d6d6d6;border-radius:8px;padding:9px 12px;margin:8px 0;white-space:pre-wrap;page-break-inside:avoid}.u{background:#eef6f2}" +
    ".ok{color:#0a7a45;font-weight:700}.no{color:#c0262f;text-decoration:line-through}.foot{margin-top:20px;color:#888;font-size:8.5pt;border-top:1px solid #ddd;padding-top:6px}</style></head><body>" +
    "<h1>" + esc(title) + '</h1><div class="meta">' + brandEn("Prostuti") + ' · ' + esc(p.name || "") + " · " + esc(examLabel()) + " · " + esc(new Date().toLocaleDateString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "long", year: "numeric" })) + "</div>" +
    body + '<div class="foot">' + L("Made with Prostuti exam prep. AI content may contain mistakes — check with your textbook.", "Prostuti দিয়ে তৈরি। AI কনটেন্টে ভুল থাকতে পারে — পাঠ্যবই মিলিয়ে নাও।") + "</div></body></html>";
}
function exportPDF(title, body) {
  const html = pdfDoc(title, body);
  const name = (brandEn("Prostuti") + " - " + title).replace(/[\\/:*?"<>|]+/g, " ").slice(0, 80);
  if (window.AndroidBridge && window.AndroidBridge.printHtml) {
    window.AndroidBridge.printHtml(name, html);
    toast(L("Choose “Save as PDF” on the next screen", "পরের স্ক্রিনে “Save as PDF” বেছে নাও"));
    return;
  }
  try {
    const f = document.createElement("iframe");
    f.style.cssText = "position:fixed;right:0;bottom:0;width:0;height:0;border:0";
    document.body.appendChild(f);
    f.contentDocument.open(); f.contentDocument.write(html); f.contentDocument.close();
    setTimeout(() => { try { f.contentWindow.focus(); f.contentWindow.print(); } catch (e) { toast(L("PDF export works in the Android app.", "PDF এক্সপোর্ট অ্যান্ড্রয়েড অ্যাপে কাজ করে।")); } setTimeout(() => f.remove(), 60000); }, 400);
  } catch (e) { toast(L("PDF export works in the Android app.", "PDF এক্সপোর্ট অ্যান্ড্রয়েড অ্যাপে কাজ করে।")); }
}
function copyText(t) {
  const done = () => toast(L("Copied", "কপি হয়েছে"));
  if (window.AndroidBridge && window.AndroidBridge.copyText) { window.AndroidBridge.copyText(String(t)); return done(); }
  try { navigator.clipboard.writeText(String(t)).then(done, () => toast(L("Couldn't copy", "কপি করা যায়নি"))); } catch (e) { toast(L("Couldn't copy", "কপি করা যায়নি")); }
}
window.__fileSaved = ok => toast(ok ? L("Backup saved ✓", "ব্যাকআপ সংরক্ষিত ✓") : L("Backup not saved", "ব্যাকআপ সংরক্ষণ হয়নি"));
window.__fileOpened = b64 => {
  if (!b64) return;
  let text = "";
  try { const bin = atob(b64); const bytes = new Uint8Array(bin.length); for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i); text = new TextDecoder("utf-8").decode(bytes); } catch (e) {}
  restoreFrom(text);
};
function restoreFrom(text) {
  let j = null;
  try { j = JSON.parse(text); } catch (e) {}
  const st = j && j.app === "prostuti" && j.state;
  if (!st || !st.settings || !st.stats) return toast(L("This is not a Prostuti backup file.", "এটি Prostuti ব্যাকআপ ফাইল নয়।"));
  const when = j.t ? new Date(j.t).toLocaleString(bn() ? "bn-BD" : "en-GB") : "";
  ask(L("Restore this backup?", "এই ব্যাকআপ ফেরত আনবে?"), L("From " + when + ". Your current data on this phone will be replaced.", when + " তারিখের। এই ফোনের বর্তমান ডেটা বদলে যাবে।"), L("Restore", "ফেরত আনো"), () => {
    try { localStorage.setItem(SKEY, JSON.stringify(st)); } catch (e) {}
    S = load(); reindex(); stack = []; render(); toast(L("Backup restored ✓", "ব্যাকআপ ফেরত আনা হয়েছে ✓"));
  });
}
ACT.backup = () => {
  const data = JSON.stringify({ app: "prostuti", v: 1, t: Date.now(), state: S });
  const name = "prostuti-backup-" + today() + ".json";
  if (window.AndroidBridge && window.AndroidBridge.saveFile) return window.AndroidBridge.saveFile(name, "application/json", data);
  try { const a = document.createElement("a"); a.href = URL.createObjectURL(new Blob([data], { type: "application/json" })); a.download = name; document.body.appendChild(a); a.click(); a.remove(); window.__fileSaved(true); } catch (e) { window.__fileSaved(false); }
};
ACT.restore = () => {
  if (window.AndroidBridge && window.AndroidBridge.openFile) return window.AndroidBridge.openFile();
  const inp = document.createElement("input"); inp.type = "file"; inp.accept = ".json,application/json";
  inp.onchange = () => { const f = inp.files && inp.files[0]; if (!f) return; const r = new FileReader(); r.onload = () => restoreFrom(String(r.result)); r.readAsText(f); };
  inp.click();
};

/* ---------- Progress ---------- */
VIEWS.progress = function () {
  const subs = mySubs();
  const totalAns = Object.values(S.stats.ans).reduce((s, a) => s + a.c + a.w, 0);
  const totalOk = Object.values(S.stats.ans).reduce((s, a) => s + a.c, 0);
  const days = []; for (let i = 6; i >= 0; i--) { const d = new Date(); d.setDate(d.getDate() - i); const k = d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0") + "-" + String(d.getDate()).padStart(2, "0"); days.push([d, S.stats.days[k] || 0]); }
  const mx = Math.max(S.settings.goal || 30, ...days.map(x => x[1]));
  const weak = weakChapters(6);
  const html =
    '<div class="stat"><div><b>' + N(totalAns) + "</b><span>" + L("answered", "উত্তর") + "</span></div><div><b>" + N(pct(totalOk, totalAns)) + "%</b><span>" + L("accuracy", "সঠিকতা") + "</span></div><div><b>🔥 " + N(streak()) + "</b><span>" + L("day streak", "দিন ধারাবাহিক") + "</span></div></div>" +
    '<div class="card"><h2>' + L("Last 7 days", "গত ৭ দিন") + '</h2><div style="display:grid;grid-template-columns:repeat(7,minmax(0,1fr));gap:6px;align-items:end;height:120px">' +
    days.map(x => '<div style="display:flex;flex-direction:column;align-items:center;gap:4px;height:100%;justify-content:flex-end"><span class="tiny mute">' + (x[1] ? N(x[1]) : "") + '</span><div style="width:100%;max-width:28px;border-radius:6px 6px 2px 2px;background:' + (x[1] >= (S.settings.goal || 30) ? "var(--pri)" : "var(--pri-soft)") + ";height:" + Math.max(4, Math.round((x[1] / mx) * 80)) + 'px"></div><span class="tiny mute">' + esc(x[0].toLocaleDateString(bn() ? "bn-BD" : "en-GB", { weekday: "narrow" })) + "</span></div>").join("") +
    '</div><p class="tiny mute" style="margin:8px 0 0">' + L("Dark bars = daily goal reached", "গাঢ় দাগ = দৈনিক লক্ষ্য পূরণ") + "</p></div>" +
    '<div class="sec">' + L("Subjects", "বিষয়ভিত্তিক") + '</div><div class="card">' + subs.map(s => { const st = subStats(s); return '<div style="margin-bottom:12px"><div class="row small"><span class="grow">' + esc(sn(s)) + "</span><b>" + (st.n ? N(st.p) + "%" : "—") + '</b><span class="mute tiny">' + N(st.n) + '</span></div><div class="bar ' + (st.n && st.p < 50 ? "r" : st.n && st.p < 75 ? "a" : "") + '"><i style="width:' + st.p + '%"></i></div></div>'; }).join("") + "</div>" +
    (weak.length ? '<div class="sec">' + L("Weak chapters", "দুর্বল অধ্যায়") + '</div><div class="list">' + weak.map(w => '<button class="li" data-a="practiceCh" data-s="' + w.s + '" data-c="' + w.c + '"><span class="t"><b>' + esc(SUB[w.s].ch[w.c]) + "</b><span>" + esc(sn(w.s)) + '</span></span><span class="pill r">' + N(w.p) + "%</span></button>").join("") + "</div>" : "") +
    '<div class="sec">' + L("Test history", "টেস্টের ইতিহাস") + "</div>" +
    (S.stats.history.length ? '<div class="list">' + S.stats.history.map((r, i) => '<button class="li" data-a="histOpen" data-i="' + i + '"><span class="t"><b>' + esc(r.title) + "</b><span>" + esc(new Date(r.t).toLocaleString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" })) + '</span></span><span class="pill ' + (pct(r.c, r.n) < 50 ? "r" : "") + '">' + N(r.score) + "/" + N(r.n) + "</span></button>").join("") + "</div>" : '<div class="empty">' + L("Your mock tests will appear here.", "তোমার মডেল টেস্টগুলো এখানে দেখা যাবে।") + "</div>");
  return { title: L("Progress", "অগ্রগতি"), html };
};
ACT.histOpen = d => go("result", { res: S.stats.history[Number(d.i)] });

/* ---------- Admin (local to this phone until the online database is ready) ---------- */
const ADMIN_HASH = "216e64f637484c26738c4aee350e43b1407fbf7def6f253a15baad786703d0b4"; // SHA-256 of salt + password (the password itself is not in the code)
function sha256hex(str) { // small pure-JS SHA-256 (works everywhere, no secure-context needed)
  const K = [0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2];
  const bytes = new TextEncoder().encode(str), l = bytes.length, n = ((l + 9 + 63) >> 6) << 6, m = new Uint8Array(n);
  m.set(bytes); m[l] = 0x80; const bits = l * 8; m[n - 4] = bits >>> 24; m[n - 3] = (bits >>> 16) & 255; m[n - 2] = (bits >>> 8) & 255; m[n - 1] = bits & 255;
  let h = [0x6a09e667,0xbb67ae85,0x3c6ef372,0xa54ff53a,0x510e527f,0x9b05688c,0x1f83d9ab,0x5be0cd19]; const w = new Array(64);
  const r = (x, k) => (x >>> k) | (x << (32 - k));
  for (let o = 0; o < n; o += 64) {
    for (let i = 0; i < 16; i++) w[i] = (m[o + 4 * i] << 24) | (m[o + 4 * i + 1] << 16) | (m[o + 4 * i + 2] << 8) | m[o + 4 * i + 3];
    for (let i = 16; i < 64; i++) { const s0 = r(w[i - 15], 7) ^ r(w[i - 15], 18) ^ (w[i - 15] >>> 3), s1 = r(w[i - 2], 17) ^ r(w[i - 2], 19) ^ (w[i - 2] >>> 10); w[i] = (w[i - 16] + s0 + w[i - 7] + s1) | 0; }
    let [a, b, c, d, e, f, g, hh] = h;
    for (let i = 0; i < 64; i++) {
      const t1 = (hh + (r(e, 6) ^ r(e, 11) ^ r(e, 25)) + ((e & f) ^ (~e & g)) + K[i] + w[i]) | 0, t2 = ((r(a, 2) ^ r(a, 13) ^ r(a, 22)) + ((a & b) ^ (a & c) ^ (b & c))) | 0;
      hh = g; g = f; f = e; e = (d + t1) | 0; d = c; c = b; b = a; a = (t1 + t2) | 0;
    }
    h = [h[0] + a, h[1] + b, h[2] + c, h[3] + d, h[4] + e, h[5] + f, h[6] + g, h[7] + hh].map(x => x | 0);
  }
  return h.map(x => (x >>> 0).toString(16).padStart(8, "0")).join("");
}
const adminHashOf = pw => sha256hex("prostuti-admin-v1:" + pw);
const isAdmin = () => !!(S.admin && S.admin.on);
const SECTORS = () => [].concat(
  ...["SSC", "HSC"].map(ex => Object.keys(C.GROUPS).map(g => ({ exam: ex, group: g, target: "", label: (bn() ? C.EXAMS[ex].bn : C.EXAMS[ex].en) + " · " + (bn() ? C.GROUPS[g].bn : C.GROUPS[g].en) }))),
  ...["ADM", "JOB"].map(ex => Object.entries(C.EXAMS[ex].targets).map(([k, t]) => ({ exam: ex, group: "", target: k, label: (bn() ? t.bn : t.en) }))));
VIEWS.admin = function () {
  if (!isAdmin()) {
    return {
      title: "🔐 " + L("Admin login", "অ্যাডমিন লগইন"), nav: false,
      html: '<div class="card"><p class="small mute" style="margin:0 0 10px">' + L("For the app owner only. Lets you switch between SSC, HSC, every admission unit and every job exam to check content.", "শুধু অ্যাপের মালিকের জন্য। SSC, HSC, সব ভর্তি ইউনিট ও চাকরির পরীক্ষা বদলে কনটেন্ট দেখা যায়।") + "</p>" +
        '<label class="f" for="adPw" style="margin-top:0">' + L("Admin password", "অ্যাডমিন পাসওয়ার্ড") + '</label><input class="in" id="adPw" type="password" autocomplete="current-password">' +
        '<button class="btn block" style="margin-top:12px" data-a="adminLogin">' + L("Log in", "লগইন") + "</button></div>"
    };
  }
  const p = P(), cur = SECTORS().find(x => x.exam === p.exam && (TGT(x.exam) ? x.target === p.target : x.group === p.group));
  const counts = id => { let b = 0, a = 0; BANK.forEach(q => { if (q.s === id) b++; }); S.ai.forEach(q => { if (q.s === id) a++; }); return [b, a]; };
  const html =
    '<div class="card"><div class="small mute">' + L("Now viewing as", "এখন দেখছ") + '</div><b style="font-size:20px">' + esc(cur ? cur.label : examLabel()) + "</b>" +
    (S.admin.real ? '<button class="btn line block" style="margin-top:10px" data-a="adminRestore">↩ ' + L("Back to my own profile", "নিজের প্রোফাইলে ফেরো") + "</button>" : "") + "</div>" +
    '<div class="sec">' + L("Switch sector (one tap)", "সেক্টর বদলাও (এক চাপে)") + "</div>" +
    ["SSC", "HSC", "ADM", "JOB"].map(ex => '<div class="small mute" style="margin:10px 2px 6px">' + (bn() ? C.EXAMS[ex].bn : C.EXAMS[ex].en) + '</div><div class="chips">' +
      SECTORS().map((x, i) => [x, i]).filter(([x]) => x.exam === ex).map(([x, i]) => '<button class="chip ' + (cur === x || (cur && cur.label === x.label) ? "on" : "") + '" data-a="adminSwitch" data-i="' + i + '">' + esc(TGT(ex) ? x.label : (bn() ? C.GROUPS[x.group].bn : C.GROUPS[x.group].en)) + "</button>").join("") + "</div>").join("") +
    '<div class="sec">' + L("Content report — current sector", "কনটেন্ট রিপোর্ট — বর্তমান সেক্টর") + '</div><div class="card"><table style="width:100%;border-collapse:collapse;font-size:14px"><thead><tr><th style="text-align:start;padding:6px 0">' + L("Subject", "বিষয়") + '</th><th style="text-align:end">' + L("Built-in", "বিল্ট-ইন") + '</th><th style="text-align:end">AI</th><th style="text-align:end">' + L("Chapters", "অধ্যায়") + "</th></tr></thead><tbody>" +
    mySubs().map(id => { const [b, a] = counts(id); return '<tr style="border-top:1px solid var(--line)"><td style="padding:7px 0">' + esc(sn(id)) + '</td><td style="text-align:end">' + N(b) + '</td><td style="text-align:end">' + N(a) + '</td><td style="text-align:end">' + N(SUB[id].ch.length) + "</td></tr>"; }).join("") +
    '</tbody></table><p class="tiny mute" style="margin:8px 0 0">' + L("Total in app: ", "অ্যাপে মোট: ") + N(BANK.length) + " " + L("built-in", "বিল্ট-ইন") + " + " + N(S.ai.length) + " AI</p></div>" +
    '<div class="sec">' + L("Reported questions", "রিপোর্ট করা প্রশ্ন") + " (" + N(S.reported.length) + ')</div>' +
    (S.reported.length ? '<div class="list">' + S.reported.slice(0, 50).map(id => { const q = BYID[id]; return q ? '<div class="li"><span class="t"><b>' + esc(q.q) + "</b><span>" + esc(sn(q.s)) + " · " + (q.src === "ai" ? "AI" : L("built-in", "বিল্ট-ইন")) + " · ✓ " + esc(q.o[q.a]) + '</span></span><button class="btn line" style="min-height:38px" data-a="adminUnreport" data-id="' + id + '">' + L("Restore", "ফেরত") + "</button></div>" : ""; }).join("") + "</div>" : '<p class="small mute" style="margin:0 2px 12px">' + L("None yet.", "এখনো নেই।") + "</p>") +
    '<div class="card"><h2>' + L("Change admin password (this phone)", "অ্যাডমিন পাসওয়ার্ড বদলাও (এই ফোনে)") + '</h2><input class="in" id="adNew" type="password" autocomplete="new-password" placeholder="' + L("New password (min 8 characters)", "নতুন পাসওয়ার্ড (কমপক্ষে ৮ অক্ষর)") + '"><button class="btn line block" style="margin-top:10px" data-a="adminChange">' + L("Save new password", "নতুন পাসওয়ার্ড সংরক্ষণ") + "</button></div>" +
    '<button class="btn line block" style="color:var(--red)" data-a="adminLogout">' + L("Log out of admin", "অ্যাডমিন থেকে লগআউট") + "</button>";
  return { title: "🔐 " + L("Admin", "অ্যাডমিন"), html, nav: false };
};
ACT.adminUnreport = d => { S.reported = S.reported.filter(i => i !== d.id); save(); render(); };
ACT.adminLogin = () => {
  const pw = ($("#adPw").value || "");
  const ok = adminHashOf(pw) === (S.admin.hash || ADMIN_HASH);
  if (!ok) { $("#adPw").value = ""; return toast(L("Wrong password", "ভুল পাসওয়ার্ড")); }
  S.admin.on = true; save(); render(); toast(L("Admin mode on", "অ্যাডমিন মোড চালু"));
};
ACT.adminSwitch = d => {
  const x = SECTORS()[Number(d.i)]; if (!x) return;
  if (!S.admin.real) S.admin.real = Object.assign({}, S.profile);
  S.profile = Object.assign({}, S.profile, { exam: x.exam, group: x.group, target: x.target });
  S.settings.examDate = ""; mockCfg = null; save(); render(); toast(L("Now viewing: ", "এখন দেখছ: ") + x.label);
};
ACT.adminRestore = () => { if (S.admin.real) { S.profile = S.admin.real; S.admin.real = null; S.settings.examDate = ""; mockCfg = null; save(); render(); toast(L("Back to your profile", "নিজের প্রোফাইলে ফিরেছ")); } };
ACT.adminChange = () => { const v = $("#adNew").value || ""; if (v.length < 8) return toast(L("Use at least 8 characters", "কমপক্ষে ৮ অক্ষর দাও")); S.admin.hash = adminHashOf(v); save(); $("#adNew").value = ""; toast(L("Admin password changed on this phone", "এই ফোনে অ্যাডমিন পাসওয়ার্ড বদলানো হয়েছে")); };
ACT.adminLogout = () => { ACT.adminRestore(); S.admin.on = false; save(); stack = [{ v: "home", p: {} }]; render(); toast(L("Logged out of admin", "অ্যাডমিন থেকে লগআউট")); };

/* ---------- Settings ---------- */
VIEWS.settings = function () {
  const st = S.settings, p = P();
  const aiCount = S.ai.length;
  const html =
    '<div class="card"><div class="row"><div class="grow"><b>' + esc(p.name || L("Student", "শিক্ষার্থী")) + '</b><div class="small mute">' + esc(examLabel()) + (p.board && !TGT(p.exam) ? " · " + esc(p.board) : "") + " · " + (p.version === "en" ? "English Version" : "বাংলা ভার্সন") + '</div></div><button class="btn ghost" data-a="editProfile">' + L("Edit", "সম্পাদনা") + "</button></div></div>" +
    (serverUrl() || !window.AndroidBridge ? '<button class="card row" style="width:100%;text-align:start" data-a="toAccount"><span class="grow"><b>' + L("Prostuti account", "প্রস্তুতি অ্যাকাউন্ট") + '</b><span class="small mute" style="display:block">' + (S.acct ? L("Signed in · last synced ", "সাইন ইন · শেষ সিঙ্ক ") + esc(agoText(S.lastSync)) : L("Sign in to sync progress and join live exams", "অগ্রগতি সিঙ্ক ও লাইভ পরীক্ষার জন্য সাইন ইন করো")) + '</span></span><span style="color:var(--pri);font-weight:600">›</span></button>' : "") +
    '<button class="card row" style="width:100%;text-align:start" data-a="go" data-v="profiles"><span class="grow"><b>' + L("Profiles on this phone", "এই ফোনের প্রোফাইল") + '</b><span class="small mute" style="display:block">' + (PROFS.list.length > 1 ? N(PROFS.list.length) + " " + L("profiles · switch with a PIN", "টি প্রোফাইল · পিন দিয়ে বদলাও") : L("Share this phone with a brother or sister", "ভাই-বোনের সঙ্গে এই ফোন ভাগ করো")) + '</span></span><span>›</span></button>' +
    (serverUrl() ? '<button class="card row" style="width:100%;text-align:start" data-a="go" data-v="support"><span class="grow"><b>' + L("Help & report a problem", "সাহায্য ও সমস্যা জানাও") + '</b><span class="small mute" style="display:block">' + L("Answers, and a message to the Prostuti team", "উত্তর, আর প্রস্তুতি টিমকে বার্তা") + "</span></span><span>›</span></button>" : "") +
    '<div class="card"><h2>' + L("Preferences", "পছন্দ") + "</h2>" +
    '<label class="f">' + L("App language", "অ্যাপের ভাষা") + '</label><div class="chips"><button class="chip ' + (!bn() ? "on" : "") + '" data-a="setS" data-k="lang" data-val="en">English</button><button class="chip ' + (bn() ? "on" : "") + '" data-a="setS" data-k="lang" data-val="bn">বাংলা</button></div>' +
    '<label class="f">' + L("Theme", "থিম") + '</label><div class="chips">' + [["system", L("Auto", "স্বয়ংক্রিয়")], ["light", L("Light", "লাইট")], ["dark", L("Dark", "ডার্ক")]].map(x => '<button class="chip ' + (st.theme === x[0] ? "on" : "") + '" data-a="setS" data-k="theme" data-val="' + x[0] + '">' + x[1] + "</button>").join("") + "</div>" +
    '<label class="f">' + L("App colour", "অ্যাপের রং") + '</label><div class="chips">' + [["green", L("Green", "সবুজ"), "#0b5d45"], ["blue", L("Blue", "নীল"), "#1a5fd0"], ["purple", L("Purple", "বেগুনি"), "#5b34a8"]].map(x => '<button class="chip ' + ((st.color || "green") === x[0] ? "on" : "") + '" data-a="setS" data-k="color" data-val="' + x[0] + '"><span aria-hidden="true" style="display:inline-block;width:12px;height:12px;border-radius:50%;background:' + x[2] + ';margin-inline-end:6px;vertical-align:-1px;border:1.5px solid #fff"></span>' + x[1] + "</button>").join("") + "</div>" +
    '<label class="f" for="sGoal">' + L("Daily goal (questions)", "দৈনিক লক্ষ্য (প্রশ্ন)") + '</label><select class="in" id="sGoal" data-ch="goal">' + [10, 20, 30, 50, 75, 100].map(x => "<option " + (x === st.goal ? "selected" : "") + ' value="' + x + '">' + N(x) + "</option>").join("") + "</select>" +
    '<label class="f" for="sDate">' + L("Exam start date", "পরীক্ষা শুরুর তারিখ") + '</label><input class="in" type="date" id="sDate" data-ch="examDate" value="' + esc(examDate()) + '">' +
    '<p class="tiny mute" style="margin:6px 0 0">' + L("Prefilled with the announced 2027 start date — change it if the board reschedules.", "২০২৭ সালের ঘোষিত শুরুর তারিখ দেওয়া আছে — বোর্ড পরিবর্তন করলে বদলে নাও।") + "</p></div>" +
    '<div class="card"><h2>✨ ' + L("AI (free)", "AI (ফ্রি)") + "</h2>" + keySteps() +
    '<label class="f" for="sGroq">' + L("Groq API key", "Groq API কী") + '</label><input class="in" id="sGroq" type="password" autocomplete="off" spellcheck="false" placeholder="gsk_…" value="' + esc(st.groqKey) + '">' +
    '<label class="f" for="sKey">' + L("Google Gemini API key (optional backup)", "Google Gemini API কী (ঐচ্ছিক ব্যাকআপ)") + '</label><input class="in" id="sKey" type="password" autocomplete="off" spellcheck="false" placeholder="AIza…" value="' + esc(st.apiKey) + '">' +
    '<div class="grid2" style="margin-top:10px"><button class="btn" data-a="saveKey">' + L("Save keys", "কী সংরক্ষণ") + '</button><button class="btn line" data-a="testKey">' + L("Test", "পরীক্ষা") + "</button></div>" +
    '<div class="tiny mute" id="keyMsg" style="margin:8px 0 0;white-space:pre-line">' + L("The app uses Groq first, then Gemini, and switches automatically if one is busy.", "অ্যাপ প্রথমে Groq, তারপর Gemini ব্যবহার করে; একটি ব্যস্ত থাকলে নিজে থেকে অন্যটিতে যায়।") + "</div>" +
    '<p class="tiny mute" style="margin:6px 0 0">' + L("Your keys stay on this phone and are sent only to Groq / Google.", "তোমার কী শুধু এই ফোনে থাকে এবং শুধু Groq / Google-এ পাঠানো হয়।") + "</p></div>" +
    '<div class="card"><h2>' + L("Data", "ডেটা") + '</h2><p class="small mute" style="margin:0 0 10px">' + N(BANK.length) + " " + L("built-in questions", "বিল্ট-ইন প্রশ্ন") + " · " + (SRVQ.length ? N(SRVQ.length) + " " + L("new from Prostuti", "নতুন প্রস্তুতি থেকে") + " · " : "") + N(aiCount) + " " + L("saved AI questions", "সংরক্ষিত AI প্রশ্ন") + "</p>" +
    '<div class="grid2" style="margin-bottom:8px"><button class="btn" data-a="backup">💾 ' + L("Backup to file", "ফাইলে ব্যাকআপ") + '</button><button class="btn ghost" data-a="restore">📂 ' + L("Restore backup", "ব্যাকআপ ফেরত") + "</button></div>" +
    '<p class="tiny mute" style="margin:0 0 12px">' + L("The backup file keeps your profile, progress, bookmarks, chats and AI keys — keep it private. Use it if you ever reinstall the app or change phones.", "ব্যাকআপ ফাইলে প্রোফাইল, অগ্রগতি, বুকমার্ক, চ্যাট ও AI কী থাকে — গোপন রাখো। অ্যাপ আবার ইনস্টল বা ফোন বদলালে এটি ব্যবহার করো।") + "</p>" +
    '<div class="grid2"><button class="btn line" data-a="clearAI" ' + (aiCount ? "" : "disabled") + ">" + L("Delete AI questions", "AI প্রশ্ন মুছো") + '</button><button class="btn line" style="color:var(--red)" data-a="resetAll">' + L("Reset everything", "সব রিসেট") + "</button></div></div>" +
    '<button class="btn line block" style="margin-bottom:12px" data-a="go" data-v="admin">🔐 ' + (isAdmin() ? L("Admin panel", "অ্যাডমিন প্যানেল") : L("Admin login", "অ্যাডমিন লগইন")) + "</button>" +
    (serverUrl() ? '<p class="tiny" style="text-align:center"><button class="linkbtn" data-a="acPrivacy">' + L("Privacy policy", "গোপনীয়তা নীতি") + '</button> · <button class="linkbtn" data-a="acWeb" data-p="/terms">' + L("Terms", "শর্তাবলি") + '</button> · <button class="linkbtn" data-a="acWeb" data-p="/profile#your-data">' + L("Download or delete my account data", "অ্যাকাউন্টের তথ্য ডাউনলোড বা মুছুন") + "</button></p>" : "") +
    '<p class="tiny mute" style="text-align:center">Prostuti v2.0 · ' + L("Built-in questions follow the NCTB syllabus; AI questions may occasionally contain mistakes — check with your textbook.", "বিল্ট-ইন প্রশ্ন NCTB সিলেবাস অনুযায়ী; AI প্রশ্নে মাঝে মাঝে ভুল থাকতে পারে — পাঠ্যবই মিলিয়ে নাও।") + "</p>";
  return {
    title: L("Settings", "সেটিংস"), html, nav: false,
    after: () => document.querySelectorAll("[data-ch]").forEach(el => el.addEventListener("change", () => { S.settings[el.dataset.ch] = el.dataset.ch === "goal" ? Number(el.value) : el.value; save(); toast(L("Saved", "সংরক্ষিত")); }))
  };
};
/* ---- profiles on this phone: the "who is studying?" lock, switching with a PIN, adding and removing ---- */
const profName = x => x.name || (x.id === PROFS.cur && P().name) || L("Student", "শিক্ষার্থী");
function openProfile(id) {
  PROFS.cur = id; saveProfiles();
  try { sessionStorage.setItem(UNLOCK_KEY, id); } catch (e) {}
  location.reload();
}
function pinField(id, label) {
  return '<label class="f" for="' + id + '">' + label + '</label><input class="in" id="' + id + '" type="password" inputmode="numeric" pattern="[0-9]*" maxlength="4" autocomplete="off" placeholder="••••">';
}
const pinOf = id => (($("#" + id) || {}).value || "").replace(/\D/g, "");
VIEWS.who = function (p) {
  const html = '<div class="card"><h2>' + L("Who is studying?", "কে পড়ছে?") + '</h2><p class="small mute" style="margin:0 0 10px">' +
    L("Each person on this phone has their own progress. Pick yours and enter your PIN.", "এই ফোনে প্রত্যেকের নিজের অগ্রগতি আছে। তোমারটি বেছে নিয়ে পিন দাও।") + "</p>" +
    PROFS.list.map(x => '<button class="card row" style="width:100%;text-align:start" data-a="whoPick" data-id="' + esc(x.id) + '"><span style="font-size:22px" aria-hidden="true">👤</span><span class="grow"><b>' + esc(profName(x)) + "</b></span>" + (p.id === x.id ? "" : "<span>›</span>") + "</button>" +
      (p.id === x.id ? '<div class="card">' + (x.pin ? pinField("whoPin", L("4-digit PIN", "৪ সংখ্যার পিন")) : '<p class="small mute">' + L("This profile has no PIN yet.", "এই প্রোফাইলে এখনো পিন নেই।") + "</p>") +
        '<div class="small" id="whoErr" style="color:var(--red);min-height:1.2em"></div><button class="btn block" data-a="whoOpen" data-id="' + esc(x.id) + '">' + L("Open", "খোলো") + "</button></div>" : "")).join("") + "</div>";
  return { title: L("Prostuti", "প্রস্তুতি"), html, nav: false, after: () => { const i = $("#whoPin"); if (i) i.focus(); } };
};
ACT.whoPick = d => { stack = [{ v: "who", p: { id: d.id } }]; render(); };
ACT.whoOpen = d => {
  const x = PROFS.list.find(y => y.id === d.id); if (!x) return;
  if (x.pin && pinHash(x.id, pinOf("whoPin")) !== x.pin) { $("#whoErr").textContent = L("Wrong PIN. Try again.", "ভুল পিন। আবার চেষ্টা করো।"); return; }
  openProfile(x.id);
};
VIEWS.profiles = function () {
  const me = PROFS.list.find(x => x.id === PROFS.cur);
  const html = '<div class="card"><h2>' + L("Profiles on this phone", "এই ফোনের প্রোফাইল") + '</h2><p class="small mute" style="margin:0 0 10px">' +
    L("Brothers, sisters or friends can share this phone. Each profile keeps its own progress, bookmarks and sign-in, and opens with its own 4-digit PIN.", "ভাই-বোন বা বন্ধুরা এই ফোন ভাগ করে ব্যবহার করতে পারে। প্রতিটি প্রোফাইলের নিজের অগ্রগতি, বুকমার্ক ও সাইন ইন থাকে, আর নিজের ৪ সংখ্যার পিন দিয়ে খোলে।") + "</p>" +
    PROFS.list.map(x => '<div class="row" style="padding:8px 0;border-top:1px solid var(--line)"><span class="grow"><b>' + esc(profName(x)) + "</b>" + (x.id === PROFS.cur ? ' <span class="small mute">· ' + L("you", "তুমি") + "</span>" : "") + (x.pin ? "" : ' <span class="small mute">· ' + L("no PIN", "পিন নেই") + "</span>") + "</span>" +
      (x.id === PROFS.cur ? "" : '<button class="btn ghost" data-a="profSwitch">' + L("Switch", "বদলাও") + '</button><button class="btn line" style="color:var(--red);margin-inline-start:6px" data-a="profRemove" data-id="' + esc(x.id) + '">' + L("Remove", "সরাও") + "</button>") + "</div>").join("") + "</div>" +
    '<div class="card"><h2>' + (me.pin ? L("Change your PIN", "তোমার পিন বদলাও") : L("Set your PIN", "তোমার পিন দাও")) + "</h2>" +
    (me.pin ? pinField("pfOld", L("Current PIN", "বর্তমান পিন")) : "") + pinField("pfNew", L("New 4-digit PIN", "নতুন ৪ সংখ্যার পিন")) +
    '<div class="small" id="pfErr" style="color:var(--red);min-height:1.2em"></div><button class="btn block" data-a="profPin">' + L("Save PIN", "পিন সংরক্ষণ") + "</button></div>" +
    '<div class="card"><h2>' + L("Add a profile", "প্রোফাইল যোগ করো") + "</h2>" +
    '<label class="f" for="pfName">' + L("Name", "নাম") + '</label><input class="in" id="pfName" maxlength="60" autocomplete="off">' +
    pinField("pfAddPin", L("Their 4-digit PIN", "তার ৪ সংখ্যার পিন")) +
    (me.pin ? "" : pinField("pfMine", L("Your own PIN first, so others cannot open your profile", "আগে তোমার নিজের পিন, যাতে অন্যরা তোমার প্রোফাইল খুলতে না পারে"))) +
    '<div class="small" id="pfAddErr" style="color:var(--red);min-height:1.2em"></div><button class="btn block" data-a="profAdd">' + L("Add and open", "যোগ করে খোলো") + "</button></div>";
  return { title: L("Profiles", "প্রোফাইল"), html, nav: false };
};
ACT.profSwitch = () => { try { sessionStorage.removeItem(UNLOCK_KEY); } catch (e) {} location.reload(); };
ACT.profPin = () => {
  const me = PROFS.list.find(x => x.id === PROFS.cur), err = $("#pfErr");
  if (me.pin && pinHash(me.id, pinOf("pfOld")) !== me.pin) { err.textContent = L("Your current PIN is wrong.", "বর্তমান পিন ভুল।"); return; }
  const pin = pinOf("pfNew");
  if (pin.length !== 4) { err.textContent = L("Enter 4 digits.", "৪টি সংখ্যা দাও।"); return; }
  me.pin = pinHash(me.id, pin); me.name = P().name || me.name; saveProfiles(); render(); toast(L("PIN saved ✓", "পিন সংরক্ষিত ✓"));
};
ACT.profAdd = () => {
  const me = PROFS.list.find(x => x.id === PROFS.cur), err = $("#pfAddErr");
  const name = ($("#pfName").value || "").trim(), pin = pinOf("pfAddPin");
  if (!name) { err.textContent = L("Enter a name.", "একটি নাম দাও।"); return; }
  if (pin.length !== 4) { err.textContent = L("Enter a 4-digit PIN for the new profile.", "নতুন প্রোফাইলের জন্য ৪ সংখ্যার পিন দাও।"); return; }
  if (!me.pin) {
    const mine = pinOf("pfMine");
    if (mine.length !== 4) { err.textContent = L("Set your own 4-digit PIN first.", "আগে তোমার নিজের ৪ সংখ্যার পিন দাও।"); return; }
    me.pin = pinHash(me.id, mine);
  }
  if (PROFS.list.length >= 6) { err.textContent = L("A phone can hold up to 6 profiles.", "একটি ফোনে সর্বোচ্চ ৬টি প্রোফাইল রাখা যায়।"); return; }
  me.name = P().name || me.name;
  const id = "p" + Date.now().toString(36);
  PROFS.list.push({ id, name, pin: pinHash(id, pin) });
  // The new profile starts fresh, with this phone's language and the name already filled in.
  const fresh = defaults(); fresh.settings.lang = S.settings.lang; fresh.draftName = name;
  try { localStorage.setItem(profKey(id), JSON.stringify(fresh)); } catch (e) {}
  openProfile(id);
};
ACT.profRemove = d => {
  const x = PROFS.list.find(y => y.id === d.id); if (!x) return;
  modal('<h2 style="margin:0 0 6px;font-size:19px">' + esc(L("Remove " + profName(x) + "?", profName(x) + " সরাবে?")) + '</h2><p class="mute" style="margin:0 0 8px">' +
    L("Their progress on this phone will be erased. Answers already synced stay in their account.", "এই ফোন থেকে তার অগ্রগতি মুছে যাবে। আগে সিঙ্ক হওয়া উত্তর তার অ্যাকাউন্টে থাকবে।") + "</p>" +
    (x.pin ? pinField("rmPin", L("Their PIN", "তার পিন")) : "") + '<div class="small" id="rmErr" style="color:var(--red);min-height:1.2em"></div>' +
    '<div class="row"><button class="btn line grow" data-a="closeModal">' + L("Cancel", "বাতিল") + '</button><button class="btn grow red" id="rmOk">' + L("Remove", "সরাও") + "</button></div>");
  $("#rmOk").onclick = () => {
    if (x.pin && pinHash(x.id, pinOf("rmPin")) !== x.pin) { $("#rmErr").textContent = L("Wrong PIN.", "ভুল পিন।"); return; }
    closeModal();
    PROFS.list = PROFS.list.filter(y => y.id !== x.id); saveProfiles();
    try { localStorage.removeItem(profKey(x.id)); } catch (e) {}
    render(); toast(L("Profile removed", "প্রোফাইল সরানো হয়েছে"));
  };
};
/* ---- help and problem reports: articles from the server, tickets sent with the app version and screen ---- */
let supportCache = null, helpCache = null;
const APP_VERSION = "2.0";
VIEWS.support = function () {
  const title = L("Help & report a problem", "সাহায্য ও সমস্যা জানাও");
  const offline = typeof navigator !== "undefined" && navigator.onLine === false;
  const help = helpCache, sup = supportCache;
  const articles = help == null ? '<div class="empty"><span class="spin"></span></div>'
    : help.error ? '<p class="small mute">' + esc(help.error) + "</p>"
    : !help.length ? '<p class="small mute">' + L("No help articles yet.", "এখনো কোনো সাহায্য নিবন্ধ নেই।") + "</p>"
    : help.map(a => '<details class="card"><summary><b>' + esc(bn() ? a.title_bn : a.title_en) + '</b></summary><p class="small" style="white-space:pre-line;margin:8px 0 0">' + esc(bn() ? a.body_bn : a.body_en) + "</p></details>").join("");
  const cats = (sup && sup.categories) || [], cat = stack[stack.length - 1].p.cat; // a warning that AI does not work opens this with "ai"
  const status = t => t.status === "waiting" ? '<span class="pill">' + L("Replied", "উত্তর এসেছে") + "</span>" : t.status === "closed" ? '<span class="pill">' + L("Closed", "বন্ধ") + "</span>" : '<span class="pill a">' + L("Waiting", "অপেক্ষায়") + "</span>";
  const tickets = !S.acct ? '<div class="empty"><div class="art">💬</div>' + L("Sign in to send a problem report and see replies.", "সমস্যা জানাতে ও উত্তর দেখতে সাইন ইন করো।") + '<p><button class="btn" data-a="toAccount">' + L("Sign in", "সাইন ইন") + '</button></p><button class="linkbtn" data-a="acWeb" data-p="/contact">' + L("Can't sign in? Contact us", "সাইন ইন করতে পারছ না? যোগাযোগ করো") + "</button></div>"
    : sup == null ? '<div class="empty"><span class="spin"></span></div>'
    : sup.error ? '<p class="small mute">' + esc(sup.error) + "</p>"
    : (!sup.open ? '<div class="card small">' + L("Support is not taking new messages right now. Please try again later.", "সাপোর্ট এখন নতুন মেসেজ নিচ্ছে না। পরে আবার চেষ্টা করো।") + "</div>" : '<div class="card"><h2>' + L("Report a problem", "সমস্যা জানাও") + "</h2>" +
      '<label class="f" for="tCat">' + L("What is it about?", "কী নিয়ে?") + '</label><select class="in" id="tCat"><option value="">' + L("Pick one", "একটি বেছে নাও") + "</option>" + cats.map(c => '<option value="' + esc(c.key) + '"' + (c.key === cat ? " selected" : "") + ">" + esc(bn() ? c.bn : c.en) + "</option>").join("") + "</select>" +
      '<label class="f" for="tMsg">' + L("What happened?", "কী হয়েছে?") + '</label><textarea class="in" id="tMsg" rows="4" maxlength="3000"></textarea>' +
      '<button class="btn block" style="margin-top:10px" data-a="tSend">' + L("Send", "পাঠাও") + "</button></div>") +
      (sup.tickets.length ? "<h2>" + L("Your reports", "তোমার রিপোর্ট") + "</h2>" : "") +
      sup.tickets.map(t => '<div class="card"><div class="row" style="align-items:flex-start"><span class="grow small mute">' + esc(new Date(t.created_at).toLocaleDateString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "short" })) + "</span>" + status(t) + '</div><p class="small" style="white-space:pre-line;margin:6px 0">' + esc(t.message) + "</p>" +
        (t.messages || []).map(m => '<div class="small" style="white-space:pre-line;padding:8px;border-radius:10px;margin-top:6px;background:' + (m.from_staff ? "var(--soft, #e6f2ee)" : "transparent") + '"><b class="tiny">' + (m.from_staff ? L("Prostuti team", "প্রস্তুতি টিম") : L("You", "তুমি")) + "</b><br>" + esc(m.body) + "</div>").join("") +
        (t.status !== "closed" ? '<div class="row" style="margin-top:8px"><input class="in grow" id="tRe' + t.id + '" placeholder="' + esc(L("Write a reply", "উত্তর লেখো")) + '"><button class="btn line" data-a="tReply" data-id="' + t.id + '">' + L("Reply", "উত্তর") + "</button></div>" : "") + "</div>").join("");
  const html = (offline ? '<div class="card small">' + L("You're offline. Help and reports need internet; practice still works.", "তুমি অফলাইনে আছ। সাহায্য ও রিপোর্টের জন্য ইন্টারনেট লাগবে; অনুশীলন চলবে।") + "</div>" : "") +
    "<h2>" + L("Help", "সাহায্য") + "</h2>" + articles + tickets;
  return {
    title, nav: false, html,
    after: () => {
      const rerender = () => { const cur = stack[stack.length - 1]; if (cur && cur.v === "support") render(); };
      if (help == null) api("GET", "/help").then(r => { helpCache = r.status === 200 && r.data ? (r.data.articles || []) : Object.assign([], { error: apiErr(r) }); rerender(); });
      if (S.acct && sup == null) api("GET", "/support").then(r => { supportCache = r.status === 200 && r.data ? { tickets: r.data.tickets || [], categories: r.data.categories || [], open: r.data.open !== false } : { error: apiErr(r) }; rerender(); });
    }
  };
};
ACT.tSend = async () => {
  const category = $("#tCat").value, message = $("#tMsg").value.trim();
  if (!category) return toast(L("Pick what it is about", "কী নিয়ে তা বেছে নাও"));
  if (message.length < 5) return toast(L("Write a few words about the problem", "সমস্যাটা নিয়ে কয়েকটি কথা লেখো"));
  const from = stack.length > 1 ? stack[stack.length - 2].v : "";
  const r = await api("POST", "/support", { category, message, page: from ? "app:" + from : "app:settings", app_version: (NB ? "android " : "web ") + APP_VERSION });
  if (r.status !== 201) return toast(apiErr(r, "message"));
  toast(L("Sent. We will reply here.", "পাঠানো হয়েছে। আমরা এখানেই উত্তর দেব।"));
  supportCache = null; delete stack[stack.length - 1].p.cat; render();
};
ACT.tReply = async d => {
  const el = $("#tRe" + d.id), body = el ? el.value.trim() : "";
  if (!body) return;
  const r = await api("POST", "/support/" + d.id + "/replies", { body });
  if (r.status !== 201) return toast(apiErr(r, "body"));
  supportCache = null; render();
};
ACT.setS = d => { S.settings[d.k] = d.val; save(); render(); };
ACT.editProfile = () => { draft = Object.assign({}, S.profile); go("onboard", { step: 1 }); };
ACT.saveKey = () => {
  const g = $("#sGroq").value.trim(), k = $("#sKey").value.trim();
  if (g !== S.settings.groqKey) S.settings.groqModel = "";
  if (k !== S.settings.apiKey) S.settings.model = "";
  S.settings.groqKey = g; S.settings.apiKey = k; save(); toast(L("Keys saved", "কী সংরক্ষিত"));
};
ACT.testKey = async () => {
  ACT.saveKey(); if (!hasAI()) return toast(L("Paste a key first", "আগে একটি কী পেস্ট করো"));
  const m = $("#keyMsg"); m.innerHTML = '<span class="spin" style="width:14px;height:14px;border-width:2px;vertical-align:middle"></span> ' + L("Testing…", "পরীক্ষা হচ্ছে…");
  const one = async (name, opts) => {
    const t0 = Date.now();
    try {
      await AI.generate(Object.assign({ prompt: "Reply with just: OK", temperature: 0, timeout: 20000, onModel: saveModel }, opts));
      const model = name === "Groq" ? S.settings.groqModel : S.settings.model;
      return "✓ " + name + ": " + L("working", "কাজ করছে") + " (" + ((Date.now() - t0) / 1000).toFixed(1) + "s" + (model ? ", " + model : "") + ")";
    } catch (e) { return "✗ " + name + ": " + aiErr(e); }
  };
  const lines = [];
  if (groqKey()) lines.push(await one("Groq", { groqKey: groqKey(), groqModel: S.settings.groqModel }));
  if (apiKey()) lines.push(await one("Gemini", { key: apiKey(), model: S.settings.model }));
  m.textContent = lines.join("\n");
};
ACT.clearAI = () => ask(L("Delete saved AI questions?", "সংরক্ষিত AI প্রশ্ন মুছবে?"), L("Built-in questions and your scores stay.", "বিল্ট-ইন প্রশ্ন ও স্কোর থাকবে।"), L("Delete", "মুছো"), () => {
  const ids = new Set(S.ai.map(q => q.id)); S.ai = []; S.bm = S.bm.filter(i => !ids.has(i)); S.mis = S.mis.filter(i => !ids.has(i)); reindex(); save(); render();
}, true);
ACT.resetAll = () => ask(L("Reset everything?", "সব রিসেট করবে?"), L("Profile, progress, bookmarks and AI questions will be erased. This cannot be undone.", "প্রোফাইল, অগ্রগতি, বুকমার্ক ও AI প্রশ্ন মুছে যাবে। এটি ফেরানো যাবে না।"), L("Reset", "রিসেট"), () => {
  S = defaults(); save(); reindex(); stack = []; render();
}, true);

/* =================================================================
   PROSTUTI SERVER: question packs, account, sync, notices, live exams
   The app works fully offline; the server adds new questions, keeps progress the same on every phone and runs
   live exams. Every call fails quietly when offline and is retried at the next sync.
   ================================================================= */
const NB = window.AndroidBridge;
function serverUrl() {
  let u = "";
  if (NB && NB.serverUrl) { try { u = NB.serverUrl(); } catch (e) { u = ""; } } // the APK only talks to the server it was built for
  else u = S.settings.server || CFG.server || "";
  return String(u || "").trim().replace(/\/+$/, "");
}
async function api(method, path, body, ms) {
  const base = serverUrl(); if (!base) return { status: 0, data: null };
  const r = await AI.http(method, base + "/api/v1" + path, (S.acct && S.acct.token) || "", body ? JSON.stringify(body) : "", ms || 30000);
  let data = null;
  try { data = r.text ? JSON.parse(r.text) : null; } catch (e) { data = null; }
  if (r.status === 401 && S.acct && path.indexOf("/auth/") !== 0) { S.acct = null; save(); toast(L("Signed out — please sign in again", "সাইন আউট হয়ে গেছে — আবার সাইন ইন করো")); }
  return { status: r.status, data };
}
// The server's messages hold both languages, "English · বাংলা": show the student's half.
function half(text) {
  const parts = text.split(" · "), at = parts.findIndex(x => /[\u0980-\u09ff]/.test(x));
  return at < 1 ? text : (bn() ? parts.slice(at) : parts.slice(0, at)).join(" · ");
}
function apiErr(r, field) {
  const d = r.data || {};
  if (r.status === 0) return L("No internet connection. Try again when you're online.", "ইন্টারনেট সংযোগ নেই। অনলাইনে এসে আবার চেষ্টা করো।");
  if (d.errors) { const e = d.errors[field] || Object.values(d.errors)[0]; if (e) return half(String(Array.isArray(e) ? e[0] : e)); }
  if (r.status === 404 && field === "phone") return L("Phone sign-in is not open yet.", "ফোন দিয়ে সাইন ইন এখনো চালু হয়নি।");
  if (r.status === 429) return L("Too many tries. Wait a minute and try again.", "অনেকবার চেষ্টা হয়েছে। এক মিনিট পরে আবার চেষ্টা করো।");
  return (d.message && half(d.message)) || L("Something went wrong. Try again.", "কিছু একটা সমস্যা হয়েছে। আবার চেষ্টা করো।");
}
function trackSlug(p) {
  p = p || P();
  if (p.exam === "SSC" || p.exam === "HSC") return p.group ? p.exam.toLowerCase() + "-" + p.group : "";
  if (p.exam === "ADM") return p.target ? p.target.replace(/_/g, "-") : "";
  if (p.exam === "JOB") return p.target ? "job-" + p.target : "";
  return "";
}
const webLink = path => serverUrl() + path;
function openWeb(path) {
  const u = webLink(path);
  if (NB && NB.openUrl) NB.openUrl(u); else window.open(u, "_blank", "noopener");
}

/* ---- packs: each of the student's subjects, downloaded again only when its version changes. Checked every few
   hours (or when the student taps Sync), since many students share one mobile network address and its rate limit. ---- */
async function syncPacks(force) {
  let changed = false, failed = 0, limited = false;
  const subs = mySubs();
  if (!force && Date.now() - (S.packsAt || 0) < 6 * 3600000 && subs.every(sid => PACKS[sid])) return { changed, failed };
  for (const sid of subs) {
    const have = PACKS[sid];
    const r = await api("GET", "/packs/" + encodeURIComponent(sid) + "?types=" + XTYPES.join(",") + (have ? "&version=" + encodeURIComponent(have.v) : ""));
    if (r.status === 404) continue;
    if (r.status === 429) { limited = true; break; } // the rest wait for the next sync
    if (r.status !== 200 || !r.data) { failed++; continue; }
    if (r.data.up_to_date) continue;
    PACKS[sid] = {
      v: r.data.version,
      ch: (r.data.chapters || []).map(c => [c.number, c.name]),
      q: (r.data.questions || []).filter(x => !x.type || x.type === "mcq").map(x => [x.id, x.chapter - 1, x.q, x.options, x.answer, x.explanation || ""].concat(x.sources ? [x.sources] : [])),
      x: (r.data.questions || []).filter(x => XTYPES.indexOf(x.type) >= 0).map(x => ({ sv: x.id, c: x.chapter - 1, t: x.type, q: x.q, o: x.options || [], a: x.answer, e: x.explanation || "", ids: x.option_ids || [], img: x.images || [], au: x.audio || "", pairs: x.pairs || [], past: x.sources })),
      cards: (r.data.cards || []).map(k => [k.chapter - 1, k.topic, k.body_en, k.body_bn, k.formula || "", (k.video && k.video.url) || ""]),
      sheets: (r.data.chapters || []).filter(c => c.sheet).map(c => [c.number - 1, c.sheet])
    };
    changed = true;
  }
  if (!failed && !limited) S.packsAt = Date.now();
  if (changed) {
    try { localStorage.setItem(PKEY, JSON.stringify(PACKS)); } catch (e) { toast(L("Storage is full — new questions could not be saved.", "স্টোরেজ পূর্ণ — নতুন প্রশ্ন সংরক্ষণ করা যায়নি।")); }
    mergePacks(); reindex();
  }
  return { changed, failed };
}
/* ---- ready-made mock papers (admin-managed); kept for offline use, checked twice a day ---- */
async function syncTemplates(force) {
  if (!force && Date.now() - (S.tplAt || 0) < 12 * 3600000) return;
  const r = await api("GET", "/catalog");
  if (r.status !== 200 || !r.data) return;
  S.tpl = (r.data.mock_templates || []).map(t => ({ id: t.id, track: t.track, name_en: t.name_en, name_bn: t.name_bn, duration_minutes: t.duration_minutes, negative_mark: t.negative_mark, total: t.total, parts: t.parts || [] }));
  S.tplAt = Date.now();
}
/* ---- the 3D science lab: its rules and experiments are kept for offline use. A practice counts on the phone at once and
   on the account when there is internet; the smaller of the two limits stops the student. ---- */
const LKEY = "prostuti_lab";
let LAB = {};
try { LAB = JSON.parse(localStorage.getItem(LKEY) || "{}") || {}; } catch (e) { LAB = {}; }
const saveLab = () => { try { localStorage.setItem(LKEY, JSON.stringify(LAB)); } catch (e) { /* storage full: the lab is loaded again next time */ } };
async function syncLab(force) {
  if (!force && Date.now() - (LAB.at || 0) < 6 * 3600000) return false;
  const r = await api("GET", "/lab" + (LAB.experiments ? "?version=" + encodeURIComponent(LAB.rules.version || "") : ""));
  if (r.status !== 200 || !r.data) return false;
  const before = JSON.stringify(LAB.rules), rules = r.data;
  if (rules.experiments) LAB.experiments = rules.experiments;
  delete rules.experiments;
  // While the lab is off the server names no version, and the experiments kept here still have the one they had.
  if (!rules.version && LAB.rules) rules.version = LAB.rules.version;
  LAB.rules = rules; LAB.at = Date.now(); saveLab();
  return before !== JSON.stringify(rules);
}
const labStage = () => (P().exam === "ADM" ? "adm" : P().exam === "SSC" ? "ssc" : "hsc");
function labSubjects() {
  const rules = LAB.rules;
  if (!rules || rules.who === "off" || !LAB.experiments || !S.profile) return [];
  const mine = [trackSlug(), accountTrack()], stage = labStage();
  return rules.subjects.filter(s => s.tracks.indexOf(mine[0]) >= 0 || s.tracks.indexOf(mine[1]) >= 0)
    .map(s => ({ key: s.key, name: s.name, rule: s, experiments: LAB.experiments.filter(e => e.subject === s.key && e.stages.indexOf(stage) >= 0) }))
    .filter(s => s.experiments.length);
}
const hasPlus = () => !!(S.acct && S.acct.plus && new Date(S.acct.plus) > new Date());
const labUser = () => (S.acct && S.acct.user ? S.acct.user.id : 0);
/* What is left today by the count on this phone: { subject: number, or null without a limit }. */
function labLeft() {
  const all = (LAB.tries || []).filter(t => t.day === bdDay() && t.by === labUser()), key = hasPlus() ? "plus_per_day" : "free_per_day";
  const left = {};
  // Without an account the visitors' limit counts, for all subjects together.
  if (!S.acct && LAB.rules.visitors) {
    labSubjects().forEach(s => { left[s.key] = Math.max(0, LAB.rules.visitors_per_day - all.length); });
    return left;
  }
  labSubjects().forEach(s => {
    const rests = [[LAB.rules[key], all.length], [s.rule[key], all.filter(t => t.subject === s.key).length]].filter(x => x[0]).map(x => Math.max(0, x[0] - x[1]));
    // The account also knows what was done on the website and on other phones.
    const seen = LAB.seen && LAB.seen.day === bdDay() && LAB.seen.by === labUser() ? LAB.seen.left[s.key] : null;
    if (typeof seen === "number") rests.push(Math.max(0, seen - all.filter(t => !t.sent && t.subject === s.key).length));
    left[s.key] = rests.length ? Math.min.apply(null, rests) : null;
  });
  return left;
}
/* Sends the practices the account does not have yet, and gives what the server says is left. */
async function sendLab() {
  if (!S.acct) return null;
  const by = labUser(), waiting = (LAB.tries || []).filter(t => t.by === by && !t.sent).slice(0, 200);
  const r = await api("POST", "/lab/tries", { tries: waiting.map(t => ({ ref: t.ref, subject: t.subject, experiment: t.experiment, day: t.day })) });
  if (r.status !== 200 || !r.data) return null;
  waiting.forEach(t => { t.sent = true; });
  LAB.seen = { day: bdDay(), by, left: r.data.left };
  saveLab();
  return r.data.left;
}
function labTried(subject, experiment) {
  const today = bdDay();
  LAB.tries = (LAB.tries || []).filter(t => t.day === today || (!t.sent && t.by && t.day >= bdDay(-7)));
  LAB.tries.push({ ref: Date.now().toString(36) + Math.random().toString(36).slice(2, 12), subject, experiment, day: today, by: labUser() });
  saveLab();
  return sendLab().then(left => left || labLeft(), labLeft);
}
let lab = null;
function closeLab() { if (lab) { lab.destroy(); lab = null; } }
/* three.js and the lab are read from the app only when the lab opens. */
const loadOnce = src => new Promise((ok, no) => {
  if (document.querySelector('script[src="' + src + '"]')) return ok();
  const s = document.createElement("script"); s.src = src; s.onload = ok; s.onerror = no; document.head.appendChild(s);
});
ACT.openLab = () => go("lab");
VIEWS.lab = function () {
  const title = L("Science lab", "বিজ্ঞান ল্যাব"), subjects = labSubjects();
  const note = (text, button) => ({ title, html: '<div class="card" style="text-align:center"><p>' + text + "</p>" + (button || "") + "</div>" });
  if (!subjects.length) return note(L("The science lab is not open for your group right now.", "তোমার গ্রুপের জন্য বিজ্ঞান ল্যাব এখন খোলা নেই।"));
  if (!S.acct && LAB.rules.who === "everyone" && LAB.rules.visitors === false)
    return note(L("Sign in to use the science lab. It is free.", "বিজ্ঞান ল্যাব ব্যবহার করতে সাইন ইন করো। এটি ফ্রি।"), '<button class="btn" data-a="toAccount">' + L("Sign in", "সাইন ইন করো") + "</button>");
  if (LAB.rules.who === "paid" && !hasPlus())
    return note(L("The science lab comes with Prostuti Plus.", "বিজ্ঞান ল্যাব প্রস্তুতি প্লাসের সঙ্গে পাওয়া যায়।"), S.acct
      ? '<button class="btn" data-a="openWebPath" data-v="/plus">' + L("See Prostuti Plus", "প্রস্তুতি প্লাস দেখো") + "</button>"
      : '<button class="btn" data-a="toAccount">' + L("Sign in", "সাইন ইন করো") + "</button>");
  return {
    title, nav: false,
    html: '<p class="small mute" style="margin:0 0 10px">' + L("This is a simulation. Never try these at home.", "এটি সিমুলেশন। বাসায় কখনো এসব করবে না।") + '</p><div id="lab"><div class="card" style="text-align:center">' + L("Setting up the lab…", "ল্যাব সাজানো হচ্ছে…") + "</div></div>",
    after: () => startLab(subjects),
  };
};
async function startLab(subjects) {
  const host = $("#lab"), here = () => host.isConnected && !lab;
  try { await loadOnce("vendor/three/three.min.js"); await loadOnce("lab/measure.js"); await loadOnce("lab/lab.js"); } catch (e) { /* told below */ }
  if (!here()) return;
  if (!window.THREE || !window.ProstutiLab || !window.ProstutiLabMeasure) {
    host.innerHTML = '<div class="card">' + L("This phone's browser part is too old for the lab. Update “Android System WebView” in the Play Store and try again.", "এই ফোনের ব্রাউজার অংশ ল্যাবের জন্য পুরোনো। Play Store থেকে “Android System WebView” আপডেট করে আবার চেষ্টা করো।") + "</div>";
    return;
  }
  const left = labLeft(), bar = $(".top");
  host.style.setProperty("--lab-top", (bar ? bar.offsetHeight : 0) + "px");
  lab = window.ProstutiLab(window.THREE).mount(host, {
    lang: bn() ? "bn" : "en", bnDigits: bn(), stage: labStage(), negative: defaultNeg(), readings: LAB.rules.readings,
    subjects: subjects.map(s => ({ key: s.key, name: s.name, left: left[s.key], experiments: s.experiments })),
    onTry: labTried,
    moreText: S.acct ? "" : LAB.rules.free_per_day
      ? L("Free account: " + LAB.rules.free_per_day + " practices a day", "ফ্রি অ্যাকাউন্টে দিনে " + N(LAB.rules.free_per_day) + " বার অনুশীলন")
      : L("Sign in for free", "ফ্রি সাইন ইন করো"),
    onMore: !S.acct ? () => ACT.toAccount() : !hasPlus() && LAB.rules.more ? () => openWeb("/plus") : undefined,
  });
  const mine = lab;
  // The website may have counted practices too, and an admin may have changed the rules since the last sync.
  const real = await sendLab().catch(() => null);
  if (lab !== mine) return;
  if (real) lab.setLeft(real);
  if (await syncLab(true).catch(() => false) && lab === mine) render();
}
const packCount = () => Object.values(PACKS).reduce((n, p) => n + ((p && p.q) || []).length, 0);

/* ---- account: profile, notices badge, offline answers and bookmarks ---- */
async function syncMe() {
  const r = await api("GET", "/me");
  if (r.status !== 200 || !r.data || !S.acct) return;
  S.acct.user = r.data.user; S.acct.unread = r.data.unread_notices || 0; S.acct.inbox = r.data.unread_inbox || 0; S.acct.chats = r.data.unread_chats || 0;
  S.acct.plus = r.data.plus_until || "";
  S.acct.experiments = r.data.experiments || []; // A/B switches this student sees
  pushSetup();
  if (S.admin && S.admin.real) return false; // the owner is previewing another group on this phone
  const want = trackSlug();
  let has = accountTrack();
  // A student on the group's new curriculum version (such as ssc-science-2028) is on the group they picked.
  if (want && has.replace(/-\d{4}$/, "") === want) has = want;
  const change = r.data.study_change_request;
  let moved = false;
  if (want && r.data.needs_profile) {
    const u = await api("PUT", "/me", { name: P().name || r.data.user.name || "Student", track: want });
    if (u.status === 200 && u.data) { S.acct.user = u.data.user; S.acct.trackErr = ""; }
    else if (u.status === 422) S.acct.trackErr = apiErr(u, "track");
    return false;
  }
  // The account's group is the one in force: one picked on this phone, or still awaiting approval, does not count.
  const held = has && has !== want && trackProfile(has);
  if (held) { S.profile = Object.assign({}, S.profile, held); S.settings.examDate = ""; mockCfg = null; moved = true; }
  const approved = moved && change && change.status === "approved" && change.to_track === has;
  if (change && change.status === "pending") {
    S.acct.trackErr = L("Your study change is waiting for admin approval. Your current subjects stay active until then.", "তোমার পড়ার গ্রুপ পরিবর্তনের অনুরোধ অনুমোদনের অপেক্ষায়। অনুমোদন না হওয়া পর্যন্ত বর্তমান বিষয়গুলো চালু থাকবে।");
  } else if (has && has !== want && !approved) {
    S.acct.trackErr = L("Your study group is managed on the Prostuti website. Open your profile there to request a change with a reason.", "তোমার পড়ার গ্রুপ প্রস্তুতি ওয়েবসাইট থেকে পরিচালিত হয়। কারণসহ পরিবর্তনের অনুরোধ করতে ওয়েবসাইটে প্রোফাইল খোলো।");
  } else S.acct.trackErr = "";
  return moved;
}
const accountTrack = () => (S.acct && S.acct.user && S.acct.user.student && S.acct.user.student.track) || "";
const trackProfile = slug => { const x = SECTORS().find(s => trackSlug(s) === slug); return x ? { exam: x.exam, group: x.group, target: x.target } : null; };
const devRef = () => "app-" + (S.acct && S.acct.user ? S.acct.user.id : 0) + "-" + Date.now().toString(36) + Math.random().toString(36).slice(2, 7);
async function syncAccount() {
  const ob = S.outbox;
  if (!ob.sending && ob.ans.length) { ob.sending = { ref: devRef(), answers: ob.ans.splice(0, 1000) }; save(); }
  const sent = Object.keys(ob.bm).slice(0, 500).map(k => [k, ob.bm[k]]);
  const body = { bookmarks: sent.map(x => ({ question_id: Number(x[0]), removed: x[1] === "x" })) };
  if (ob.sending) { body.ref = ob.sending.ref; body.answers = ob.sending.answers; }
  const doses = Object.keys(S.dose || {}).filter(k => S.dose[k].unsent && (S.dose[k].ans || []).length);
  body.daily = doses.map(k => ({ day: k, answers: S.dose[k].ans }));
  const right = S.stats.right || {};
  body.days = Object.keys(S.stats.days).filter(k => k >= bdDay(-30)).map(k => ({ day: k, answered: S.stats.days[k], correct: right[k] || 0 }));
  const r = await api("POST", "/sync", body);
  if (r.status === 422) ob.sending = null; // a batch the server refuses would block every later sync
  if (r.status !== 200 || !r.data) return false;
  ob.sending = null;
  doses.forEach(k => { S.dose[k].unsent = false; });
  if (r.data.streak) S.srv = { streak: r.data.streak, xp: r.data.xp, steps: S.srv && S.srv.steps };
  sent.forEach(x => { if (ob.bm[x[0]] === x[1]) delete ob.bm[x[0]]; });
  (r.data.bookmarks || []).forEach(b => {
    const id = FROM_SRV[b.question_id];
    if (id && S.bm.indexOf(id) < 0 && ob.bm[b.question_id] !== "x") S.bm.push(id);
  });
  return true;
}
let syncing = false;
async function syncAll(manual) {
  if (syncing || !serverUrl() || !S.profile) return;
  syncing = true;
  const before = packCount() + "/" + S.bm.length + "/" + ((S.acct && S.acct.unread) || 0) + "/" + JSON.stringify(S.srv || null) + Object.keys(S.dose || {}).length;
  let ok = true, moved = false;
  try {
    const packs = await syncPacks(manual);
    if (packs.failed) ok = false;
    await syncTemplates(manual);
    await syncLab(manual);
    if (S.acct && await syncMe()) { moved = true; if ((await syncPacks(manual)).failed) ok = false; await syncTemplates(manual); }
    if (S.acct) { if (!(await syncAccount())) ok = false; if (S.acct) { try { await syncDose(); await sendLab(); await syncMastery(); await syncRoutine(); } catch (e) { ok = false; } } }
    await sendErrors().catch(() => {});
    if (ok) S.lastSync = Date.now();
    save();
  } finally { syncing = false; }
  if (manual) toast(ok ? L("Synced ✓", "সিঙ্ক হয়েছে ✓") : L("Could not reach Prostuti. Your work is safe and will sync later.", "প্রস্তুতি সার্ভারে পৌঁছানো যায়নি। তোমার কাজ নিরাপদ, পরে সিঙ্ক হবে।"));
  const after = packCount() + "/" + S.bm.length + "/" + ((S.acct && S.acct.unread) || 0) + "/" + JSON.stringify(S.srv || null) + Object.keys(S.dose || {}).length;
  const cur = stack[stack.length - 1];
  if ((manual || moved || before !== after) && !modalOpen && cur && ["home", "settings", "account", "subjects", "subject"].indexOf(cur.v) >= 0) render();
}
const agoText = t => {
  if (!t) return L("never", "কখনো না");
  const m = Math.round((Date.now() - t) / 60000);
  return m < 1 ? L("just now", "এইমাত্র") : m < 60 ? L(m + " min ago", N(m) + " মিনিট আগে") : new Date(t).toLocaleString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
};

/* ---- account screen: sign in with a texted code, or see sync status ---- */
VIEWS.account = function (p) {
  const title = L("Prostuti account", "প্রস্তুতি অ্যাকাউন্ট");
  if (!serverUrl()) {
    return { title, nav: false, html: '<div class="card"><h2>' + L("Connect to Prostuti", "প্রস্তুতির সাথে যুক্ত হও") + '</h2><p class="small mute">' + L("Enter the Prostuti website address to get new questions, sync and live exams.", "নতুন প্রশ্ন, সিঙ্ক ও লাইভ পরীক্ষার জন্য প্রস্তুতি ওয়েবসাইটের ঠিকানা দাও।") + '</p><label class="f" for="acSrv">' + L("Website address", "ওয়েবসাইটের ঠিকানা") + '</label><input class="in" id="acSrv" inputmode="url" placeholder="https://prostuti.com" value="' + esc(S.settings.server || "") + '"><button class="btn block" style="margin-top:10px" data-a="acServer">' + L("Save", "সংরক্ষণ") + "</button></div>" };
  }
  if (!S.acct) {
    const codeStep = !!p.phone;
    return {
      title, nav: false,
      html: '<div class="card"><h2>' + L("Sign in with your phone", "ফোন নম্বর দিয়ে সাইন ইন") + '</h2><p class="small mute" style="margin:0 0 6px">' + L("Free. Keeps your progress and bookmarks the same on every phone and on the website, and lets you join live exams and leaderboards.", "ফ্রি। তোমার অগ্রগতি ও বুকমার্ক সব ফোনে ও ওয়েবসাইটে একই রাখে, আর লাইভ পরীক্ষা ও লিডারবোর্ডে অংশ নিতে দেয়।") + "</p>" +
        (codeStep
          ? '<p class="small">' + L("We texted a 6-digit code to ", "৬ সংখ্যার কোড পাঠানো হয়েছে ") + "<b>" + esc(p.phone) + '</b></p><label class="f" for="acCode">' + L("Code", "কোড") + '</label><input class="in" id="acCode" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="123456"><div class="small" id="acErr" style="color:var(--red);margin-top:6px"></div>' +
            '<div class="grid2" style="margin-top:10px"><button class="btn line" data-a="acPhoneAgain">' + L("Change number", "নম্বর বদলাও") + '</button><button class="btn" data-a="acVerify">' + L("Sign in", "সাইন ইন") + "</button></div>"
          : '<label class="f" for="acPhone">' + L("Mobile number", "মোবাইল নম্বর") + '</label><input class="in" id="acPhone" inputmode="tel" autocomplete="tel" placeholder="01712345678" value="' + esc(p.last || "") + '"><div class="small" id="acErr" style="color:var(--red);margin-top:6px"></div><button class="btn block" style="margin-top:10px" data-a="acSend">' + L("Text me a code", "কোড পাঠাও") + "</button>") +
        "</div>" + '<p class="tiny mute" style="text-align:center">' + L("Without an account the app still works fully offline.", "অ্যাকাউন্ট ছাড়াও অ্যাপ পুরোপুরি অফলাইনে চলে।") + ' <button class="linkbtn" data-a="acPrivacy">' + L("Privacy policy", "গোপনীয়তা নীতি") + "</button></p>",
      after: () => { const i = $(codeStep ? "#acCode" : "#acPhone"); if (i) i.focus(); }
    };
  }
  const u = S.acct.user || {}, ob = S.outbox, waiting = ob.ans.length + (ob.sending ? ob.sending.answers.length : 0);
  const html = '<div class="card"><div class="row"><div class="grow"><b>' + esc(u.name || P().name || "") + '</b><div class="small mute">' + esc(u.phone || u.email || "") + '</div></div><span class="pill">' + L("Signed in", "সাইন ইন") + "</span></div>" +
    (S.acct.trackErr ? '<p class="small" style="color:var(--amber);margin:8px 0 0">' + esc(S.acct.trackErr) + '</p><button class="linkbtn" style="margin-top:8px" data-a="acWeb" data-p="/profile">' + L("Manage profile on the website", "ওয়েবসাইটে প্রোফাইল পরিচালনা") + "</button>" : "") + "</div>" +
    '<div class="card"><h2>' + L("Sync", "সিঙ্ক") + '</h2><p class="small mute" style="margin:0 0 10px">' + L("Last synced: ", "শেষ সিঙ্ক: ") + esc(agoText(S.lastSync)) + " · " + N(packCount()) + " " + L("questions from Prostuti", "প্রশ্ন প্রস্তুতি থেকে") + (waiting ? " · " + N(waiting) + " " + L("answers waiting to upload", "উত্তর আপলোডের অপেক্ষায়") : "") + '</p><button class="btn block" data-a="acSync">' + L("Sync now", "এখনই সিঙ্ক করো") + "</button></div>" +
    '<div class="list card" style="padding:0">' +
    '<button class="li" data-a="go" data-v="exams"><span class="t"><b>🏆 ' + L("Live exams", "লাইভ পরীক্ষা") + "</b><span>" + L("Sit national exams and see your rank", "জাতীয় পরীক্ষা দাও ও তোমার র‍্যাঙ্ক দেখো") + "</span></span>›</button>" +
    '<button class="li" data-a="go" data-v="ranks"><span class="t"><b>📈 ' + L("Weekly leaderboard", "সাপ্তাহিক লিডারবোর্ড") + "</b><span>" + L("Correct answers since Saturday", "শনিবার থেকে সঠিক উত্তর") + "</span></span>›</button>" +
    '<button class="li" data-a="go" data-v="notices"><span class="t"><b>🔔 ' + L("Notices", "নোটিশ") + "</b><span>" + L("Exam routines, results and news", "পরীক্ষার রুটিন, ফলাফল ও খবর") + "</span></span>" + (S.acct.unread ? '<span class="pill r">' + N(S.acct.unread) + "</span>" : "›") + "</button>" +
    '<button class="li" data-a="acWeb" data-p="/results"><span class="t"><b>🎓 ' + L("Board results", "বোর্ড ফলাফল") + "</b><span>" + L("Opens the website", "ওয়েবসাইটে খুলবে") + "</span></span>↗</button></div>" +
    '<button class="btn line block" style="color:var(--red);margin-bottom:12px" data-a="acLogout">' + L("Sign out of this phone", "এই ফোন থেকে সাইন আউট") + "</button>";
  return { title, nav: false, html };
};
ACT.toAccount = () => go("account");
ACT.acPrivacy = () => openWeb("/privacy");
ACT.acWeb = d => openWeb(d.p);
ACT.acServer = () => { S.settings.server = ($("#acSrv").value || "").trim(); save(); render(); syncAll(true); };
ACT.acPhoneAgain = () => { const cur = stack[stack.length - 1]; replace("account", { last: cur.p.phone }); };
ACT.acSend = async (d, b) => {
  const phone = ($("#acPhone").value || "").trim(), err = $("#acErr");
  if (!phone) { err.textContent = L("Enter your mobile number.", "মোবাইল নম্বর দাও।"); return; }
  b.disabled = true; err.textContent = "";
  const r = await api("POST", "/auth/otp", { phone });
  b.disabled = false;
  if (r.status === 202 && r.data) replace("account", { phone: r.data.phone || phone });
  else err.textContent = apiErr(r, "phone");
};
ACT.acVerify = async (d, b) => {
  const cur = stack[stack.length - 1], code = ($("#acCode").value || "").replace(/\D/g, ""), err = $("#acErr");
  if (code.length !== 6) { err.textContent = L("Enter the 6-digit code.", "৬ সংখ্যার কোড দাও।"); return; }
  b.disabled = true; err.textContent = "";
  const r = await api("POST", "/auth/otp/verify", { phone: cur.p.phone, code, device: NB ? "Prostuti Android app" : "Prostuti app preview" });
  b.disabled = false;
  if (r.status !== 201 || !r.data || !r.data.token) { err.textContent = apiErr(r, "code"); return; }
  S.acct = { token: r.data.token, user: r.data.user, unread: 0, trackErr: "" };
  S.outbox = { ans: [], bm: {}, sending: null };
  S.bm.forEach(id => { if (TO_SRV[id]) S.outbox.bm[TO_SRV[id]] = "+"; }); // bring this phone's bookmarks along
  save(); replace("account", {}); toast(L("Signed in ✓", "সাইন ইন হয়েছে ✓"));
  syncAll(false);
};
ACT.acSync = () => { toast(L("Syncing…", "সিঙ্ক হচ্ছে…")); syncAll(true); };
ACT.acLogout = () => ask(L("Sign out?", "সাইন আউট করবে?"), L("Your progress on this phone stays. Answers not yet synced will not reach the website.", "এই ফোনের অগ্রগতি থাকবে। যে উত্তরগুলো এখনো সিঙ্ক হয়নি সেগুলো ওয়েবসাইটে যাবে না।"), L("Sign out", "সাইন আউট"), async () => {
  await syncAccount();
  if (S.pushToken) { await api("DELETE", "/push-subscriptions", { token: S.pushToken }); S.pushToken = ""; S.pushSent = ""; }
  api("DELETE", "/auth/token");
  S.acct = null; S.outbox = { ans: [], bm: {}, sending: null }; save(); replace("account", {});
}, true);

/* ---- inbox: reminders, news from the team, friends and teachers, with what the student wants to get. Push
   messages reach the phone through Firebase once the server has its settings; the inbox works without them. ---- */
let inboxCache = null, inboxFor = null;
const INBOX_ICON = { reminder: "⏰", news: "📣", chat: "💬", social: "🤝", classes: "🧑‍🏫", account: "🔒", support: "💬", staff: "💬" };
const APP_PAGES = { "/friends": "friends", "/groups": "groups", "/chats": "dms", "/battles": "battles", "/classes": "classes", "/exams": "exams", "/inbox": "inbox", "/quests": "quests", "/leaderboard": "league", "/school-battle": "schools", "/notices": "notices", "/support": "support" };
function openLink(u) {
  if (!u) return;
  if (/^https?:\/\//.test(u)) { if (NB && NB.openUrl) NB.openUrl(u); else window.open(u, "_blank", "noopener"); return; }
  const path = u.split("?")[0];
  if (path === "/practice" || path === "/today" || path === "/dashboard") { go("home"); return; }
  if (path === "/support") supportCache = null; // the new answer is not in the kept list
  const battle = /^\/battles\/(\d+)$/.exec(path);
  if (battle) { openBattle(battle[1]); return; }
  const group = /^\/groups\/(\d+)$/.exec(path);
  if (group) { openGroup(group[1]); return; }
  const chat = /^\/chats\/(\d+)$/.exec(path);
  if (chat) { openChat(chat[1]); return; }
  if (APP_PAGES[path]) { go(APP_PAGES[path], {}); return; }
  openWeb(u);
}
window.__pushOpen = u => { if (S.acct) openLink(u); };
// Ask the phone for a push token once Firebase is set up on the server, and tell the server about it.
let pushAsked = false;
async function pushSetup() {
  if (pushAsked || !NB || !NB.pushRegister || !S.acct) return;
  pushAsked = true;
  const opened = NB.pushOpened ? NB.pushOpened() : "";
  if (opened) setTimeout(() => openLink(opened), 300);
  const r = await api("GET", "/push-config");
  if (r.status !== 200 || !r.data || !r.data.enabled) return;
  window.__pushToken = async tok => {
    if (!tok || !S.acct || tok === S.pushSent) return;
    const s = await api("POST", "/push-subscriptions", { platform: "android", token: tok });
    if (s.status === 204) { S.pushToken = tok; S.pushSent = tok; save(); }
  };
  NB.pushRegister(JSON.stringify(r.data));
}
VIEWS.inbox = function () {
  const title = L("Notifications", "নোটিফিকেশন");
  if (!S.acct) return needAcct(title);
  // Each new visit asks the server again; going back to the list after opening a message keeps it.
  const visit = stack[stack.length - 1];
  if (inboxFor !== visit) { inboxFor = visit; inboxCache = null; }
  const d = inboxCache;
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else {
    html = (d.unread ? '<div class="row" style="margin-bottom:8px"><span class="grow small mute">' + L(N(d.unread) + " unread", N(d.unread) + "টি পড়া হয়নি") + '</span><button class="btn line" data-a="inboxAll">' + L("Mark all as read", "সব পড়া হয়েছে") + "</button></div>" : "") + (d.messages.length ? d.messages.map(m => '<div class="card"' + (m.read_at ? "" : ' style="border-color:var(--pri)"') + '><div class="row" style="align-items:flex-start"><span aria-hidden="true" style="font-size:20px">' + (INBOX_ICON[m.kind] || "✉️") + '</span><b class="grow">' + esc(bn() ? m.title_bn : m.title_en) + '</b><span class="tiny mute">' + esc(fmtWhen(m.created_at)) + '</span></div><p class="small" style="white-space:pre-line;margin:6px 0 0">' + esc(bn() ? m.body_bn : m.body_en) + "</p>" +
      '<div class="row" style="margin-top:8px;gap:8px">' + (m.url ? '<button class="btn line" data-a="inboxOpen" data-id="' + m.id + '" data-u="' + esc(m.url) + '">' + L("Open ›", "খোলো ›") + "</button>" : "") +
      '<button class="btn line" data-a="inboxMark" data-id="' + m.id + '">' + (m.read_at ? L("Mark as unread", "পড়া হয়নি") : L("Mark as read", "পড়া হয়েছে")) + "</button></div></div>").join("")
      : '<div class="empty"><div class="art">✉️</div>' + L("No notifications yet.", "এখনো কোনো নোটিফিকেশন নেই।") + "</div>");
    const p = d.prefs, box = (k, t) => '<label class="row small" style="margin:6px 0"><input type="checkbox" id="ib_' + k + '"' + (p[k] ? " checked" : "") + "> " + t + "</label>";
    html += '<h3 style="margin:18px 4px 8px">' + L("What you get", "কী পাবে") + '</h3><div class="card"><label class="f" for="ibTime">' + L("Daily reminder time", "প্রতিদিনের রিমাইন্ডারের সময়") + '</label><input class="in" type="time" id="ibTime" value="' + esc(p.reminder_time || "") + '"><p class="tiny mute" style="margin:4px 0 8px">' + L("Only on days you have not practised yet.", "যেদিন এখনো অনুশীলন করোনি শুধু সেদিন।") + "</p>" +
      box("reminders", L("Daily reminder", "প্রতিদিনের রিমাইন্ডার")) + box("news", L("News and exams from Prostuti", "প্রস্তুতির খবর ও পরীক্ষা")) + box("social", L("Friends and challenges", "বন্ধু ও চ্যালেঞ্জ")) + box("classes", L("My teachers' assignments", "শিক্ষকের অ্যাসাইনমেন্ট")) +
      box("push", L("Notifications on this phone", "এই ফোনে নোটিফিকেশন")) + box("email", L("Emails for news and assignments", "খবর ও অ্যাসাইনমেন্টের ইমেইল")) +
      '<p class="tiny mute">' + L("Nothing arrives between " + d.quiet.start + " and " + d.quiet.end + ".", d.quiet.start + " থেকে " + d.quiet.end + " পর্যন্ত কিছু আসবে না।") + '</p><button class="btn block" data-a="inboxSave">' + L("Save", "সংরক্ষণ") + "</button></div>";
  }
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", "/inbox").then(r => {
        inboxCache = r.status === 200 && r.data ? r.data : { error: apiErr(r) };
        if (!inboxCache.error) inboxCount(inboxCache.unread);
        const cur = stack[stack.length - 1]; if (cur && cur.v === "inbox") render();
      });
    }
  };
};
function inboxCount(n) {
  if (inboxCache && !inboxCache.error) inboxCache.unread = n;
  if (S.acct) { S.acct.inbox = n; save(); }
}
async function inboxRead(id, read) {
  const r = await api("PUT", "/inbox/" + id, { read });
  if (r.status !== 200) return toast(apiErr(r));
  const m = inboxCache && (inboxCache.messages || []).find(x => x.id === +id);
  if (m) m.read_at = read ? new Date().toISOString() : null;
  inboxCount(r.data.unread);
  const cur = stack[stack.length - 1]; if (cur && cur.v === "inbox") render();
}
ACT.inboxMark = d => { const m = inboxCache && inboxCache.messages.find(x => x.id === +d.id); if (m) inboxRead(m.id, !m.read_at); };
ACT.inboxAll = async () => {
  const r = await api("POST", "/inbox/read");
  if (r.status !== 204) return toast(apiErr(r));
  inboxCache.messages.forEach(m => { m.read_at = m.read_at || new Date().toISOString(); });
  inboxCount(0); render();
};
ACT.inboxOpen = d => { if (d.id) inboxRead(d.id, true); openLink(d.u); };
ACT.openWebPath = d => openWeb(d.v);
ACT.inboxSave = async (d, b) => {
  const v = k => !!($("#ib_" + k) || {}).checked, time = (($("#ibTime") || {}).value || "");
  b.disabled = true;
  const r = await api("PUT", "/me/notifications", { reminder_time: time, reminders: v("reminders") && !!time, news: v("news"), social: v("social"), classes: v("classes"), push: v("push"), email: v("email") });
  b.disabled = false;
  toast(r.status === 204 ? L("Saved ✓", "সংরক্ষিত ✓") : apiErr(r, "reminder_time"));
};

/* ---- more question types: picture, match, fill-in, true/false, order and listening, from the offline packs. Marked
   here at once and again on the server when the answers sync. ---- */
let xquiz = null;
const xnorm = t => String(t || "").toLowerCase().replace(/[০-৯]/g, d => "০১২৩৪৫৬৭৮৯".indexOf(d)).replace(/\s+/g, " ").trim().replace(/[।.,!?;:'"()\-]+$/, "");
const XNAME = { picture: ["Picture", "ছবি"], match: ["Match", "মিলকরণ"], fill: ["Fill in", "শূন্যস্থান"], truefalse: ["True or false", "সত্য/মিথ্যা"], order: ["Put in order", "ক্রম সাজাও"], listening: ["Listening", "শোনা"] };
VIEWS.types = function () {
  const title = L("More question types", "আরও ধরনের প্রশ্ন");
  if (xquiz) return xQuestion();
  const subs = mySubs().map(sid => ({ sid, n: XQ.filter(x => x.s === sid).length })).filter(x => x.n);
  const html = subs.length
    ? '<p class="small mute">' + L("Pictures, matching, fill-in-the-blank, true or false, ordering and listening questions from your subjects. They work offline; pictures and sounds need the internet the first time.", "ছবি, মিলকরণ, শূন্যস্থান, সত্য/মিথ্যা, ক্রম সাজানো ও শোনার প্রশ্ন। অফলাইনে চলে; ছবি ও শব্দ প্রথমবার ইন্টারনেটে লোড হয়।") + '</p><div class="list">' +
      subs.map(x => '<button class="li" data-a="xStart" data-s="' + esc(x.sid) + '"><span class="t"><b>' + esc(sn(x.sid)) + "</b><span>" + N(x.n) + " " + L("questions", "প্রশ্ন") + '</span></span><span class="pill">' + L("Start", "শুরু") + "</span></button>").join("") + "</div>"
    : '<div class="empty"><div class="art">🧩</div>' + L("No questions of these kinds for your subjects yet. Sync to check for new ones.", "তোমার বিষয়ে এখনো এমন প্রশ্ন নেই। নতুন প্রশ্নের জন্য সিঙ্ক করো।") + "</div>";
  return { title, nav: false, html };
};
ACT.xStart = d => {
  const items = shuffle(XQ.filter(x => x.s === d.s)).slice(0, 15);
  if (!items.length) return;
  xquiz = { items, i: 0, done: {}, right: 0 };
  xPrep(); render();
};
function xPrep() {
  const x = xquiz.items[xquiz.i];
  xquiz.ord = shuffle(x.o.map((_, k) => k));
  if (x.o.length > 1 && xquiz.ord.every((v, k) => v === k)) xquiz.ord.push(xquiz.ord.shift());
  xquiz.pairs = x.o.map(() => "");
  xquiz.choices = shuffle(x.pairs || []);
}
function xQuestion() {
  const x = xquiz.items[xquiz.i], res = xquiz.done[xquiz.i];
  const name = XNAME[x.t] || ["", ""];
  let html = '<div class="qhead"><span class="pill">' + N(xquiz.i + 1) + " / " + N(xquiz.items.length) + '</span><span class="small mute grow">' + esc(L(name[0], name[1])) + " · " + esc(SUB[x.s].ch[x.c] || "") + "</span></div>";
  html += examBadges(x.past) + '<div class="qtext">' + mathHtml(x.q) + "</div>";
  if (x.au) html += '<audio controls preload="none" src="' + esc(x.au) + '" style="width:100%;margin-bottom:10px"></audio>';
  const tf = k => (x.t === "truefalse" ? [L("True", "সত্য"), L("False", "মিথ্যা")][k] : "");
  if (x.t === "picture" || x.t === "truefalse" || x.t === "listening") {
    x.o.forEach((o, k) => {
      let cls = "";
      if (res) { if (k === x.a) cls = "ok"; else if (k === res.choice) cls = "no"; }
      html += '<button class="opt ' + cls + '" data-a="xPick" data-k="' + k + '" ' + (res ? "disabled" : "") + '><span class="b">' + "কখগঘ"[k] + '</span><span>' +
        (x.img[k] ? '<img src="' + esc(x.img[k]) + '" alt="' + esc(o || L("Picture ", "ছবি ") + (k + 1)) + '" style="max-width:100%;max-height:160px;display:block;border-radius:8px">' : "") +
        mathHtml(tf(k) || o) + "</span></button>";
    });
  } else if (x.t === "fill") {
    html += '<input class="in" id="xFill" placeholder="' + esc(L("Type the missing word", "শূন্যস্থানের শব্দ লেখো")) + '" value="' + esc(res ? res.text : "") + '"' + (res ? " disabled" : "") + ">";
    if (!res) html += '<button class="btn block" style="margin-top:8px" data-a="xCheck">' + L("Check", "যাচাই") + "</button>";
    else html += '<p class="small">' + L("Accepted: ", "গ্রহণযোগ্য: ") + x.o.map(esc).join(", ") + "</p>";
  } else if (x.t === "order") {
    const ord = res ? res.ord : xquiz.ord;
    html += ord.map((k, p) => '<div class="card row" style="padding:10px;margin:6px 0;' + (res ? "border-color:" + (k === p ? "var(--ok,#2f9e6e)" : "var(--bad,#d64545)") : "") + '"><b>' + N(p + 1) + '.</b><span class="grow">' + mathHtml(x.o[k]) + "</span>" +
      (res ? "" : '<button class="btn line" data-a="xMove" data-p="' + p + '" data-d="-1" ' + (p ? "" : "disabled") + ' aria-label="Up">↑</button><button class="btn line" data-a="xMove" data-p="' + p + '" data-d="1" ' + (p < ord.length - 1 ? "" : "disabled") + ' aria-label="Down">↓</button>') + "</div>").join("");
    if (!res) html += '<button class="btn block" data-a="xCheck">' + L("Check order", "ক্রম যাচাই") + "</button>";
    else html += '<p class="small">' + L("Right order: ", "সঠিক ক্রম: ") + x.o.map((o, k) => N(k + 1) + ". " + esc(o)).join("  ") + "</p>";
  } else if (x.t === "match") {
    const picks = res ? res.pairs : xquiz.pairs;
    html += x.o.map((o, k) => '<div class="card" style="padding:10px;margin:6px 0;' + (res ? "border-color:" + (xnorm(picks[k]) === xnorm(x.pairs[k]) ? "var(--ok,#2f9e6e)" : "var(--bad,#d64545)") : "") + '"><div>' + mathHtml(o) + '</div><select class="in" data-k="' + k + '" id="xm' + k + '"' + (res ? " disabled" : "") + '><option value="">' + L("Choose…", "বেছে নাও…") + "</option>" +
      xquiz.choices.map(c => '<option' + (c === picks[k] ? " selected" : "") + ">" + esc(c) + "</option>").join("") + "</select>" +
      (res && xnorm(picks[k]) !== xnorm(x.pairs[k]) ? '<div class="tiny" style="color:var(--ok,#2f9e6e)">→ ' + esc(x.pairs[k]) + "</div>" : "") + "</div>").join("");
    if (!res) html += '<button class="btn block" data-a="xCheck">' + L("Check matches", "মিল যাচাই") + "</button>";
  }
  if (res) html += '<div class="explain"><b>' + (res.ok ? "✓ " + L("Correct!", "সঠিক!") : "✗ " + L("Not quite. Look at the right answer above.", "পুরোপুরি হয়নি। উপরে সঠিক উত্তর দেখো।")) + "</b>" + mathHtml(x.e) + "</div>";
  const last = xquiz.i === xquiz.items.length - 1;
  html += '<div class="footbar">' + (res ? (last ? '<button class="btn grow" data-a="xFinish">' + L("Finish", "শেষ করো") + "</button>" : '<button class="btn grow" data-a="xNext">' + L("Next", "পরবর্তী") + " ›</button>") : '<button class="btn line grow" data-a="xFinish">' + L("Stop", "থামো") + "</button>") + "</div>";
  return { title: L("More question types", "আরও ধরনের প্রশ্ন"), nav: false, html };
}
function xRecord(x, ok, sent) {
  xquiz.done[xquiz.i] = Object.assign({ ok }, sent.local);
  if (ok) xquiz.right++;
  const d = today(); S.stats.days[d] = (S.stats.days[d] || 0) + 1;
  if (ok) { S.stats.right = S.stats.right || {}; S.stats.right[d] = (S.stats.right[d] || 0) + 1; }
  if (S.acct) {
    S.outbox.ans.push(Object.assign({ question_id: x.sv, answered_at: new Date().toISOString() }, sent.server));
    if (S.outbox.ans.length > 3000) S.outbox.ans.splice(0, S.outbox.ans.length - 3000);
  }
  save(); render();
}
ACT.xPick = d => {
  const x = xquiz.items[xquiz.i], k = +d.k;
  if (xquiz.done[xquiz.i]) return;
  xRecord(x, k === x.a, { local: { choice: k }, server: { choice: k } });
};
ACT.xMove = d => {
  const p = +d.p, q = p + +d.d, o = xquiz.ord;
  if (q < 0 || q >= o.length) return;
  [o[p], o[q]] = [o[q], o[p]]; render();
};
ACT.xCheck = () => {
  const x = xquiz.items[xquiz.i];
  if (xquiz.done[xquiz.i]) return;
  if (x.t === "fill") {
    const text = (($("#xFill") || {}).value || "").trim();
    if (!text) return toast(L("Type an answer first.", "আগে উত্তর লেখো।"));
    xRecord(x, x.o.some(o => xnorm(o) === xnorm(text)), { local: { text }, server: { response: { text } } });
  } else if (x.t === "order") {
    const ord = xquiz.ord.slice();
    xRecord(x, ord.every((k, p) => k === p), { local: { ord }, server: { response: { order: ord.map(k => x.ids[k]) } } });
  } else if (x.t === "match") {
    const pairs = x.o.map((_, k) => (($("#xm" + k) || {}).value || ""));
    if (pairs.some(p => !p)) { xquiz.pairs = pairs; return toast(L("Match every item first.", "আগে সবগুলো মেলাও।")); }
    xRecord(x, pairs.every((p, k) => xnorm(p) === xnorm(x.pairs[k])), { local: { pairs }, server: { response: { pairs } } });
  }
};
ACT.xNext = () => { xquiz.i++; xPrep(); render(); };
ACT.xFinish = () => {
  const n = Object.keys(xquiz.done).length;
  if (n) toast(L(N(xquiz.right) + " of " + N(n) + " right. Well done for practising!", N(n) + "টির মধ্যে " + N(xquiz.right) + "টি সঠিক। অনুশীলনের জন্য সাবাশ!"));
  xquiz = null; render();
};

/* ---- circulars: open admission and job circulars for the student's group, kept for offline use ---- */
VIEWS.circulars = function () {
  const title = L("Circulars", "বিজ্ঞপ্তি");
  if (!S.acct) return needAcct(title);
  const list = S.circulars;
  const day = 86400000;
  const html = list == null ? '<div class="empty"><span class="spin"></span></div>'
    : !list.length ? '<div class="empty"><div class="art">📄</div>' + L("No open circulars for your group right now.", "এই মুহূর্তে তোমার বিভাগের কোনো বিজ্ঞপ্তি নেই।") + "</div>"
    : list.filter(c => Date.parse(c.deadline) > Date.now()).map(c => {
      const left = Math.floor((Date.parse(c.deadline) - Date.now()) / day);
      return '<div class="card"><span class="pill">' + (c.kind === "job" ? L("Job", "চাকরি") : L("Admission", "ভর্তি")) + '</span><b style="display:block;margin-top:6px">' + esc(bn() ? c.title_bn : c.title_en) + '</b><p class="small mute" style="margin:4px 0 0">' + esc(c.organisation) + (c.vacancies ? " · " + L(N(c.vacancies) + " posts", N(c.vacancies) + "টি পদ") : "") + " · " + L("Apply by ", "শেষ সময় ") + esc(fmtWhen(c.deadline)) + (left <= 3 ? ' · <b style="color:var(--warn,#b7791f)">' + L("closing soon", "শীঘ্রই শেষ") + "</b>" : "") + "</p>" +
        '<div class="row" style="margin-top:8px;gap:8px"><button class="btn line" data-a="inboxOpen" data-u="' + esc(c.url) + '">' + L("Details", "বিস্তারিত") + '</button><button class="btn line" data-a="inboxOpen" data-u="' + esc(c.link) + '">' + L("Official ↗", "অফিসিয়াল ↗") + "</button></div></div>";
    }).join("");
  return {
    title, nav: false,
    html: html + '<p style="text-align:center;margin-top:14px"><button class="btn line" data-a="inboxOpen" data-u="/jobs">' + L("All job circulars ↗", "সব চাকরির বিজ্ঞপ্তি ↗") + "</button></p>",
    after: () => {
      api("GET", "/circulars").then(r => {
        if (r.status === 200 && r.data) { S.circulars = r.data.circulars || []; save(); }
        else if (S.circulars == null) { S.circulars = []; toast(apiErr(r)); }
        const cur = stack[stack.length - 1]; if (cur && cur.v === "circulars" && list == null) render();
      });
    }
  };
};

/* ---- notices ---- */
let noticeCache = null;
VIEWS.notices = function () {
  const title = L("Notices", "নোটিশ");
  if (!S.acct) return { title, nav: false, html: '<div class="empty"><div class="art">🔔</div>' + L("Sign in to see Prostuti notices.", "নোটিশ দেখতে সাইন ইন করো।") + '<p><button class="btn" data-a="toAccount">' + L("Sign in", "সাইন ইন") + "</button></p></div>" };
  const list = noticeCache;
  const html = list == null ? '<div class="empty"><span class="spin"></span></div>'
    : !list.length ? '<div class="empty"><div class="art">🔔</div>' + L("No notices yet.", "এখনো কোনো নোটিশ নেই।") + "</div>"
    : list.map(n => '<div class="card"><div class="row" style="align-items:flex-start"><b class="grow">' + (n.pinned ? "📌 " : "") + esc(n.title) + '</b><span class="tiny mute">' + esc(n.published_at ? new Date(n.published_at).toLocaleDateString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "short" }) : "") + '</span></div><p class="small" style="white-space:pre-line;margin:6px 0 0">' + esc(n.body) + "</p>" +
      (n.link ? '<button class="btn line" style="margin-top:8px" data-a="noticeLink" data-u="' + esc(n.link) + '">' + L("Open ›", "খোলো ›") + "</button>" : "") + "</div>").join("");
  return {
    title, nav: false, html,
    after: () => {
      if (list != null) return;
      api("GET", "/notices").then(r => {
        noticeCache = r.status === 200 && r.data && r.data.notices ? (r.data.notices.data || r.data.notices.items || []) : [];
        if (S.acct) { S.acct.unread = 0; save(); }
        const cur = stack[stack.length - 1]; if (cur && cur.v === "notices") render();
        setTimeout(() => { noticeCache = null; }, 0);
      });
    }
  };
};
ACT.noticeLink = d => { const u = d.u; if (/^https?:\/\//.test(u)) { if (NB && NB.openUrl) NB.openUrl(u); else window.open(u, "_blank", "noopener"); } else openWeb(u.charAt(0) === "/" ? u : "/" + u); };

/* ---- live exams: list, sit in the app (answers are saved on the server as you go), ranks after they end ---- */
let examList = null, examRun = null, examTimer = null, clockSkew = 0;
const exLetter = (j, text) => ((/[\u0980-\u09FF]/.test(text) ? LET_BN : LET_EN)[j] || String(j + 1));
const fmtWhen = t => t ? new Date(t).toLocaleString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "short", hour: "numeric", minute: "2-digit" }) : "";
const needAcct = title => ({ title, nav: false, html: '<div class="empty"><div class="art">🏆</div>' + L("Sign in to join live exams and leaderboards.", "লাইভ পরীক্ষা ও লিডারবোর্ডে অংশ নিতে সাইন ইন করো।") + '<p><button class="btn" data-a="toAccount">' + L("Sign in", "সাইন ইন") + "</button></p></div>" });
VIEWS.exams = function () {
  const title = L("Live exams", "লাইভ পরীক্ষা");
  if (!S.acct) return needAcct(title);
  const list = examList;
  let html;
  if (list == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (list.error) html = '<div class="empty"><div class="art">📡</div>' + esc(list.error) + "</div>";
  else if (!list.length) html = '<div class="empty"><div class="art">🏆</div>' + L("No exams for your group right now. You'll see a notice when one is announced.", "এই মুহূর্তে তোমার বিভাগের কোনো পরীক্ষা নেই। ঘোষণা হলে নোটিশ পাবে।") + "</div>";
  else html = list.map(e => {
    const st = e.state, live = e.kind === "live";
    const pill = st === "live" ? '<span class="pill r">' + L("Live now", "এখন চলছে") + "</span>" : st === "upcoming" ? '<span class="pill a">' + L("Upcoming", "আসন্ন") + "</span>" : st === "ended" ? '<span class="pill">' + L("Ended", "শেষ") + "</span>" : '<span class="pill">' + L("Practice exam", "অনুশীলন পরীক্ষা") + "</span>";
    const when = live ? (st === "upcoming" ? L("Starts ", "শুরু ") + fmtWhen(e.starts_at) : L("Ends ", "শেষ ") + fmtWhen(e.ends_at)) : "";
    const act = st === "live" || st === "open" ? '<button class="btn" data-a="exStart" data-id="' + e.id + '">' + (e.attempt_id ? L("Continue", "চালিয়ে যাও") : L("Start", "শুরু করো")) + "</button>"
      : st === "ended" ? '<button class="btn line" data-a="exRanks" data-id="' + e.id + '" data-t="' + esc(e.title) + '">' + L("Ranks", "র‍্যাঙ্ক") + "</button>" : "";
    return '<div class="card"><div class="row" style="align-items:flex-start"><b class="grow">' + esc(e.title) + "</b>" + pill + '</div><div class="small mute" style="margin:4px 0 10px">' + N(e.questions_count || 0) + " " + L("questions", "প্রশ্ন") + " · " + N(e.duration_minutes) + " " + L("min", "মিনিট") + (e.negative_mark ? " · −" + N(e.negative_mark) + " " + L("per wrong", "প্রতি ভুলে") : "") + (when ? " · " + esc(when) : "") + "</div>" + (e.description ? '<p class="small" style="margin:0 0 10px">' + esc(e.description) + "</p>" : "") + act + "</div>";
  }).join("");
  return {
    title, nav: false, html,
    after: () => {
      if (list != null) return;
      api("GET", "/live").then(r => {
        examList = r.status === 200 && r.data ? (r.data.exams || []) : Object.assign([], { error: r.status === 409 ? L("Pick your group in your profile first.", "আগে প্রোফাইলে তোমার বিভাগ বেছে নাও।") : apiErr(r) });
        const cur = stack[stack.length - 1]; if (cur && cur.v === "exams") render();
        setTimeout(() => { examList = null; }, 0);
      });
    }
  };
};
function useSheet(data) {
  if (data.now) clockSkew = new Date(data.now).getTime() - Date.now();
  const prev = examRun;
  examRun = { attempt: data.attempt, qs: data.questions || [], i: prev && prev.attempt.id === data.attempt.id ? prev.i : 0, busy: false };
}
ACT.exStart = async (d, b, takeOver) => {
  if (b) b.disabled = true;
  const r = await api("POST", "/exams/" + d.id + "/start", takeOver ? { take_over: true } : undefined);
  if (b) b.disabled = false;
  const code = r.data && r.data.code;
  if (r.status === 409 && code === "other_device") return ask(L("Open on another device", "অন্য ডিভাইসে খোলা"), L("This exam is open on another phone or browser. Continue here and the other one stops.", "পরীক্ষাটি অন্য ফোন বা ব্রাউজারে খোলা। এখানে চালালে অন্যটি বন্ধ হবে।"), L("Continue here", "এখানে চালাও"), () => ACT.exStart(d, null, true));
  if (r.status === 409 && code === "late_entry") return toast(L("The time to begin this exam has passed.", "এই পরীক্ষায় ঢোকার সময় শেষ।"));
  if ((r.status !== 201 && r.status !== 200) || !r.data || !r.data.attempt) return toast(apiErr(r));
  examRun = null; useSheet(r.data); go("examrun", {});
};
/* Exam managers see how often a student left a live exam, such as switching to another app. */
document.addEventListener("visibilitychange", () => {
  const cur = stack[stack.length - 1];
  if (document.visibilityState === "hidden" && examRun && !examRun.attempt.submitted_at && cur && cur.v === "examrun") api("POST", "/attempts/" + examRun.attempt.id + "/exits");
});
const otherDevice = r => r.status === 409 && r.data && r.data.code === "other_device";
const leftForOtherDevice = () => { toast(L("This exam was opened on another device, so it stopped here.", "পরীক্ষাটি অন্য ডিভাইসে খোলা হয়েছে, তাই এখানে বন্ধ হলো।")); ACT.exDone(); };
const examLeft = () => examRun && examRun.attempt.deadline_at ? Math.max(0, Math.floor((new Date(examRun.attempt.deadline_at).getTime() - (Date.now() + clockSkew)) / 1000)) : 0;
function examTick() {
  const cur = stack[stack.length - 1];
  if (!examRun || !cur || cur.v !== "examrun" || examRun.attempt.submitted_at) { clearInterval(examTimer); examTimer = null; return; }
  const left = examLeft(), el = $("#timer");
  if (el) { el.textContent = "⏱ " + mmss(left); el.classList.toggle("low", left < 60); }
  if (left <= 0 && !examRun.busy) { clearInterval(examTimer); examTimer = null; toast(L("Time's up! Submitting…", "সময় শেষ! জমা দেওয়া হচ্ছে…")); examSubmit(); }
}
VIEWS.examrun = function () {
  if (!examRun) return VIEWS.exams();
  const a = examRun.attempt, qs = examRun.qs, title = esc(a.title);
  if (a.submitted_at) {
    const shown = a.correct != null && a.score != null;
    const html = '<div class="card" style="text-align:center"><div style="font-size:40px">✓</div><h2>' + L("Submitted", "জমা হয়েছে") + "</h2>" +
      (shown ? '<div class="stat"><div><b>' + N(a.score) + "</b><span>" + L("score", "নম্বর") + "</span></div><div><b>" + N(a.correct) + "</b><span>" + L("correct", "সঠিক") + "</span></div><div><b>" + N(a.wrong) + "</b><span>" + L("wrong", "ভুল") + "</span></div></div>"
        : '<p class="small mute">' + L("Scores, answers and ranks open when the exam ends for everyone, so nobody can share the answers.", "সবার পরীক্ষা শেষ হলে নম্বর, উত্তর ও র‍্যাঙ্ক খুলবে, যাতে কেউ উত্তর ছড়াতে না পারে।") + "</p>") +
      '<div class="grid2" style="margin-top:10px">' + (a.exam_id ? '<button class="btn line" data-a="exRanks" data-id="' + a.exam_id + '" data-t="' + title + '">' + L("Ranks", "র‍্যাঙ্ক") + "</button>" : "") + '<button class="btn" data-a="exDone">' + L("Done", "শেষ") + "</button></div></div>" +
      (shown ? qs.map((q, k) => '<div class="card"><div class="small mute">' + N(k + 1) + "</div>" + examBadges(q.sources) + '<div class="qtext" style="margin-top:0">' + esc(q.stem) + "</div>" + q.options.map((o, j) => '<div class="opt ' + (o.is_correct ? "ok" : q.chosen === o.id ? "no" : "") + '" style="cursor:default"><span class="b">' + exLetter(j, q.stem) + "</span><span>" + esc(o.text) + "</span></div>").join("") + (q.explanation ? '<div class="explain">' + esc(q.explanation) + "</div>" : "") + (S.acct ? '<button class="linkbtn small" data-a="gpShare" data-id="' + q.id + '">' + L("Share with a group", "গ্রুপে শেয়ার করো") + "</button>" : "") + "</div>").join("") : "");
    return { title, nav: false, html };
  }
  const q = qs[examRun.i]; if (!q) return { title, html: "" };
  const answered = qs.filter(x => x.chosen != null).length, last = examRun.i === qs.length - 1;
  let html = '<div class="qhead"><span class="pill">' + N(examRun.i + 1) + " / " + N(qs.length) + '</span><span class="small mute grow">' + esc(q.chapter || "") + '</span><span class="timer" id="timer">⏱ ' + mmss(examLeft()) + "</span></div>" +
    '<div class="qnav" id="qnav">' + qs.map((x, k) => '<button class="' + (x.chosen != null ? "d" : "") + (k === examRun.i ? " c" : "") + '" data-a="exJump" data-k="' + k + '">' + N(k + 1) + "</button>").join("") + "</div>" +
    '<div class="qtext">' + esc(q.stem) + "</div>";
  if (q.image) html += '<img src="' + esc(/^https?:/.test(q.image) ? q.image : webLink(q.image)) + '" alt="" style="max-width:100%;border-radius:12px;margin-bottom:10px">';
  q.options.forEach((o, j) => { html += '<button class="opt ' + (q.chosen === o.id ? "sel" : "") + '" data-a="exPick" data-o="' + o.id + '" ' + (examRun.busy ? "disabled" : "") + '><span class="b">' + exLetter(j, q.stem) + "</span><span>" + esc(o.text) + "</span></button>"; });
  html += '<div class="footbar">' + (examRun.i > 0 ? '<button class="btn line" data-a="exMove" data-d="-1">‹</button>' : "") +
    (last ? '<button class="btn grow red" data-a="exSubmit">' + L("Submit", "জমা দাও") + " (" + N(answered) + "/" + N(qs.length) + ")</button>" : '<button class="btn grow" data-a="exMove" data-d="1">' + L("Next", "পরবর্তী") + " ›</button>") + "</div>" +
    (last ? "" : '<button class="btn line block" data-a="exSubmit" style="margin-top:4px">' + L("Submit now", "এখনই জমা দাও") + "</button>") +
    '<p class="tiny mute" style="text-align:center">' + L("Each answer is saved on Prostuti as you tap it. You can change answers until you submit.", "প্রতিটি উত্তর চাপার সাথে সাথে সংরক্ষিত হয়। জমা দেওয়ার আগে উত্তর বদলাতে পারবে।") + "</p>";
  return {
    title, nav: false, html,
    after: () => { const n = $("#qnav .c"); if (n) n.scrollIntoView({ block: "nearest", inline: "center" }); if (!examTimer) examTimer = setInterval(examTick, 1000); }
  };
};
ACT.exJump = d => { examRun.i = Number(d.k); render(); window.scrollTo(0, 0); };
ACT.exMove = d => { examRun.i = Math.max(0, Math.min(examRun.qs.length - 1, examRun.i + Number(d.d))); render(); window.scrollTo(0, 0); };
ACT.exPick = async d => {
  const q = examRun.qs[examRun.i], opt = Number(d.o);
  if (examRun.busy || q.chosen === opt) return;
  const was = q.chosen; q.chosen = opt; examRun.busy = true; render();
  const r = await api("PUT", "/attempts/" + examRun.attempt.id + "/answers/" + q.id, { option_id: opt });
  examRun.busy = false;
  if (r.status === 200 && r.data && r.data.attempt) useSheet(r.data);
  else if (otherDevice(r)) return leftForOtherDevice();
  else { q.chosen = was; toast(apiErr(r, "option_id")); if (r.status === 409) return examSubmit(); }
  render();
};
async function examSubmit() {
  if (!examRun || examRun.busy) return;
  examRun.busy = true;
  const r = await api("POST", "/attempts/" + examRun.attempt.id + "/submission");
  examRun.busy = false;
  if (r.status === 200 && r.data && r.data.attempt) { useSheet(r.data); if (r.data.attempt.mode === "battle") return ACT.exDone(); render(); window.scrollTo(0, 0); return; }
  if (otherDevice(r)) return leftForOtherDevice();
  toast(apiErr(r));
}
ACT.exSubmit = () => {
  const left = examRun.qs.filter(x => x.chosen == null).length;
  ask(L("Submit exam?", "পরীক্ষা জমা দেবে?"), left ? L(left + " question(s) unanswered.", N(left) + "টি প্রশ্নের উত্তর দেওয়া হয়নি।") : L("All questions answered.", "সব প্রশ্নের উত্তর দেওয়া হয়েছে।"), L("Submit", "জমা দাও"), examSubmit);
};
ACT.exDone = () => { examRun = null; stack = stack.filter(x => x.v !== "examrun"); render(); };

/* ---- ranks: one exam's ranks once it ends, or the weekly board for the student's group ---- */
let rankCache = null;
VIEWS.ranks = function (p) {
  const title = p.exam ? esc(p.t || L("Ranks", "র‍্যাঙ্ক")) : L("Weekly leaderboard", "সাপ্তাহিক লিডারবোর্ড");
  if (!S.acct) return needAcct(title);
  const d = rankCache, me = S.acct.user ? S.acct.user.id : 0;
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else if (d.open === false) html = '<div class="empty"><div class="art">⏳</div>' + L("Ranks appear when the merit list is published after the exam ends: ", "পরীক্ষা শেষে মেধাতালিকা প্রকাশ হলে র‍্যাঙ্ক দেখা যাবে: ") + esc(fmtWhen(d.opens_at)) + "</div>";
  else {
    const row = r => '<div class="li"' + (r.user_id === me ? ' style="background:var(--pri-soft)"' : "") + '><span class="num">' + N(r.rank) + '</span><span class="t"><b>' + esc(r.name) + "</b><span>" + esc(r.district || "") + "</span></span><b>" + N(p.exam ? r.score : r.correct) + "</b></div>";
    const ranks = d.ranks || [];
    html = (d.mine ? '<div class="card row"><span class="grow">' + L("Your rank", "তোমার র‍্যাঙ্ক") + "</span><b style=\"font-size:22px\">#" + N(d.mine.rank) + "</b></div>" : "") +
      (ranks.length ? '<div class="list card" style="padding:0">' + ranks.map(row).join("") + "</div>" : '<div class="empty">' + L("Nobody on the board yet. Answer questions to get on it!", "বোর্ডে এখনো কেউ নেই। প্রশ্নের উত্তর দিয়ে উঠে পড়ো!") + "</div>") +
      (p.exam ? "" : '<p class="tiny mute" style="text-align:center">' + L("Counts correct answers since Saturday, including practice synced from this app.", "শনিবার থেকে সঠিক উত্তর গোনা হয়, এই অ্যাপ থেকে সিঙ্ক হওয়া অনুশীলনসহ।") + "</p>");
  }
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", p.exam ? "/exams/" + p.exam + "/leaderboard" : "/leaderboard").then(r => {
        rankCache = r.status === 200 && r.data ? r.data : { error: r.status === 409 ? L("Pick your group in your profile first.", "আগে প্রোফাইলে তোমার বিভাগ বেছে নাও।") : apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "ranks") render();
        setTimeout(() => { rankCache = null; }, 0);
      });
    }
  };
};
ACT.exRanks = d => go("ranks", { exam: d.id, t: d.t });

/* ---- quests: today's, this week's and the season's goals with progress, badges, and pictures to share ---- */
let questCache = null;
VIEWS.quests = function () {
  const title = L("Quests", "কোয়েস্ট");
  if (!S.acct) return needAcct(title);
  const d = questCache;
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else {
    const per = { day: L("Today", "আজ"), week: L("This week", "এই সপ্তাহ"), season: L("Season", "মৌসুম") };
    html = (d.quests || []).map(q => '<div class="card"' + (q.completed_at ? ' style="background:var(--pri-soft)"' : "") + '><div class="row"><b class="grow">' + esc(bn() ? q.title_bn : q.title_en) + '</b><span class="tiny mute">' + per[q.period] + "</span></div>" +
      '<div class="bar" style="margin:8px 0"><i style="width:' + Math.round(100 * q.progress / q.target) + '%"></i></div><div class="row small"><span class="grow">' + N(q.progress) + " / " + N(q.target) + '</span><span class="mute">' + (q.completed_at ? L("Done!", "শেষ!") : "+" + N(q.xp) + " XP") + (q.badge ? " · " + esc(q.badge.icon) : "") + "</span></div></div>").join("") ||
      '<div class="empty">' + L("No quests are running right now.", "এখন কোনো কোয়েস্ট চলছে না।") + "</div>";
    if ((d.badges || []).length) html += '<h3 style="margin:16px 4px 8px">' + L("Badges", "ব্যাজ") + '</h3><div class="card">' + d.badges.map(b => '<span class="pill" style="margin:3px">' + esc(b.badge.icon) + " " + esc(bn() ? b.badge.name_bn : b.badge.name_en) + "</span>").join("") + "</div>";
    if ((d.cards || []).length) html += '<h3 style="margin:16px 4px 8px">' + L("Share", "শেয়ার করো") + "</h3>" + d.cards.map(c => '<button class="btn line block" style="margin-bottom:6px" data-a="shareCard" data-u="' + esc(c.url) + '">📤 ' + esc(bn() ? c.title_bn : c.title_en) + "</button>").join("");
  }
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", "/quests").then(r => {
        questCache = r.status === 200 && r.data ? r.data : { error: apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "quests") render();
        setTimeout(() => { questCache = null; }, 0);
      });
    }
  };
};
ACT.shareCard = d => { if (NB && NB.openUrl) NB.openUrl(d.u); else window.open(d.u, "_blank", "noopener"); };

/* ---- friends: friend code, requests, challenges (the same 10 questions, played in the exam screen), study groups.
   Friends see names only. A friend can also be found by picking one contact, if they agreed to be found. ---- */
// One student in a list: a dot when online, then class and school. Searching asks again after a short pause.
const personRow = (p, buttons) => {
  const about = [bn() ? p.track_bn : p.track_en, bn() ? p.school_bn : p.school_en].filter(Boolean).map(esc);
  if (p.online) about.unshift('<em style="color:var(--pri);font-style:normal;font-weight:700">● ' + L("Online", "অনলাইন") + "</em>");
  return '<div class="li" style="padding:9px 0"><span class="t"><b>' + esc(p.name) + "</b><span>" + about.join(" · ") + "</span></span>" + buttons + "</div>";
};
const searchBox = (id, value) => '<input id="' + id + '" type="search" class="in" maxlength="100" style="margin-top:8px" value="' + esc(value || "") + '" placeholder="' + L("Search by name, school or college", "নাম, স্কুল বা কলেজ দিয়ে খোঁজো") + '" aria-label="' + L("Search by name, school or college", "নাম, স্কুল বা কলেজ দিয়ে খোঁজো") + '">';
let searchWait = null;
function onSearch(id, look) {
  const el = $("#" + id);
  if (el) el.oninput = () => { clearTimeout(searchWait); searchWait = setTimeout(() => look(el.value.trim()), 400); };
}
const noStudent = () => '<p class="small mute" style="margin-bottom:0">' + L("No student found.", "কোনো শিক্ষার্থী পাওয়া যায়নি।") + "</p>";
const moreButton = (act, n) => '<button class="btn line block" style="margin-top:8px" data-a="' + act + '" data-n="' + n + '">' + L("Show more", "আরও দেখাও") + "</button>";
const cancelAsk = p => '<button class="btn line" data-a="frCancel" data-id="' + p.user_id + '">' + L("Cancel request", "অনুরোধ বাতিল করো") + "</button>";
const peopleHtml = d => d.people.map(p => personRow(p, p.asked ? cancelAsk(p) : '<button class="linkbtn small" data-a="userReport" data-place="friends" data-id="' + p.user_id + '" data-n="' + esc(p.name) + '">' + L("Report", "রিপোর্ট") + '</button><button class="btn" data-a="frAsk" data-id="' + p.user_id + '">' + L("Add friend", "বন্ধু করো") + "</button>")).join("") + (d.people.length ? "" : noStudent()) + (d.more_people ? moreButton("frMore", d.people.length) : "");
let friendText = "";
async function lookPeople(text, shown) {
  friendText = text;
  const r = await api("GET", "/friends?q=" + encodeURIComponent(text) + "&shown=" + (shown || 0)), box = $("#frPeople");
  if (text === friendText && box && r.status === 200 && r.data && r.data.people) box.innerHTML = peopleHtml(r.data);
}
ACT.frMore = d => lookPeople(friendText, d.n);
ACT.frAsk = async (d, b) => { b.disabled = true; const r = await api("POST", "/friends", { user_id: Number(d.id) }); if (r.status !== 201) { b.disabled = false; return toast(apiErr(r, "user_id")); } if (r.data && r.data.accepted) { toast(L("You are now friends", "তোমরা এখন বন্ধু")); return render(); } toast(L("Friend request sent", "বন্ধুত্বের অনুরোধ পাঠানো হয়েছে")); b.outerHTML = cancelAsk({ user_id: d.id }); };
ACT.frCancel = async (d, b) => { b.disabled = true; const r = await frDo("DELETE", "/friend-requests/" + d.id); if (!r) { b.disabled = false; return; } toast(r.data && r.data.cancelled ? L("Friend request cancelled", "বন্ধুত্বের অনুরোধ বাতিল হয়েছে") : L("This request was already answered", "এই অনুরোধের উত্তর আগেই এসেছে")); };
ACT.frListed = (d, el) => frDo("PUT", "/me/findable", { listed: !!el.checked });
let friendCache = null;
VIEWS.friends = function () {
  const title = L("Friends", "বন্ধুরা");
  if (!S.acct) return needAcct(title);
  const d = friendCache;
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else {
    const row = (t, btns) => '<div class="li"><span class="t"><b>' + t + "</b></span>" + btns + "</div>";
    html = "";
    if (d.requests.length) html += '<div class="list card" style="padding:0">' + d.requests.map(f => row(esc(f.name) + " " + L("wants to be friends", "বন্ধু হতে চায়"), '<button class="btn" data-a="frAccept" data-id="' + f.friendship_id + '">' + L("Accept", "গ্রহণ") + "</button>")).join("") + "</div>";
    if (d.student_list) html += '<div class="card"><h3 style="margin:0">' + L("Find students", "শিক্ষার্থী খোঁজো") + "</h3>" + searchBox("frSearch", "") + '<div id="frPeople">' + peopleHtml(d) + '</div><label class="row small" style="margin-top:10px"><input type="checkbox" data-a="frListed"' + (d.listed ? " checked" : "") + "> " + L("Show me to other students: my name, class, school and when I am online", "অন্য শিক্ষার্থীদের আমাকে দেখাও: আমার নাম, শ্রেণি, স্কুল ও কখন অনলাইনে আছি") + "</label></div>";
    if (d.sent && d.sent.length) html += '<div class="card"><h3 style="margin:0">' + L("Requests you sent", "তোমার পাঠানো অনুরোধ") + "</h3>" + d.sent.map(f => personRow(f, cancelAsk(f))).join("") + "</div>";
    if (d.friends.length) html += '<div class="card"><h3 style="margin:0">' + L("Your friends", "তোমার বন্ধুরা") + "</h3>" + d.friends.map(f => personRow(f, d.chat_on ? chatButton(f.user_id) : "")).join("") + "</div>";
    html += '<div class="card"><h3 style="margin:0 0 4px">' + L("Find one exact person", "নির্দিষ্ট একজনকে খোঁজো") + '</h3><div class="small mute">' + L("Your friend code", "তোমার ফ্রেন্ড কোড") + '</div><div style="font-size:28px;font-weight:800;letter-spacing:4px">' + esc(d.code) + "</div>" +
      '<div class="row" style="margin-top:8px"><input id="fcode" class="grow" placeholder="' + L("Friend's code", "বন্ধুর কোড") + '" autocapitalize="characters"><button class="btn" data-a="frAdd">' + L("Add", "যোগ") + "</button></div>" +
      (NB && NB.pickPhone ? '<button class="btn line block" style="margin-top:8px" data-a="frPick">📇 ' + L("Find a friend from contacts", "কন্টাক্ট থেকে বন্ধু খোঁজো") + "</button>" : "") +
      '<label class="row small" style="margin-top:8px"><input type="checkbox" data-a="frFindable"' + (d.findable ? " checked" : "") + "> " + L("Let friends with my number find me", "যাদের কাছে আমার নম্বর আছে তারা আমাকে খুঁজে পাবে") + "</label></div>";
    html += '<h3 style="margin:16px 4px 8px">' + L("Challenges", "চ্যালেঞ্জ") + "</h3>";
    html += d.challenges.map(c => '<div class="card"><div class="row"><b class="grow">' + esc(c.for_me ? c.theirs.name + L(" challenged you", " তোমাকে চ্যালেঞ্জ করেছে") : L("You challenged ", "তুমি চ্যালেঞ্জ করেছ ") + c.theirs.name) + '</b><span class="tiny mute">' + esc(bn() ? c.subject_bn : c.subject) + "</span></div>" +
      (c.done ? '<div class="stat"><div><b>' + N(c.mine.correct) + "</b><span>" + L("You", "তুমি") + "</span></div><div><b>" + N(c.theirs.correct) + "</b><span>" + esc(c.theirs.name) + "</span></div></div>"
        : !c.mine.finished ? '<button class="btn" style="margin-top:8px" data-a="frPlay" data-id="' + c.id + '" data-mine="' + (c.for_me ? "" : c.attempt_id) + '">' + (c.mine.started ? L("Continue", "চালিয়ে যাও") : L("Play", "খেলো")) + "</button>"
        : '<p class="small mute">' + L("Waiting for your friend to finish.", "বন্ধুর শেষ করার অপেক্ষা।") + "</p>") + "</div>").join("");
    if (d.friends.length) html += '<div class="card"><div class="row"><select id="frWho" class="grow">' + d.friends.map(f => '<option value="' + f.user_id + '">' + esc(f.name) + "</option>").join("") + '</select><select id="frSub" class="grow">' + d.subjects.map(x => '<option value="' + x.id + '">' + esc(bn() ? x.name_bn : x.name_en) + "</option>").join("") + '</select></div><button class="btn block" style="margin-top:8px" data-a="frChallenge">' + L("Challenge: 10 questions", "চ্যালেঞ্জ: ১০টি প্রশ্ন") + "</button></div>";
    else html += '<div class="empty">' + L("Add a friend to challenge them.", "চ্যালেঞ্জ করতে আগে বন্ধু যোগ করো।") + "</div>";
    // An older server does not send groups_on: groups are on there.
    if (d.groups_on !== false) html += '<div class="row" style="margin:16px 4px 8px"><h3 class="grow" style="margin:0">' + L("Study groups", "স্টাডি গ্রুপ") + '</h3><button class="linkbtn small" data-a="go" data-v="groups">' + L("Start or find a group", "গ্রুপ খোলো বা খোঁজো") + " ›</button></div>" + groupInvites(d) + d.groups.map(g => groupCard(g, "gpOpen")).join("");
  }
  return {
    title, nav: false, html,
    after: () => {
      friendText = "";
      onSearch("frSearch", text => lookPeople(text));
      if (d != null) return;
      api("GET", "/friends").then(r => {
        friendCache = r.status === 200 && r.data ? r.data : { error: r.status === 409 ? L("Pick your group in your profile first.", "আগে প্রোফাইলে তোমার বিভাগ বেছে নাও।") : apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "friends") render();
        setTimeout(() => { friendCache = null; }, 0);
      });
    }
  };
};
const frDo = async (method, path, body, ok, field) => {
  const r = await api(method, path, body);
  if (r.status >= 200 && r.status < 300) { if (ok) toast(ok); render(); return r; }
  toast(apiErr(r, field)); return null;
};
ACT.frAdd = () => { const v = ($("#fcode") || {}).value || ""; if (v.trim()) frDo("POST", "/friends", { code: v.trim() }, L("Friend request sent", "বন্ধুত্বের অনুরোধ পাঠানো হয়েছে"), "code"); };
ACT.frAccept = d => frDo("PUT", "/friends/" + d.id, null, L("You are now friends", "তোমরা এখন বন্ধু"));
ACT.frFindable = (d, el) => frDo("PUT", "/me/findable", { findable: !!el.checked });
ACT.frPick = () => { window.__phonePicked = async num => { if (!num) return; const r = await api("POST", "/friend-matches", { phones: [num] }); const f = r.data && r.data.students && r.data.students[0]; toast(f ? L(f.name + " is on Prostuti. Ask for their friend code!", f.name + " প্রস্তুতিতে আছে। তার ফ্রেন্ড কোড চেয়ে নাও!") : L("Not found. They may not have agreed to be found.", "পাওয়া যায়নি। হয়তো সে খুঁজে পাওয়ার অনুমতি দেয়নি।")); }; NB.pickPhone(); };
ACT.frChallenge = async (d, b) => { b.disabled = true; const r = await api("POST", "/challenges", { friend_id: Number($("#frWho").value), subject_id: Number($("#frSub").value) }); b.disabled = false; if (r.status === 201 && r.data && r.data.attempt) { examRun = null; useSheet(r.data); go("examrun", {}); } else toast(apiErr(r, "friend_id")); };
ACT.frPlay = async (d, b) => { b.disabled = true; const r = d.mine ? await api("GET", "/attempts/" + d.mine) : await api("POST", "/challenges/" + d.id + "/attempt"); b.disabled = false; if (r.status === 200 && r.data && r.data.attempt) { examRun = null; useSheet(r.data); go("examrun", {}); } else toast(apiErr(r)); };
ACT.grJoin = async () => { const v = ($("#grCode") || {}).value || "", r = v.trim() && await frDo("POST", "/groups/join", { code: v.trim() }, "", "code"); if (r) toast(r.data && r.data.pending ? L("Sent. The leader will let you in.", "পাঠানো হয়েছে। লিডার তোমাকে গ্রুপে নেবে।") : L("You joined the group", "গ্রুপে যোগ দিয়েছ")); };
ACT.userReport = d => ask(L("Report " + d.n + "?", d.n + "-কে রিপোর্ট করবে?"), L("Tell the Prostuti team this student was unkind or unsafe. They will not know it was you.", "প্রস্তুতি টিমকে জানাও এই শিক্ষার্থী খারাপ বা অনিরাপদ আচরণ করেছে। সে জানবে না তুমি জানিয়েছ।"), L("Report", "রিপোর্ট"), () => frDo("POST", "/users/" + d.id + "/reports", { place: d.place || "group" }, L("Thank you. Our team will look into it.", "ধন্যবাদ, আমাদের টিম দেখবে।")));
ACT.grReport = d => ask(L("Report this group?", "গ্রুপটি রিপোর্ট করবে?"), L("Our team will look at it.", "আমাদের টিম দেখবে।"), L("Report", "রিপোর্ট"), () => frDo("POST", "/groups/" + d.id + "/reports", {}, L("Thank you", "ধন্যবাদ")));

/* ---- private chats: with friends and with the teachers of the student's classes. The server decides who may write to
   whom, and whether they type or send ready-made messages. An open chat asks for news every few seconds. ---- */
let chatCache = null, chatNow = null, chatTimer = null, chatOlder = 0, chatText = "", chatOut = [], chatFile = null, chatErr = "";
const chatButton = id => '<button class="btn line" data-a="chStart" data-id="' + id + '">💬 ' + L("Message", "বার্তা") + "</button>";
// The way to the chats: a round button over the bottom bar, with how many have something new.
function chatBubble() {
  const n = S.acct.chats || 0, name = L("Messages", "বার্তা");
  return '<button class="bubble" data-a="go" data-v="dms" aria-label="' + name + (n ? L(", " + N(n) + " new", ", " + N(n) + "টি নতুন") : "") + '"><svg viewBox="0 0 24 24" width="28" height="28" aria-hidden="true"><path d="M12 3C6.8 3 3 6.7 3 11.400c0 2.500 1.100 4.700 2.900 6.200V21l3.100-1.700c.9.300 1.900.4 3 .4 5.200 0 9-3.700 9-8.300S17.200 3 12 3Z" fill="currentColor"/><path d="M8 11.500h.01M12 11.500h.01M16 11.500h.01" stroke="var(--pri)" stroke-width="2.4" stroke-linecap="round"/></svg>' + (n ? "<b>" + N(n) + "</b>" : "") + "</button>";
}
const upAm = s => s.replace(/[ap]m$/, x => x.toUpperCase());
const chatTime = at => upAm(new Date(at).toLocaleString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "short", hour: "numeric", minute: "2-digit", hour12: true }));
const chatWords = m => esc(bn() && m.body_bn ? m.body_bn : m.body);
function openChat(id) { chatNow = null; chatOlder = 0; chatText = ""; chatOut = []; chatFile = null; chatErr = ""; go("dm", { id: Number(id) }); }
ACT.chOpen = d => openChat(d.id);
ACT.chStart = async (d, b) => { b.disabled = true; const r = await api("POST", "/chats", { user_id: Number(d.id) }); b.disabled = false; if (r.status === 201 && r.data) openChat(r.data.id); else toast(apiErr(r, "chat")); };
VIEWS.dms = function () {
  const title = L("Messages", "বার্তা"), d = chatCache;
  if (!S.acct) return needAcct(title);
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else {
    html = d.chats.length ? '<div class="list card" style="padding:0">' + d.chats.map(c => '<button class="li" data-a="chOpen" data-id="' + c.id + '">' + chatFace(c.name, c.online) + '<span class="t"><b>' + esc(c.name) + '</b><span style="display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + (c.mine ? L("You: ", "তুমি: ") : "") + (c.type === "file" ? "📎 " + (c.body ? "" : L("Photo or file", "ছবি বা ফাইল")) : "") + chatWords(c) + '</span><span class="tiny' + (c.online ? " here" : "") + '" style="display:block">' + chatHere(c) + '</span></span><span class="tiny mute">' + chatLast(c.last_at) + "</span>" + (c.unread ? '<span class="pill r">' + N(c.unread) + "</span>" : "") + "</button>").join("") + "</div>" : '<div class="empty"><div class="art">💬</div>' + L("No messages yet.", "এখনো কোনো বার্তা নেই।") + "</div>";
    html += '<div class="card"><h3 style="margin:0">' + L("New chat", "নতুন চ্যাট") + "</h3>" + (d.contacts.length ? d.contacts.map(c => '<div class="li" style="padding:9px 0">' + chatFace(c.name) + '<span class="t"><b>' + esc(c.name) + "</b><span>" + (c.kind === "class" ? L("Teacher", "শিক্ষক") + " · " + esc(c.about) : L("Friend", "বন্ধু")) + "</span></span>" + chatButton(c.user_id) + "</div>").join("")
      : '<p class="small mute">' + L("You can write to your friends and to the teachers of your classes.", "তুমি তোমার বন্ধুদের ও তোমার ক্লাসের শিক্ষকদের লিখতে পারো।") + '</p><button class="btn line block" data-a="go" data-v="friends">' + L("Find friends", "বন্ধু খোঁজো") + "</button>") + "</div>";
  }
  return {
    title, nav: false, html,
    right: d && d.privacy ? '<button class="iconbtn" data-a="chPrivacy" aria-label="' + L("My chat privacy", "আমার চ্যাটের গোপনীয়তা") + '">⚙️</button>' : "",
    after: () => {
      if (d != null) { chatMine = d; return; }
      const who = S.acct.token;
      api("GET", "/chats").then(r => {
        if (!S.acct || S.acct.token !== who) return;
        chatCache = r.status === 200 && r.data ? r.data : { error: apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "dms") render();
        setTimeout(() => { chatCache = null; }, 0);
      });
    }
  };
};
// What the people someone chats with see, and whether friends can write to them.
let chatMine = null;
ACT.chPrivacy = () => {
  const p = chatMine.privacy, box = (k, name, off) => '<label class="row" style="margin:12px 0;align-items:flex-start"><input type="checkbox" id="cp_' + k + '" style="width:22px;height:22px;flex:none"' + (p[k] ? " checked" : "") + "><span><b>" + name + '</b><span class="small mute" style="display:block">' + off + "</span></span></label>";
  modal('<h3 style="margin:0">' + L("My chat privacy", "আমার চ্যাটের গোপনীয়তা") + "</h3>" +
    box("presence", L("Show when I am online", "আমি অনলাইনে থাকলে দেখাও"), L("Off: people you chat with do not see Online or your last seen time.", "বন্ধ থাকলে যাদের সাথে চ্যাট করো তারা অনলাইন বা শেষ কখন ছিলে তা দেখবে না।")) +
    box("receipts", L("Show when I have read a message", "আমি বার্তা পড়েছি কি না দেখাও"), L("Off: people you chat with do not see the two ticks.", "বন্ধ থাকলে যাদের সাথে চ্যাট করো তারা দুই টিক দেখবে না।")) +
    (p.whom === "friends" ? box("writes", L("Friends can chat with me", "বন্ধুরা আমার সাথে চ্যাট করতে পারবে"), L("Off: you and your friends cannot write to each other.", "বন্ধ থাকলে তুমি ও তোমার বন্ধুরা একে অপরকে লিখতে পারবে না।")) : "") +
    '<p class="small mute">' + L("Prostuti admins always see these.", "প্রস্তুতির অ্যাডমিনরা এগুলো সবসময় দেখতে পায়।") + (chatMine.team_reads ? " " + L("To keep everyone safe, they can also read chats.", "সবার নিরাপত্তার জন্য তারা চ্যাটও পড়তে পারে।") : "") + "</p>" +
    '<button class="btn block" data-a="chPrivacySave">' + L("Save", "সেভ করো") + '</button><button class="btn line block" style="margin-top:8px" data-a="closeModal">' + L("Cancel", "বাতিল") + "</button>");
};
ACT.chPrivacySave = async (d, b) => {
  const p = { presence: $("#cp_presence").checked, receipts: $("#cp_receipts").checked };
  if ($("#cp_writes")) p.writes = $("#cp_writes").checked;
  b.disabled = true; const r = await api("PUT", "/chat-privacy", p); b.disabled = false;
  if (r.status < 200 || r.status >= 300) return toast(apiErr(r));
  closeModal(); toast(L("Saved", "সেভ হয়েছে")); render();
};
let chatAsk = 0;
async function chatLook(id) {
  const ask = ++chatAsk, r = await api("GET", "/chats/" + id + "?shown=" + chatOlder), cur = stack[stack.length - 1];
  // An answer asked for before a newer one, or before something was sent, is too old to show.
  if (ask !== chatAsk || !cur || cur.v !== "dm" || cur.p.id !== id) return;
  const before = JSON.stringify(chatNow);
  if (r.status === 200 && r.data) chatNow = r.data.chat;
  else if (!chatNow) chatNow = { error: apiErr(r) };
  if (S.acct && r.status === 200) S.acct.chats = r.data.chats.filter(c => c.unread && !c.muted).length;
  if (JSON.stringify(chatNow) === before) return;
  chatDraw();
}
const chatEnd = () => window.scrollTo(0, document.body.scrollHeight);
const chatLow = () => window.scrollY + window.innerHeight > document.body.scrollHeight - 160;
let chatFoot = "", chatFirst = 0;
// Draws only what changed, so that the box, its keyboard and a half-written Bangla word stay as they are.
function chatDraw() {
  const log = $("#dmLog"), c = chatNow;
  if (!log || !c || c.error) { render(); chatEnd(); return; }
  const low = chatLow(), y = window.scrollY, tall = document.body.scrollHeight, first = chatFirst;
  log.innerHTML = dmLog(c);
  $("#dmSub").textContent = dmSub(c);
  const foot = dmFoot(c);
  if (foot !== chatFoot) {
    const writing = document.activeElement === $("#chText");
    $("#dmFoot").innerHTML = chatFoot = foot;
    dmBind();
    if (writing && $("#chText")) $("#chText").focus();
  } else dmText();
  // Someone reading older messages stays where they are, also when even older ones come in above.
  if (low) chatEnd(); else window.scrollTo(0, first !== chatFirst ? y + document.body.scrollHeight - tall : y);
}
// A photo or file on a message, and when it is deleted.
function chatFileHtml(m) {
  const f = m.file; if (!f) return "";
  if (f.gone) return '<i class="dim">⏱ ' + (f.image ? L("This photo was deleted.", "ছবিটি মুছে গেছে।") : L("This file was deleted.", "ফাইলটি মুছে গেছে।")) + "</i>";
  return (f.image ? '<img data-a="chPhoto" data-id="' + m.id + '" src="' + esc(f.url) + '" alt="' + esc(f.name) + '" width="' + f.width + '" height="' + f.height + '">' : "<b>📄 " + esc(f.name) + "</b>") +
    '<span class="when">' + L("Will be deleted on " + chatTime(f.expires_at), chatTime(f.expires_at) + "-এ মুছে যাবে") + "</span>";
}
const chatClock = at => upAm(new Date(at).toLocaleTimeString(bn() ? "bn-BD" : "en-GB", { hour: "numeric", minute: "2-digit", hour12: true }));
function chatDay(at) {
  const day = new Date(at), ago = Math.round((new Date().setHours(0, 0, 0, 0) - new Date(day).setHours(0, 0, 0, 0)) / 86400000);
  return ago === 0 ? L("Today", "আজ") : ago === 1 ? L("Yesterday", "গতকাল") : day.toLocaleDateString(bn() ? "bn-BD" : "en-GB", { day: "numeric", month: "long" });
}
// The time of a message today, and the day of an older one.
const chatLast = at => chatDay(at) === L("Today", "আজ") ? chatClock(at) : chatDay(at);
const chatFace = (name, online) => '<span class="face" aria-hidden="true">' + esc(Array.from(name)[0] || "").toUpperCase() + (online ? "<i></i>" : "") + "</span>";
const TICK = '<svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 12.5 7 17.5 16.5 7"/>', SEEN_TICK = '<path d="M11.5 16.5 12.500 17.5 22 7"/>';
const chatTick = seen => '<span role="img" aria-label="' + (seen ? L("Seen", "দেখেছে") : L("Sent", "পাঠানো হয়েছে")) + '">' + TICK + (seen ? SEEN_TICK : "") + "</svg></span>";
const chatWaiting = (o, i) => '<div class="dmrow me end"><div class="msg dm u' + (o.file && o.file.image ? " pic" : "") + '" style="opacity:.7">' + (o.file ? (o.file.image ? '<img src="' + o.file.data + '" alt="">' : "📄 " + esc(o.file.name) + " ") : "") + esc(o.text) + (o.failed ? "" : '<span class="at">' + L("Sending…", "পাঠানো হচ্ছে…") + "</span>") + "</div>" +
  (o.failed ? '<span class="tiny mute">' + L("Not sent", "পাঠানো যায়নি") + ' <button class="linkbtn small" data-a="chAgain" data-i="' + i + '">' + L("Send again", "আবার পাঠাও") + '</button> <button class="linkbtn small" data-a="chDrop" data-i="' + i + '">' + L("Remove", "বাদ দাও") + "</button></span>" : "") + "</div>";
// Messages of one writer within five minutes stand close together, and the last one points to its writer.
const chatTogether = (a, b) => a && b && a.mine === b.mine && new Date(b.created_at) - new Date(a.created_at) < 300000 && chatDay(a.created_at) === chatDay(b.created_at);
const chatHere = c => !c.shown ? L("Last seen is hidden", "শেষ কখন ছিল তা লুকানো") : c.online ? L("Online", "অনলাইন") : !c.last_seen_at ? L("Offline", "অফলাইন")
  : L("Last seen ", "শেষ দেখা গেছে ") + chatDay(c.last_seen_at) + ", " + chatClock(c.last_seen_at);
const dmSub = c => c.typing ? L("typing…", "লিখছে…") : [c.team && L("Prostuti team", "প্রস্তুতি টিম"), !c.stopped && chatHere(c)].filter(Boolean).join(" · ");
const chatRead = () => L("To keep everyone safe, Prostuti admins can read the messages in this chat.", "সবার নিরাপত্তার জন্য প্রস্তুতির অ্যাডমিনরা এই চ্যাটের বার্তা পড়তে পারে।");
function dmLog(c) {
  chatFirst = c.messages.length ? c.messages[0].id : 0;
  return (c.more ? '<button class="btn line" style="align-self:center;min-height:40px;margin-bottom:10px" data-a="chOlder">' + L("Show older messages", "পুরোনো বার্তা দেখাও") + "</button>" : "") +
    '<p class="dmnote">' + (c.team_reads ? chatRead() : c.kind === "class" ? L("To keep students safe, the Prostuti team can read chats between teachers and students.", "শিক্ষার্থীদের নিরাপত্তার জন্য প্রস্তুতি টিম শিক্ষক ও শিক্ষার্থীর চ্যাট পড়তে পারে।") : L("If someone reports a message, the Prostuti team can read it.", "কেউ কোনো বার্তা রিপোর্ট করলে প্রস্তুতি টিম সেটি পড়তে পারে।")) + (c.typed ? " " + L("No phone numbers, emails or links.", "ফোন নম্বর, ইমেইল বা লিংক দেওয়া যাবে না।") : "") + "</p>" +
    c.messages.map((m, i) => {
      const before = c.messages[i - 1], end = !chatTogether(m, c.messages[i + 1]), pic = m.file && m.file.image && !m.file.gone;
      return (!before || chatDay(before.created_at) !== chatDay(m.created_at) ? '<span class="dmday">' + chatDay(m.created_at) + "</span>" : "") +
        '<div class="dmrow ' + (m.mine ? "me" : "") + (end ? " end" : "") + '"><button class="msg dm ' + (m.mine ? "u" : "a") + (pic ? " pic" : "") + '" data-a="chMore" data-id="' + m.id + '">' + chatFileHtml(m) + "<span>" + chatWords(m) + '</span><span class="at">' + (m.edited ? L("edited", "সম্পাদিত") + " · " : "") + chatClock(m.created_at) + (m.mine ? chatTick(m.id <= c.seen_id) : "") + "</span></button>" +
        (m.hidden ? '<div class="tiny mute">' + L("Only you can see this. Our team is checking it.", "শুধু তুমি এটি দেখছ। আমাদের টিম যাচাই করছে।") + "</div>" : "") + (m.worry ? '<div class="card small" style="margin:6px 0 0">' + esc(bn() ? c.help_bn : c.help_en) + "</div>" : "") + "</div>";
    }).join("") + chatOut.map(chatWaiting).join("") + (c.typing ? '<div class="dmrow end"><div class="msg dm a dots" aria-label="' + L("typing…", "লিখছে…") + '"><i></i><i></i><i></i></div></div>' : "");
}
// The box to write in. What is in it stays out of this text, so that writing does not draw it again.
function dmFoot(c) {
  if (c.stopped) return '<div class="card row" style="margin:0"><span class="grow small">' + L("You stopped messages in this chat.", "তুমি এই চ্যাটে বার্তা বন্ধ করেছ।") + '</span><button class="btn line" data-a="chStop" data-on="">' + L("Allow again", "আবার চালু করো") + "</button></div>";
  if (!c.open) return '<div class="card small mute" style="margin:0;text-align:center">' + L("You cannot write in this chat right now.", "এই চ্যাটে এখন লেখা যাবে না।") + "</div>";
  const write = L("Write a message", "বার্তা লেখো"), send = L("Send", "পাঠাও"), add = L("Send a photo or file", "ছবি বা ফাইল পাঠাও");
  return (chatErr ? '<p class="dmbad" role="alert">' + esc(chatErr) + "</p>" : "") +
    (c.typed ? "" : '<p class="tiny mute" style="margin:0 0 6px;text-align:center">' + L("Tap a message to send it", "পাঠাতে একটি বার্তায় চাপ দাও") + "</p>") +
    (chatFile && c.files ? '<div class="card row" style="margin:0 0 8px;padding:8px">' + (chatFile.image ? '<img src="' + chatFile.data + '" alt="" style="width:52px;height:52px;object-fit:cover;border-radius:10px">' : '<span style="font-size:28px">📄</span>') + '<span class="grow small" style="overflow-wrap:anywhere"><b>' + esc(chatFile.name) + '</b><span class="tiny mute" style="display:block">' + L("Photos and files are deleted after " + N(c.files.hours) + " hours.", "ছবি ও ফাইল " + N(c.files.hours) + " ঘণ্টা পর মুছে যায়।") + '</span></span><button class="iconbtn" data-a="chNoFile" aria-label="' + L("Remove", "বাদ দাও") + '">✕</button></div>'
      : '<div id="dmReady" class="' + (c.typed ? "line" : "") + '">' + c.ready.map((m, i) => '<button class="chip" data-a="chReady" data-i="' + i + '">' + esc(bn() ? m.bn : m.en) + "</button>").join("") + "</div>") +
    (c.typed ? '<div class="dmbox"><div class="in2"><textarea id="chText" rows="1" maxlength="1000" aria-label="' + write + '" placeholder="' + write + '"></textarea>' + (c.files && c.files.types.some(x => x === "jpg" || x === "pdf") ? '<button class="iconbtn" data-a="chFile" aria-label="' + add + '">📎</button>' : "") + '</div><button class="dmsend" data-a="chSend" aria-label="' + send + '"><svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor" aria-hidden="true"><path d="M3.500 20.500 21.500 12 3.500 3.500 5 10.500 14 12 5 13.500z"/></svg></button></div>' : "");
}
let chatTold = 0;
// Puts what is written in the box, makes the box as high as its lines, and offers ready messages only while it is empty.
function dmText() {
  const el = $("#chText"); if (!el) return;
  if (el.value !== chatText) el.value = chatText;
  el.style.height = "auto"; el.style.height = Math.min(el.scrollHeight, 128) + "px";
  if ($("#dmReady")) $("#dmReady").hidden = !!chatText;
  $(".dmsend").disabled = !chatText.trim() && !chatFile;
}
function dmBind() {
  const el = $("#chText"); if (!el) return;
  dmText();
  el.oninput = () => {
    const low = chatLow();
    chatText = el.value; dmText();
    if (low) chatEnd();
    if (chatText && chatNow && Date.now() - chatTold > 3000) { chatTold = Date.now(); api("POST", "/chats/" + chatNow.id + "/typing"); }
  };
  // The keyboard takes half the screen: the last message moves up with the box.
  el.onfocus = () => { if (chatLow()) setTimeout(chatEnd, 300); };
  $(".dmsend").onpointerdown = e => e.preventDefault(); // keeps the keyboard open
}
function chatStop() { clearInterval(chatTimer); chatTimer = null; }
VIEWS.dm = function (p) {
  const c = chatNow, title = c && c.name ? esc(c.name) : L("Messages", "বার্তা");
  if (!S.acct) return needAcct(title);
  const ready = c && !c.error;
  chatFoot = ready ? dmFoot(c) : "";
  return {
    title: ready ? '<span class="dmwho">' + chatFace(c.name) + "<span>" + title + '<small id="dmSub">' + dmSub(c) + "</small></span></span>" : title, nav: false,
    right: ready ? '<button class="iconbtn" data-a="chMenu" aria-label="' + L("Chat options", "চ্যাটের অপশন") + '">⋮</button>' : "",
    html: !c ? '<div class="empty"><span class="spin"></span></div>' : c.error ? '<div class="empty"><div class="art">📡</div>' + esc(c.error) + "</div>"
      : '<div id="dmLog" role="log" aria-label="' + L("Messages here", "এখানকার বার্তা") + '">' + dmLog(c) + '</div><div id="dmFoot">' + chatFoot + "</div>",
    after: () => {
      if (ready) { dmBind(); chatEnd(); } else if (!c) chatLook(p.id);
      if (!chatTimer) chatTimer = setInterval(() => { const cur = stack[stack.length - 1]; if (!cur || cur.v !== "dm") return chatStop(); if (!document.hidden && !chatOut.some(o => !o.failed)) chatLook(cur.p.id); }, 3000);
    }
  };
};
ACT.chMenu = () => choices(esc(chatNow.name), [
  [chatNow.muted ? L("Turn notifications on", "নোটিফিকেশন চালু করো") : L("Mute", "নোটিফিকেশন বন্ধ করো"), () => ACT.chMute()],
  ...(chatNow.stopped ? [] : [[L("Stop messages", "বার্তা বন্ধ করো"), () => ACT.chStop({ on: "1" })]])
]);
// A photo over the whole screen; a tap closes it.
ACT.chPhoto = d => {
  const m = chatNow.messages.find(x => x.id === Number(d.id)); if (!m || !m.file) return;
  modal('<img src="' + esc(m.file.url) + '" alt="' + esc(m.file.name) + '" data-a="closeModal" style="width:100%;height:100%;object-fit:contain">');
  $(".modal").classList.add("photo");
};
const chatDo = async (method, path, body, ok) => {
  const id = chatNow.id, r = await api(method, "/chats/" + id + path, body);
  if (r.status < 200 || r.status >= 300) { toast(apiErr(r, "chat")); return false; }
  if (ok) toast(ok);
  await chatLook(id);
  return true;
};
// Messages show at once and go to the server one after another, so that they arrive in order.
let dmBusy = false;
function chatAdd(o) { chatErr = ""; chatOut.push(o); chatDraw(); chatEnd(); chatPush(); }
async function chatPush() {
  const o = chatOut.find(x => !x.failed), id = chatNow && chatNow.id, list = chatOut;
  if (dmBusy || !o || !id) return;
  dmBusy = true; chatAsk++;
  const r = await api("POST", "/chats/" + id + "/messages", Object.assign({ lang: bn() ? "bn" : "en", told: true }, o.body), o.file ? 90000 : 30000);
  dmBusy = false;
  if (chatOut !== list) return chatPush(); // another chat is open now
  if (r.status === 201) { list.splice(list.indexOf(o), 1); await chatLook(id); }
  else if (r.status === 422) {
    // What the rules refuse goes back in the box to be put right.
    list.splice(list.indexOf(o), 1); chatErr = apiErr(r, "chat");
    if (!o.ready) { chatText = chatText || o.text; chatFile = chatFile || o.file || null; }
  } else o.failed = true;
  if ((stack[stack.length - 1] || {}).v === "dm") chatDraw();
  chatPush();
}
ACT.chReady = d => { const i = Number(d.i), m = chatNow.ready[i]; chatAdd({ ready: true, text: bn() ? m.bn : m.en, body: { ready: i } }); };
ACT.chSend = () => {
  const text = $("#chText").value.trim(), file = chatFile; if (!text && !file) return;
  chatText = ""; chatFile = null; chatTold = 0;
  chatAdd({ text, file, body: file ? { body: text, name: file.name, data: file.data } : { body: text } });
};
ACT.chAgain = d => { chatOut[d.i].failed = false; chatDraw(); chatPush(); };
ACT.chDrop = d => { chatOut.splice(Number(d.i), 1); chatDraw(); };
ACT.chNoFile = () => { chatFile = null; chatDraw(); };
ACT.chFile = () => {
  const got = f => {
    if (!f || !chatNow || !chatNow.files) return;
    // Base64 is a third longer than the file itself.
    chatErr = f.data && f.data.length * 0.75 <= chatNow.files.mb * 1048576 ? "" : L("The file can be up to " + N(chatNow.files.mb) + " MB.", "ফাইল সর্বোচ্চ " + N(chatNow.files.mb) + " MB হতে পারে।");
    if (!chatErr) chatFile = f;
    chatDraw();
  };
  const may = chatNow.files.types;
  choices(L("Send a photo or file", "ছবি বা ফাইল পাঠাও"), [
    ...(may.includes("jpg") ? [["🖼️ " + L("Photo", "ছবি"), () => pickPhoto(d => got(d && { name: "photo.jpg", data: d, image: true }))]] : []),
    ...(may.includes("pdf") ? [["📄 PDF", () => pickPdf(chatNow.files.mb, got)]] : [])
  ]);
};
// Asks for a PDF. The phone's own picker says when a file is too large by sending its name alone.
function pickPdf(mb, cb) {
  if (NB && NB.pickPdf) { window.__pdfPicked = (name, data) => { window.__pdfPicked = null; cb(name ? { name, data } : null); }; NB.pickPdf(mb); return; }
  const inp = document.createElement("input"); inp.type = "file"; inp.accept = ".pdf";
  inp.onchange = () => {
    const f = inp.files && inp.files[0]; if (!f) return;
    const rd = new FileReader(); rd.onload = () => cb({ name: f.name, data: rd.result }); rd.readAsDataURL(f);
  };
  inp.click();
}
ACT.chOlder = () => { chatOlder = chatNow.messages.length; chatLook(chatNow.id); };
ACT.chMute = () => chatDo("PUT", "", { muted: !chatNow.muted });
ACT.chStop = d => d.on ? ask(L("Stop messages with " + chatNow.name + "?", chatNow.name + "-এর সাথে বার্তা বন্ধ করবে?"), L("Nobody can write in this chat until you allow it again. We do not tell them.", "তুমি আবার চালু না করা পর্যন্ত এই চ্যাটে কেউ লিখতে পারবে না। আমরা তাকে জানাব না।"), L("Stop messages", "বার্তা বন্ধ করো"), () => chatDo("PUT", "", { stopped: true }), true) : chatDo("PUT", "", { stopped: false });
ACT.chMore = d => {
  const m = chatNow.messages.find(x => x.id === Number(d.id)); if (!m) return;
  const words = bn() && m.body_bn ? m.body_bn : m.body, open = m.file && !m.file.gone ? [[m.file.image ? L("See the photo larger", "ছবিটি বড় করে দেখো") : L("Open the file", "ফাইলটি খোলো"), () => { if (NB && NB.openUrl) NB.openUrl(m.file.url); else window.open(m.file.url, "_blank", "noopener"); }]] : [];
  choices(m.mine ? L("Your message", "তোমার বার্তা") : esc(chatNow.name), [...open, ...(words && navigator.clipboard ? [[L("Copy", "কপি করো"), () => navigator.clipboard.writeText(words).then(() => toast(L("Copied", "কপি হয়েছে")), () => {})]] : []),
    ...(m.editable ? [[L("Edit", "সম্পাদনা"), () => askText(L("Change your message", "তোমার বার্তা বদলাও"), words, L("Save", "সংরক্ষণ"), v => (v || m.file) && chatDo("PUT", "/messages/" + m.id, { body: v }))]] : []), m.mine
    ? [L("Delete for both", "দুজনের কাছ থেকেই মুছে ফেলো"), () => chatDo("DELETE", "/messages/" + m.id)]
    : [L("Report and stop messages", "রিপোর্ট করো ও বার্তা বন্ধ করো"), () => askText(L("What is wrong with this message? (optional)", "বার্তাটিতে সমস্যা কী? (না লিখলেও চলবে)"), "", L("Report", "রিপোর্ট"), v => chatDo("POST", "/messages/" + m.id + "/reports", { reason: v.slice(0, 300) }, L("Thank you. Our team will look at it.", "ধন্যবাদ। আমাদের টিম দেখবে।")))]]);
};

/* ---- how a group looks. The colours and pictures are GroupCovers and GroupEmblems in server/models/social.go. The cover
   shows the group's key as filled bubbles of an answer sheet, so two groups with one name still look different. ---- */
const GROUP_COVERS = { board: ["#0b5d45", "Green", "সবুজ"], sky: ["#1b4b96", "Blue", "নীল"], grape: ["#573299", "Purple", "বেগুনি"], brick: ["#9c3322", "Red", "লাল"], amber: ["#7a4a00", "Brown", "বাদামি"], slate: ["#2e3f4f", "Grey", "ধূসর"] };
const GROUP_EMBLEMS = { books: ["📚", "Books", "বই"], atom: ["⚛️", "Atom", "পরমাণু"], maths: ["🧮", "Maths", "গণিত"], globe: ["🌍", "Globe", "পৃথিবী"], pen: ["✏️", "Pencil", "পেন্সিল"], flask: ["🧪", "Test tube", "টেস্টটিউব"], rocket: ["🚀", "Rocket", "রকেট"], trophy: ["🏆", "Trophy", "ট্রফি"], star: ["⭐", "Star", "তারা"], laptop: ["💻", "Laptop", "ল্যাপটপ"], dna: ["🧬", "DNA", "ডিএনএ"], tiger: ["🐯", "Tiger", "বাঘ"] };
const coverColor = g => (GROUP_COVERS[g.cover] || GROUP_COVERS.board)[0], emblemArt = g => (GROUP_EMBLEMS[g.emblem] || GROUP_EMBLEMS.books)[0];
function groupCover(g) {
  const marks = [...(g.key || "PROSTUTI")].map((c, x) => [0, 1, 2, 3, 4].map(y => {
    const on = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789".indexOf(c) % 5 === y;
    return '<circle cx="' + (14 + x * 28) + '" cy="' + (14 + y * 25) + '" r="9" stroke-width="1.6" fill="' + (on ? "#ffc542" : "none") + '" stroke="' + (on ? "#ffc542" : "#ffffff66") + '"/>';
  }).join("")).join("");
  return '<span class="gcov" style="background:' + coverColor(g) + '" aria-hidden="true"><svg viewBox="0 0 224 128">' + marks + "</svg></span>";
}
const groupEmblem = g => '<span class="gemb" aria-hidden="true">' + emblemArt(g) + "</span>";
const groupKind = (open, n) => (open ? "🌐 " + L("Public group", "পাবলিক গ্রুপ") : "🔒 " + L("Private group", "প্রাইভেট গ্রুপ")) + " · " + (bn() ? N(n) + " জন সদস্য" : n === 1 ? "1 member" : n + " members");
const groupRules = text => '<ol style="margin:0;padding-left:22px;overflow-wrap:anywhere">' + text.split("\n").map(x => "<li>" + esc(x) + "</li>").join("") + "</ol>";
const groupCard = (g, act, open) => '<button class="card gcard" data-a="' + act + '" data-id="' + g.id + '">' + groupCover(g) + '<span class="ghead">' + groupEmblem(g) + '<span class="grow"><b>' + esc(g.name) + '</b><span class="tiny mute" style="display:block">' + groupKind(open || g.public, open ? g.members : g.members.length) + '</span><span class="small" style="display:block">' +
  (open ? esc(g.about) : N(g.week_xp) + " / " + N(g.weekly_goal) + " XP " + L("this week", "এই সপ্তাহে")) + "</span>" + (g.waiting ? '<span class="pill a">' + L(N(g.waiting) + " waiting for your answer", N(g.waiting) + "টি তোমার উত্তরের অপেক্ষায়") + "</span>" : "") + "</span></span></button>";
const groupInvites = d => (d.group_invites || []).map(i => '<div class="card row wrap"><span class="grow"><b>' + esc(i.name) + '</b><span class="tiny mute" style="display:block">' + (i.invited ? L(esc(i.leader) + " invites you · " + N(i.members) + " members", esc(i.leader) + " তোমাকে ডাকছে · সদস্য " + N(i.members) + " জন") : L("Waiting for " + esc(i.leader) + " to let you in", esc(i.leader) + " অনুমতি দেওয়ার অপেক্ষায়")) + "</span></span>" + grBtn("gpInviteNo", i.group_id, i.invited ? L("No thanks", "না, থাক") : L("Cancel request", "অনুরোধ বাতিল করো")) + (i.invited ? grBtn("gpYes", i.group_id, L("Join", "যোগ দাও"), "btn") : "") + "</div>").join("");

/* ---- the student's groups, a code or key to join with, and public groups to find ---- */
let groupsCache = null, openGroups = null, openText = "", mayOpen = false;
const openHtml = () => !openGroups ? "" : openGroups.groups.map(g => groupCard(g, "gpDoor", true)).join("") + (openGroups.groups.length ? "" : '<div class="empty">' + (openText ? L("No public group found.", "কোনো পাবলিক গ্রুপ পাওয়া যায়নি।") : L("No public groups yet. Start the first one!", "এখনো কোনো পাবলিক গ্রুপ নেই। প্রথমটি তুমিই খোলো!")) + "</div>") + (openGroups.page < openGroups.pages ? moreButton("gpMoreOpen", openGroups.page + 1) : "");
async function lookOpen(text, page) {
  openText = text;
  const r = await api("GET", "/open-groups?q=" + encodeURIComponent(text) + "&page=" + (page || 1)), box = $("#gpOpenList");
  if (text !== openText || r.status !== 200 || !r.data) return;
  openGroups = page > 1 && openGroups ? Object.assign(r.data, { groups: openGroups.groups.concat(r.data.groups) }) : r.data;
  mayOpen = !!r.data.can_open;
  if (box) box.innerHTML = openHtml();
}
ACT.gpMoreOpen = d => lookOpen(openText, Number(d.n));
VIEWS.groups = function () {
  const title = L("Study groups", "স্টাডি গ্রুপ"), d = groupsCache;
  if (!S.acct) return needAcct(title);
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else if (d.groups_on === false) html = '<div class="empty">' + L("Study groups are turned off right now.", "স্টাডি গ্রুপ এখন বন্ধ আছে।") + "</div>";
  else html = '<p class="mute" style="margin:0 4px 12px">' + L("Study with friends, share notes and reach a goal together.", "বন্ধুদের সাথে পড়ো, নোট শেয়ার করো, একসাথে লক্ষ্যে পৌঁছাও।") + '</p><button class="btn block" style="margin-bottom:14px" data-a="grNew">＋ ' + L("Start a group", "গ্রুপ খোলো") + "</button>" +
    groupInvites(d) + (d.groups.length ? '<h3 style="margin:16px 4px 8px">' + L("My groups", "আমার গ্রুপ") + "</h3>" + d.groups.map(g => groupCard(g, "gpOpen")).join("") : "") +
    '<div class="card"><label class="f" style="margin-top:0" for="grCode">' + L("Join with a code or key", "কোড বা আইডি দিয়ে যোগ দাও") + '</label><div class="row"><input id="grCode" class="in grow" maxlength="20" autocapitalize="characters" placeholder="' + L("Code or key from a friend", "বন্ধুর দেওয়া কোড বা আইডি") + '"><button class="btn" data-a="grJoin">' + L("Join", "যোগ দাও") + "</button></div></div>" +
    '<h3 style="margin:16px 4px 8px">' + L("Find public groups", "পাবলিক গ্রুপ খোঁজো") + '</h3><input id="gpFind" type="search" class="in" maxlength="60" style="margin-bottom:12px" value="' + esc(openText) + '" placeholder="' + L("Search by group name or key", "গ্রুপের নাম বা আইডি দিয়ে খোঁজো") + '" aria-label="' + L("Search by group name or key", "গ্রুপের নাম বা আইডি দিয়ে খোঁজো") + '"><div id="gpOpenList">' + openHtml() + "</div>";
  return {
    title, nav: false, html,
    after: () => {
      onSearch("gpFind", text => lookOpen(text));
      if (d != null) return;
      Promise.all([api("GET", "/friends"), lookOpen(openText)]).then(([r]) => {
        groupsCache = r.status === 200 && r.data ? r.data : { error: r.status === 409 ? L("Pick your group in your profile first.", "আগে প্রোফাইলে তোমার বিভাগ বেছে নাও।") : apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "groups") render();
        setTimeout(() => { groupsCache = null; }, 0);
      });
    }
  };
};
// What a student reads about a public group before they join it.
ACT.gpDoor = d => {
  const g = openGroups.groups.find(x => x.id === Number(d.id)); if (!g) return;
  modal('<div class="gcard" style="width:auto;margin:-20px -16px 12px">' + groupCover(g) + '<span class="ghead">' + groupEmblem(g) + '<span class="grow"><b style="font-size:19px">' + esc(g.name) + '</b><span class="tiny mute" style="display:block">' + groupKind(true, g.members) + "</span></span></span></div>" +
    (g.about ? '<p style="margin:0 0 10px;overflow-wrap:anywhere">' + esc(g.about) + "</p>" : "") + '<p class="small mute" style="margin:0 0 10px">👑 ' + L("Led by " + esc(g.leader), "লিডার " + esc(g.leader)) + "<br>⚡ " + N(g.week_xp) + " XP " + L("together this week", "এই সপ্তাহে একসাথে") + (g.exam_name ? "<br>📅 " + esc(g.exam_name) : "") + "<br>🔑 " + L("Key", "আইডি") + " <b>" + esc(g.key) + "</b></p>" +
    (g.rules ? '<div class="explain"><b>📜 ' + L("Group rules", "গ্রুপের নিয়ম") + "</b>" + groupRules(g.rules) + "</div>" : "") +
    (g.full ? '<p class="small mute">' + L("This group is full.", "এই গ্রুপে আর জায়গা নেই।") + "</p>" : '<button class="btn block" id="gpOk">' + (g.rules ? L("Agree to the rules and join", "নিয়ম মেনে যোগ দাও") : L("Join", "যোগ দাও")) + '</button><p class="tiny mute" style="margin:8px 0 0;text-align:center">' + L("You see the posts and the members after you join.", "যোগ দিলে পোস্ট ও সদস্যদের দেখতে পাবে।") + "</p>") +
    '<button class="btn ghost block" style="margin-top:10px" data-a="closeModal">' + L("Close", "বন্ধ করো") + "</button>");
  if ($("#gpOk")) $("#gpOk").onclick = async () => {
    const r = await api("POST", "/groups/" + g.id + "/membership"); closeModal();
    if (r.status !== 204) return toast(apiErr(r, "group"));
    toast(L("You joined the group", "গ্রুপে যোগ দিয়েছ")); openGroup(g.id);
  };
};

/* What the leader fills in to start a group and to change it later. */
function groupForm(title, g, canOpen, onSave) {
  const label = (id, text) => '<label class="f" for="' + id + '">' + text + "</label>", now = { cover: g.cover || "board", emblem: g.emblem || "books" };
  const picks = (kind, list, show) => '<div class="row wrap" role="group" style="gap:8px">' + Object.keys(list).map(k => '<button type="button" class="gpick ' + kind + '" data-k="' + k + '" aria-label="' + L(list[k][1], list[k][2]) + '" ' + show(list[k][0]) + "</button>").join("") + "</div>";
  const kind = (open, name, text) => '<label class="card row" style="align-items:flex-start;box-shadow:none;border:1.5px solid var(--line);margin:0 0 8px;padding:12px' + (open && !canOpen ? ";opacity:.6" : "") + '"><input type="radio" name="gsOpen" id="gsOpen' + (open ? 1 : 0) + '" style="width:20px;height:20px;flex:none"' + (!!g.public === open ? " checked" : "") + (open && !canOpen ? " disabled" : "") + '><span><b style="display:block">' + name + '</b><span class="small mute">' + text + "</span></span></label>";
  modal('<h2 style="margin:0 0 10px;font-size:19px">' + title + '</h2><div class="card gcard" style="box-shadow:none;border:1px solid var(--line)" id="gsLook"></div>' +
    '<div class="f">' + L("Cover color", "কভারের রং") + "</div>" + picks("cover", GROUP_COVERS, c => 'style="background:' + c + '">') + '<div class="f">' + L("Group picture", "গ্রুপের ছবি") + "</div>" + picks("emblem", GROUP_EMBLEMS, e => ">" + e) +
    label("gsName", L("Group name", "গ্রুপের নাম")) + '<input id="gsName" class="in" maxlength="60" value="' + esc(g.name || "") + '">' +
    '<div class="f">' + L("Who can join", "কে যোগ দিতে পারবে") + "</div>" + kind(false, "🔒 " + L("Private", "প্রাইভেট"), L("Nobody finds it. You let each student in.", "কেউ খুঁজে পাবে না। প্রত্যেককে তুমি ঢুকতে দেবে।")) + kind(true, "🌐 " + L("Public", "পাবলিক"), canOpen ? L("Students of about your age find it and join at once. Posts stay inside the group.", "তোমার কাছাকাছি বয়সের শিক্ষার্থীরা খুঁজে পেয়ে সাথে সাথে যোগ দেয়। পোস্ট গ্রুপের ভেতরেই থাকে।") : L("Public groups are not open to you right now.", "পাবলিক গ্রুপ এখন তোমার জন্য খোলা নেই।")) +
    label("gsAbout", L("About the group", "গ্রুপের পরিচিতি")) + '<textarea id="gsAbout" class="in" style="min-height:64px" maxlength="300" placeholder="' + L("What do you study together?", "তোমরা একসাথে কী পড়ো?") + '">' + esc(g.about || "") + "</textarea>" +
    label("gsRules", L("Your rules, one on each line", "তোমার নিয়ম, এক লাইনে একটি")) + '<textarea id="gsRules" class="in" maxlength="1500">' + esc(g.rules || "") + '</textarea><p class="tiny mute" style="margin:4px 0 0">' + L("Members agree to your rules before they post. If you change them, everyone is asked again.", "পোস্ট করার আগে সদস্যরা তোমার নিয়ম মেনে নেয়। নিয়ম বদলালে সবাইকে আবার জিজ্ঞেস করা হয়।") + "</p>" +
    '<label class="row" style="margin-top:14px;align-items:flex-start"><input type="checkbox" id="gsApprove" style="width:22px;height:22px;flex:none"' + (g.approve_posts ? " checked" : "") + "><span><b>" + L("Approve posts first", "আগে পোস্ট অনুমোদন") + '</b><span class="small mute" style="display:block">' + L("You or a moderator read each post before the group sees it.", "গ্রুপ দেখার আগে তুমি বা মডারেটর প্রতিটি পোস্ট পড়বে।") + "</span></span></label>" +
    label("gsGoal", L("Weekly XP goal", "সাপ্তাহিক XP লক্ষ্য")) + '<input id="gsGoal" class="in" type="number" value="' + esc(g.weekly_goal) + '">' +
    (g.id ? label("gsExam", L("Exam you are getting ready for", "যে পরীক্ষার প্রস্তুতি নিচ্ছ")) + '<input id="gsExam" class="in" maxlength="80" value="' + esc(g.exam_name || "") + '">' + label("gsOn", L("Exam date", "পরীক্ষার তারিখ")) + '<input id="gsOn" class="in" type="date" value="' + esc((g.exam_on || "").slice(0, 10)) + '">' : "") +
    '<p id="gsBad" class="small" role="alert" style="color:var(--red);margin:8px 0 0"></p><button class="btn block" style="margin-top:12px" id="gpOk">' + (g.id ? L("Save", "সংরক্ষণ") : L("Start", "খোলো")) + '</button><button class="btn ghost block" data-a="closeModal">' + L("Cancel", "বাতিল") + "</button>");
  const show = () => {
    $("#gsLook").innerHTML = groupCover(Object.assign({ key: g.key }, now)) + '<span class="ghead">' + groupEmblem(now) + '<b class="grow">' + (esc($("#gsName").value) || L("Group name", "গ্রুপের নাম")) + "</b></span>";
    document.querySelectorAll(".gpick").forEach(b => b.setAttribute("aria-pressed", String(b.dataset.k === now[b.classList.contains("cover") ? "cover" : "emblem"])));
  };
  document.querySelectorAll(".gpick").forEach(b => { b.onclick = () => { now[b.classList.contains("cover") ? "cover" : "emblem"] = b.dataset.k; show(); }; });
  $("#gsName").oninput = show; show();
  $("#gpOk").onclick = async () => {
    const body = Object.assign({ name: $("#gsName").value.trim(), weekly_goal: Number($("#gsGoal").value), public: $("#gsOpen1").checked, approve_posts: $("#gsApprove").checked, about: $("#gsAbout").value.trim(), rules: $("#gsRules").value.trim() }, now, g.id ? { exam_name: $("#gsExam").value.trim(), exam_on: $("#gsOn").value } : {});
    $("#gpOk").disabled = true;
    const r = await onSave(body);
    if (r.status >= 200 && r.status < 300) return closeModal();
    if ($("#gsBad")) { $("#gsBad").textContent = apiErr(r); $("#gpOk").disabled = false; }
  };
}
ACT.grNew = () => groupForm(L("Start a group", "গ্রুপ খোলো"), { weekly_goal: 500, approve_posts: true }, mayOpen, async body => {
  const r = await api("POST", "/groups", body);
  if (r.status === 201 && r.data && r.data.group) { toast(L("Group started. Invite your friends.", "গ্রুপ শুরু হয়েছে। বন্ধুদের ডাকো।")); openGroup(r.data.group.id); stack[stack.length - 1].p.tab = "people"; }
  return r;
});

/* ---- one study group: its goal, group practice, weekly plan, hard chapters, posts and members. The screen stays while
   it asks the server again after each change, and keeps what the student is typing. ---- */
let groupNow = null, groupSubjects = [], groupPlay = [], groupReply = 0, groupShown = 0, groupFiles = [], groupReady = false;
function openGroup(id) { groupNow = null; groupReply = 0; groupShown = 0; groupFiles = []; groupReady = false; go("group", { id: Number(id), tab: "posts" }); }
async function groupLook(id) {
  const r = await api("GET", "/groups/" + id + "?shown=" + groupShown), cur = stack[stack.length - 1];
  if (!cur || cur.v !== "group" || cur.p.id !== id) return;
  if (r.status === 200 && r.data) { groupNow = r.data.group; groupSubjects = r.data.subjects || []; groupPlay = groupSubjects.filter(s => (r.data.playable || []).includes(s.id)); }
  else if (!groupNow) groupNow = { error: r.status === 404 ? L("You are not in this group, or groups are turned off.", "তুমি এই গ্রুপে নেই, অথবা গ্রুপ বন্ধ আছে।") : apiErr(r) };
  groupDraw();
}
// Draws the screen again and keeps what the student is typing.
function groupDraw() {
  const kept = ["gpText", "gpComment"].map(k => [k, ($("#" + k) || {}).value]), y = window.scrollY;
  render();
  kept.forEach(([k, v]) => { const el = $("#" + k); if (el && v) el.value = v; });
  window.scrollTo(0, y);
}
const grDo = async (method, path, body, ok, ms) => {
  const id = groupNow.id, r = await api(method, "/groups/" + id + path, body, ms);
  if (r.status < 200 || r.status >= 300) { toast(apiErr(r, "group")); return null; }
  if (ok) toast(ok);
  return r;
};
const grThen = async (method, path, body, ok) => { const r = await grDo(method, path, body, ok); if (r) groupLook(groupNow.id); return r; };
const grBtn = (act, id, text, cls) => '<button class="' + (cls || "btn line") + '" data-a="' + act + '" data-id="' + id + '">' + text + "</button>";
const both = (o, k) => esc((bn() ? o[k + "_bn"] || o[k + "_en"] : o[k + "_en"] || o[k + "_bn"]) || "");
const grHead = t => '<h3 style="margin:0 0 6px">' + t + "</h3>";

function groupGoal(g) {
  const percent = Math.min(100, Math.round(100 * g.week_xp / g.weekly_goal));
  return '<div class="card">' + grHead(L("This week's goal", "এই সপ্তাহের লক্ষ্য") + " · " + N(percent) + "%") + '<div class="bar" style="margin:8px 0"><i style="width:' + percent + '%"></i></div><div class="small">' + N(g.week_xp) + " / " + N(g.weekly_goal) + " XP " + L("together this week", "এই সপ্তাহে একসাথে") + "</div>" +
    (percent >= 100 ? '<p class="small" style="margin:6px 0 0;color:var(--ok);font-weight:700">🤝 ' + L("Goal reached! Everyone who helped gets a badge.", "লক্ষ্য পূরণ! যারা সাহায্য করেছে, সবাই ব্যাজ পাবে।") + "</p>" : "") +
    (g.exam_days != null ? '<p style="margin:10px 0 0"><span class="pill">📅 ' + (g.exam_days === 0 ? L(esc(g.exam_name) + " is today. Good luck!", "আজ " + esc(g.exam_name) + "। শুভকামনা!") : L(N(g.exam_days) + " days to " + esc(g.exam_name), esc(g.exam_name) + ": আর " + N(g.exam_days) + " দিন")) + "</span></p>" : "") + "</div>";
}
function groupStudy(g) {
  let html = '<div class="card">' + grHead(L("Study together", "একসাথে পড়ো")) + '<p class="small mute" style="margin:0 0 10px">' + L("Group practice gives everyone the same questions, each in their own time. A live battle starts now.", "গ্রুপ অনুশীলনে সবাই একই প্রশ্ন পায়, যে যার সময়ে। লাইভ ব্যাটল এখনই শুরু হয়।") + '</p><div class="row wrap">' + (g.is_owner ? grBtn("gpPractice", g.id, L("Start a group practice", "গ্রুপ অনুশীলন শুরু করো"), "btn") : "") + grBtn("gpBattle", g.id, "⚔️ " + L("Open a live battle", "লাইভ ব্যাটল খোলো")) + "</div>" + (g.is_owner ? "" : '<p class="tiny mute" style="margin:8px 0 0">' + L("The leader starts the group practice.", "গ্রুপ অনুশীলন শুরু করে লিডার।") + "</p>") + "</div>";
  html += g.practices.map(p => '<div class="card"><div class="row"><span class="grow"><b>' + both(p, "subject") + (p.chapter ? " · " + esc(p.chapter) : "") + '</b><span class="tiny mute" style="display:block">' + L(N(p.questions) + " questions · " + N(p.done) + " finished", N(p.questions) + "টি প্রশ্ন · " + N(p.done) + " জন শেষ করেছে") + "</span></span>" +
    '<button class="btn' + (p.finished ? " line" : "") + '" data-a="gpSit" data-id="' + p.id + '" data-at="' + (p.attempt_id || "") + '">' + (p.finished ? L("See answers", "উত্তর দেখো") : p.attempt_id ? L("Continue", "চালিয়ে যাও") : L("Practise", "অনুশীলন করো")) + "</button></div>" +
    p.top.map(x => '<div class="row small" style="margin-top:6px' + (x.me ? ";font-weight:700;color:var(--pri)" : "") + '"><span>' + N(x.rank) + '.</span><span class="grow">' + (x.me ? L("You", "তুমি") : esc(x.name)) + "</span><span>" + N(x.correct) + "/" + N(p.questions) + "</span></div>").join("") + "</div>").join("");
  html += '<div class="card">' + grHead(L("This week's plan", "এই সপ্তাহের পরিকল্পনা")) + (g.tasks.length ? "" : '<p class="small mute" style="margin:0">' + (g.is_owner ? L("Add the chapters your group will finish this week.", "এই সপ্তাহে গ্রুপ যে অধ্যায়গুলো শেষ করবে, সেগুলো যোগ করো।") : L("The leader has not added chapters for this week yet.", "লিডার এখনো এই সপ্তাহের অধ্যায় যোগ করেনি।")) + "</p>") +
    g.tasks.map(x => '<div class="row" style="padding:8px 0"><label class="row grow" style="min-height:44px"><input type="checkbox" style="width:22px;height:22px;flex:none" data-a="gpTick" data-id="' + x.id + '"' + (x.mine ? " checked" : "") + '><span><b>' + N(x.number) + ". " + esc(x.chapter) + '</b><span class="tiny mute" style="display:block">' + both(x, "subject") + " · " + L(N(x.done) + " of " + N(g.people.length) + " members finished", N(g.people.length) + " জনের মধ্যে " + N(x.done) + " জন শেষ করেছে") + "</span></span></label>" + (g.is_owner ? grBtn("gpUntask", x.id, L("Remove", "বাদ দাও"), "linkbtn small") : "") + "</div>").join("") +
    (g.is_owner ? grBtn("gpTask", g.id, L("Add a chapter", "অধ্যায় যোগ করো"), "btn line block") : "") + "</div>";
  if (g.weak.length) html += '<div class="card">' + grHead(L("Chapters your group finds hard", "গ্রুপের কাছে কঠিন অধ্যায়")) + '<p class="small mute" style="margin:0">' + L("From everyone's answers together. No names are shown.", "সবার উত্তর মিলিয়ে। কারও নাম দেখানো হয় না।") + "</p>" +
    g.weak.map(w => '<div class="row" style="margin-top:10px"><span class="grow"><b>' + esc(w.chapter) + '</b><span class="tiny mute" style="display:block">' + both(w, "subject") + " · " + L(N(w.wrong) + "% of answers wrong", N(w.wrong) + "% উত্তর ভুল") + "</span></span>" + (g.is_owner ? '<button class="btn line" data-a="gpWeak" data-s="' + w.subject_id + '" data-c="' + w.chapter_id + '">' + L("Practise together", "একসাথে অনুশীলন") + "</button>" : "") + "</div>").join("") + "</div>";
  return html;
}

const runs = g => g.runs != null ? g.runs : g.is_owner;
const face = (name, cls) => '<span class="gface ' + (cls || "") + '" aria-hidden="true">' + esc([...(name || "?")][0]) + "</span>";
function roleChip(g, id) {
  if (id === g.owner_id) return ' <span class="pill sun">' + L("Leader", "লিডার") + "</span>";
  return (g.people.find(m => m.id === id) || {}).moderator ? ' <span class="pill">' + L("Moderator", "মডারেটর") + "</span>" : "";
}
const fileSize = n => n < 1048576 ? N(Math.max(1, Math.round(n / 1024))) + " KB" : N((n / 1048576).toFixed(1)) + " MB";
const fileRow = f => '<button class="card row" style="width:100%;margin:8px 0 0;box-shadow:none;border:1px solid var(--line);padding:10px;text-align:start" data-a="gpFile" data-u="' + esc(f.url) + '"><span style="font-size:24px">📄</span><span class="grow"><b style="overflow-wrap:anywhere">' + esc(f.name) + '</b><span class="tiny mute" style="display:block">' + fileSize(f.size) + "</span></span></button>";
const photoBtn = f => '<button data-a="gpPhoto" data-u="' + esc(f.url) + '" aria-label="' + L("See the photo larger", "ছবিটি বড় করে দেখো") + '"><img src="' + esc(f.url) + '" alt="' + esc(f.name) + '" loading="lazy"></button>';
function postFiles(files) {
  const here = files.filter(f => !f.gone), photos = here.filter(f => f.image);
  return (photos.length ? '<div class="gpics' + (photos.length === 1 ? " one" : "") + '">' + photos.map(photoBtn).join("") + "</div>" : "") + here.filter(f => !f.image).map(fileRow).join("") +
    (here.length < files.length ? '<p class="small mute">⏳ ' + L("Old photos and files were deleted.", "পুরোনো ছবি ও ফাইল মুছে গেছে।") + "</p>" : "");
}
ACT.gpFile = d => { if (NB && NB.openUrl) NB.openUrl(d.u); else window.open(d.u, "_blank", "noopener"); };
ACT.gpPhoto = d => modal('<img src="' + esc(d.u) + '" alt="' + L("Photo", "ছবি") + '" style="display:block;max-width:100%;max-height:68vh;margin:0 auto 12px;border-radius:12px"><div class="row"><button class="btn line grow" data-a="gpFile" data-u="' + esc(d.u) + '">' + L("Open to zoom", "খুলে জুম করো") + '</button><button class="btn grow" data-a="closeModal">' + L("Close", "বন্ধ করো") + "</button></div>");
function ago(t) {
  const m = Math.floor((Date.now() - new Date(t).getTime()) / 60000);
  return m < 1 ? L("Just now", "এইমাত্র") : m < 60 ? L(m + " min ago", N(m) + " মিনিট আগে") : m < 1440 ? L(Math.floor(m / 60) + " h ago", N(Math.floor(m / 60)) + " ঘণ্টা আগে") : fmtWhen(t);
}

const readyRow = (g, parent) => '<div class="row" style="gap:8px;margin-top:10px;overflow-x:auto;padding-bottom:4px">' + g.feed.ready.map((m, i) => '<button class="chip" style="flex:none" data-a="gpReady" data-i="' + i + '" data-id="' + (parent || "") + '">' + esc(bn() ? m.bn : m.en) + "</button>").join("") + "</div>";
// A post, or a comment under its parent. In the queue it has no menu and no reactions.
function groupPost(g, p, parent, queue) {
  const best = parent && parent.best_id === p.id;
  const react = (kind, icon, text, n) => '<button class="' + (parent ? "gsmall" : "gact") + (p.reaction === kind ? " on" : "") + '" aria-pressed="' + (p.reaction === kind) + '" data-a="gpReact" data-id="' + p.id + '" data-k="' + (p.reaction === kind ? "" : kind) + '">' + icon + " " + text + (n ? " " + N(n) : "") + "</button>";
  const q = p.question;
  const more = p.hidden || queue ? "" : '<button class="iconbtn" data-a="gpMore" data-id="' + p.id + '" aria-label="' + (parent ? L("More about this comment", "মন্তব্যটির আরও") : L("More about this post", "পোস্টটির আরও")) + '">⋯</button>';
  const name = "<b>" + (p.mine ? L("You", "তুমি") : esc(p.name)) + "</b>" + roleChip(g, p.user_id);
  const words = (p.waiting && p.mine ? '<div class="explain" style="margin-bottom:6px">⏳ ' + L("Waiting for the leader. Only you can see it now.", "লিডারের অপেক্ষায়। এখন শুধু তুমি দেখছ।") + "</div>" : "") +
    (p.hidden ? '<div class="explain"><b>' + L("Only you can see this. Our team is checking it.", "এটি শুধু তুমি দেখছ। আমাদের টিম এটি দেখছে।") + "</b>" + (p.worry ? both(g.feed, "help") : "") + "</div>" : "") +
    (p.body ? '<div style="white-space:pre-line;overflow-wrap:anywhere">' + (p.kind === "ready" ? esc(bn() ? p.body_bn || p.body : p.body) : mathHtml(p.body)) + "</div>" : "") +
    (p.chapter ? '<div class="card" style="margin:8px 0;box-shadow:none;border:1px solid var(--line);padding:10px"><span class="tiny mute">📖 ' + both(p, "subject") + '</span><b style="display:block">' + esc(p.chapter) + "</b></div>" : "") +
    (q ? '<div class="card" style="margin:8px 0;box-shadow:none;border:1px solid var(--line);padding:10px">' + examBadges(q.sources) + "<b>" + mathHtml(q.stem) + "</b>" + q.options.map((o, i) => '<div class="small" style="margin-top:4px">' + exLetter(i, q.stem) + ". " + mathHtml(o.text) + "</div>").join("") + '<details class="ans" style="margin-bottom:0"><summary>' + L("Show the answer", "উত্তর দেখাও") + "</summary><div>" + mathHtml((q.options.find(o => o.is_correct) || {}).text) + (q.explanation ? "\n" + mathHtml(q.explanation) : "") + "</div></details></div>" : "") +
    (p.files && p.files.length ? postFiles(p.files) : "") +
    (p.asked ? '<div class="tiny" style="color:var(--ok)">' + L("Sent to the Ask a question board.", "প্রশ্নের বোর্ডে পাঠানো হয়েছে।") + "</div>" : "");
  const reacts = p.hidden || p.waiting || queue ? "" : react("helpful", "💡", L("Helpful", "কাজে লেগেছে"), p.helpful) + react("well_done", "👏", L("Well done", "দারুণ"), p.well_done);
  if (parent) return '<div class="row" style="align-items:flex-start;gap:8px">' + face(p.name, "s") + '<div class="grow" style="min-width:0"><div class="gbub' + (best ? " best" : "") + '">' + name + (best ? ' <b class="tiny" style="color:var(--ok)">✓ ' + L("Best answer", "সেরা উত্তর") + "</b>" : "") + words + '</div><div class="row wrap" style="gap:4px 14px;padding:2px 10px"><span class="tiny mute">' + ago(p.created_at) + (p.edited ? " · " + L("edited", "সম্পাদিত") : "") + "</span>" + reacts + "</div></div>" + more + "</div>";
  return (p.pinned ? '<div class="tiny mute" style="font-weight:600;margin-bottom:8px">📌 ' + L("Pinned", "পিন করা") + "</div>" : "") + '<div class="row">' + face(p.name) + '<span class="grow" style="min-width:0">' + name + '<span class="tiny mute" style="display:block">' + ago(p.created_at) + (p.edited ? " · " + L("edited", "সম্পাদিত") : "") + "</span></span>" + more + '</div><div style="margin-top:10px">' + words + "</div>" +
    (reacts ? '<div class="gacts">' + reacts + (g.feed.silenced || g.agreed === false ? "" : '<button class="gact" data-a="gpReply" data-id="' + p.id + '">💬 ' + L("Comment", "মন্তব্য") + (p.comments.length ? " " + N(p.comments.length) : "") + "</button>") + "</div>" : "");
}
function groupComposer(g) {
  const f = g.feed, me = (S.acct && S.acct.user && S.acct.user.name) || P().name, act = (a, text, on) => '<button class="gact' + (on ? " on" : "") + '" data-a="' + a + '">' + text + "</button>";
  if (f.silenced) return '<div class="card small mute">' + L("The leader has stopped you from posting for now.", "লিডার আপাতত তোমার পোস্ট করা বন্ধ রেখেছে।") + "</div>";
  if (g.agreed === false) return '<div class="card" style="border:1.5px solid var(--pri)">' + grHead("📜 " + L("Agree to the rules to post here", "এখানে পোস্ট করতে নিয়ম মেনে নাও")) + groupRules(g.rules) + '<button class="btn" style="margin-top:12px" data-a="gpAgree">' + L("I agree", "আমি মানছি") + "</button></div>";
  if (!f.typed) return '<div class="card"><b>' + L("Send a quick message", "চটজলদি বার্তা পাঠাও") + "</b>" + readyRow(g) + (f.share ? '<div class="gacts">' + act("gpChapter", "📖 " + L("Share a chapter", "অধ্যায় শেয়ার করো")) + "</div>" : "") + "</div>";
  return '<div class="card"><div class="row" style="align-items:flex-start">' + face(me) + '<textarea id="gpText" class="in grow" maxlength="1000" aria-label="' + L("Write to your group", "গ্রুপে লেখো") + '" placeholder="' + L("Write something to your group…", "গ্রুপে কিছু লেখো…") + '"></textarea></div>' +
    (groupFiles.length ? '<div class="row wrap" style="gap:8px;margin-top:10px">' + groupFiles.map((x, i) => '<span class="gfile">' + (x.image ? '<img src="' + x.data + '" alt="">' : "📄 ") + '<span class="small">' + esc(x.image ? L("Photo", "ছবি") : x.name) + '</span><button class="iconbtn" data-a="gpNoFile" data-i="' + i + '" aria-label="' + L("Remove", "বাদ দাও") + '">×</button></span>').join("") + "</div>" : "") +
    '<button class="btn block" style="margin-top:10px" data-a="gpPost">' + L("Post", "পোস্ট করো") + '</button><p class="tiny mute" style="margin:8px 0 0">' + (g.approve_posts && !runs(g) ? L("The leader reads it first. ", "লিডার আগে পড়বে। ") : "") + L("No phone numbers, emails or links.", "ফোন নম্বর, ইমেইল বা লিংক দেওয়া যাবে না।") + (f.attach && f.attach.days ? " " + L("Photos and files are deleted after " + f.attach.days + " days.", "ছবি ও ফাইল " + N(f.attach.days) + " দিন পর মুছে যায়।") : "") + "</p>" +
    '<div class="gacts">' + (f.attach ? act("gpAttach", "📷 " + L("Photo or file", "ছবি বা ফাইল")) : "") + (f.share ? act("gpChapter", "📖 " + L("Chapter", "অধ্যায়")) : "") + act("gpQuick", "👋 " + L("Quick message", "চটজলদি বার্তা"), groupReady) + "</div>" + (groupReady ? readyRow(g) : "") + "</div>";
}
ACT.gpQuick = () => { groupReady = !groupReady; groupDraw(); };
ACT.gpNoFile = d => { groupFiles.splice(Number(d.i), 1); groupDraw(); };
ACT.gpAgree = () => grThen("PUT", "/agreement");
ACT.gpAttach = () => {
  const a = groupNow.feed.attach, got = f => {
    if (!f) return;
    // Base64 is a third longer than the file itself.
    if (!f.data || f.data.length * 0.75 > a.mb * 1048576) return toast(L("The file can be up to " + a.mb + " MB.", "ফাইল সর্বোচ্চ " + N(a.mb) + " MB হতে পারে।"));
    groupFiles.push(f); groupDraw();
  };
  if (groupFiles.length >= a.most) return toast(L("A post can have up to " + a.most + " files.", "একটি পোস্টে সর্বোচ্চ " + N(a.most) + "টি ফাইল দেওয়া যায়।"));
  choices(L("Photo or file", "ছবি বা ফাইল"), [["🖼️ " + L("Photo", "ছবি"), () => pickPhoto(d => got(d && { name: "photo.jpg", data: d, image: true }))], ["📄 PDF", () => pickPdf(a.mb, got)]]);
};
function groupPosts(g) {
  const f = g.feed;
  let html = groupGoal(g) + groupComposer(g);
  if (!f.posts.length) html += '<div class="empty"><div class="art">👋</div>' + L("No posts yet. Say hello to your group.", "এখনো কোনো পোস্ট নেই। গ্রুপকে শুভেচ্ছা জানাও।") + "</div>";
  html += f.posts.map(p => '<div class="card"' + (p.pinned ? ' style="border:1.5px solid #ffc542"' : "") + ">" + groupPost(g, p) + (p.comments.length ? '<div style="margin-top:12px;display:grid;gap:12px">' + p.comments.map(c => groupPost(g, c, p)).join("") + "</div>" : "") +
    (!f.silenced && !p.hidden && groupReply === p.id ? '<div style="margin-top:12px">' + (f.typed ? '<div class="row"><input id="gpComment" class="in grow" maxlength="1000" aria-label="' + L("Write a comment", "মন্তব্য লেখো") + '" placeholder="' + L("Write a comment", "মন্তব্য লেখো") + '">' + grBtn("gpSend", p.id, L("Send", "পাঠাও"), "btn") + "</div>" : "") + readyRow(g, p.id) + "</div>" : "") + "</div>").join("");
  if (f.more) html += '<button class="btn line block" data-a="gpOlder">' + L("Show older posts", "আগের পোস্ট দেখাও") + "</button>";
  return html;
}

function groupPeople(g) {
  const me = S.acct && S.acct.user ? S.acct.user.id : 0, rank = m => m.id === g.owner_id ? 0 : m.moderator ? 1 : 2;
  let html = '<div class="card">' + grHead(L("Members", "সদস্য") + " (" + N(g.people.length) + ")") + [...g.people].sort((a, b) => rank(a) - rank(b)).map(m => '<div class="row" style="padding:6px 0">' + face(m.name) + '<span class="grow" style="min-width:0"><b>' + (m.id === me ? L("You", "তুমি") : esc(m.name)) + "</b>" + roleChip(g, m.id) + (m.online ? '<span class="tiny" style="display:block;color:var(--ok)">● ' + L("Online", "অনলাইন") + "</span>" : "") + (m.silenced ? '<span class="pill a">' + L("Posting is stopped", "পোস্ট বন্ধ আছে") + "</span>" : "") + "</span>" + (m.id === me ? "" : '<button class="iconbtn" data-a="gpMember" data-id="' + m.id + '" aria-label="' + L("Choices for " + esc(m.name), esc(m.name) + "-এর জন্য আরও") + '">⋯</button>') + "</div>").join("") + "</div>";
  if (runs(g) || g.public) html += '<div class="card">' + grHead(L("Invite friends", "বন্ধুদের ডাকো")) + (!runs(g) ? "" : g.friends.length ? g.friends.map(f => '<div class="row" style="padding:6px 0"><span class="grow">' + esc(f.name) + "</span>" + grBtn("gpInvite", f.user_id, L("Invite", "ডাকো")) + "</div>").join("") : '<p class="small mute" style="margin:0">' + L("All your friends are here or already invited.", "তোমার সব বন্ধু গ্রুপে আছে বা আগেই ডাকা হয়েছে।") + "</p>") +
    '<p class="small mute" style="margin:12px 0 4px">' + (g.public ? L("Share the key. Anyone of a suitable age joins with it.", "আইডি শেয়ার করো। উপযুক্ত বয়সের যে কেউ এটি দিয়ে যোগ দিতে পারে।") : L("Or share this code. You let each one in.", "অথবা এই কোড দাও। কে ঢুকবে তা তুমি ঠিক করবে।")) + '</p><div class="row"><b class="grow" style="font-size:24px;letter-spacing:3px">' + esc(g.public ? g.key : g.invite_code) + "</b>" + (g.is_owner && !g.public ? grBtn("gpCode", g.id, L("New code", "নতুন কোড")) : "") + "</div></div>";
  return html;
}
function groupLibrary(g) {
  const list = g.files || [], photos = list.filter(f => f.image), days = g.feed.attach && g.feed.attach.days;
  return '<div class="card">' + grHead(L("Photos and files", "ছবি ও ফাইল")) + '<p class="small mute" style="margin:0 0 10px">' + (g.feed.attach ? L("From the posts of the group.", "গ্রুপের পোস্ট থেকে।") + (days ? " " + L("Each one is deleted after " + days + " days.", "প্রতিটি " + N(days) + " দিন পর মুছে যায়।") : "") : L("Photos and files are turned off in this group.", "এই গ্রুপে ছবি ও ফাইল বন্ধ আছে।")) + "</p>" + (list.length ? "" : L("Nothing here yet.", "এখানে এখনো কিছু নেই।")) +
    (photos.length ? '<div class="gpics three">' + photos.map(photoBtn).join("") + "</div>" : "") + list.filter(f => !f.image).map(fileRow).join("") + "</div>";
}
function groupAbout(g) {
  const heads = g.people.filter(m => m.id === g.owner_id).concat(g.people.filter(m => m.moderator)).map(m => esc(m.name)).join(", ");
  return '<div class="card">' + grHead(L("About the group", "গ্রুপের পরিচিতি")) + (g.about ? '<p style="margin:0 0 10px;overflow-wrap:anywhere">' + esc(g.about) + "</p>" : "") + '<p style="margin:0 0 10px"><b>' + groupKind(g.public, g.people.length) + '</b><span class="small mute" style="display:block">' + (g.public ? L("Students of about your age find it and join at once. Posts stay inside the group.", "তোমার কাছাকাছি বয়সের শিক্ষার্থীরা খুঁজে পেয়ে সাথে সাথে যোগ দেয়। পোস্ট গ্রুপের ভেতরেই থাকে।") : L("Nobody finds it. The leader lets each student in.", "কেউ খুঁজে পাবে না। প্রত্যেককে লিডার ঢুকতে দেয়।")) + "</span></p>" +
    (g.key ? '<p style="margin:0 0 10px">🔑 ' + L("Key", "আইডি") + " <b>" + esc(g.key) + '</b><span class="small mute" style="display:block">' + L("Every group has its own key, because two groups can have one name.", "দুই গ্রুপের নাম এক হতে পারে, তাই প্রতিটি গ্রুপের নিজের আইডি আছে।") + "</span></p>" : "") + '<p style="margin:0">👑 ' + L("Who runs it", "কে চালায়") + ": <b>" + heads + "</b></p></div>" +
    '<div class="card">' + grHead("📜 " + L("Group rules", "গ্রুপের নিয়ম")) + (g.rules ? groupRules(g.rules) : '<p class="mute" style="margin:0">' + L("The leader has not written rules yet.", "লিডার এখনো নিয়ম লেখেনি।") + "</p>") + '<p class="small mute" style="margin:12px 0 0">' + L("In every group: be kind, and no phone numbers, emails or links. A post that members report is hidden until our team checks it.", "সব গ্রুপে: ভালো ব্যবহার করো। ফোন নম্বর, ইমেইল বা লিংক নয়। সদস্যরা অভিযোগ করলে আমাদের টিম না দেখা পর্যন্ত পোস্ট লুকানো থাকে।") + "</p></div>" +
    '<div class="card"><label class="row"><input type="checkbox" style="width:22px;height:22px;flex:none" data-a="gpMute"' + (g.muted ? "" : " checked") + "> " + L("Send me notifications from this group", "এই গ্রুপের নোটিফিকেশন পাঠাও") + '</label><div class="row wrap" style="margin-top:12px">' + grBtn("gpLeave", g.id, L("Leave", "ছেড়ে দাও")) + grBtn("grReport", g.id, L("Report", "রিপোর্ট")) + "</div></div>";
}
// Posts and students waiting for the leader or a moderator, and the leader's settings.
function groupManage(g) {
  const queue = g.queue || [];
  return '<h3 style="margin:0 4px 8px">' + L("Posts waiting", "অপেক্ষায় থাকা পোস্ট") + " (" + N(queue.length) + ")</h3>" + (queue.length ? "" : '<div class="card small mute">' + L("No posts are waiting for you.", "কোনো পোস্ট তোমার অপেক্ষায় নেই।") + "</div>") +
    queue.map(p => '<div class="card">' + groupPost(g, p, null, true) + '<div class="row" style="margin-top:12px">' + grBtn("gpApprove", p.id, L("Approve", "অনুমোদন দাও"), "btn grow") + grBtn("gpTurnDown", p.id, L("Turn down", "বাতিল করো"), "btn line grow") + "</div></div>").join("") +
    '<div class="card">' + grHead(L("Want to join", "যোগ দিতে চায়")) + (g.asking.length ? "" : '<p class="small mute" style="margin:0">' + L("Nobody is waiting.", "কেউ অপেক্ষায় নেই।") + "</p>") + g.asking.map(a => '<div class="row" style="padding:6px 0">' + face(a.name) + '<b class="grow">' + esc(a.name) + "</b>" + grBtn("gpNo", a.id, L("No", "না")) + grBtn("gpLetIn", a.id, L("Let in", "নাও"), "btn") + "</div>").join("") + "</div>" +
    (g.is_owner ? '<div class="card row wrap">' + grBtn("gpSettings", g.id, L("Group settings", "গ্রুপের সেটিংস"), "btn grow") + grBtn("gpClose", g.id, L("Close the group", "গ্রুপ বন্ধ করো")) + "</div>" : "");
}
ACT.gpApprove = d => grThen("POST", "/posts/" + d.id + "/approval", null, L("The post is in the group.", "পোস্টটি গ্রুপে গেছে।"));
ACT.gpTurnDown = d => grThen("DELETE", "/posts/" + d.id + "/approval");

VIEWS.group = function (p) {
  const g = groupNow, title = g && g.name ? esc(g.name) : L("Study group", "স্টাডি গ্রুপ");
  if (!S.acct) return needAcct(title);
  let html;
  if (!g) html = '<div class="empty"><span class="spin"></span></div>';
  else if (g.error) html = '<div class="empty"><div class="art">📡</div>' + esc(g.error) + "</div>";
  else {
    const waiting = g.asking.length + (g.queue || []).length;
    const tabs = [["posts", L("Posts", "পোস্ট")], ["study", L("Study", "পড়াশোনা")], ["people", L("Members", "সদস্য")]].concat(g.feed.typed ? [["files", L("Files", "ফাইল")]] : [], [["about", L("About and rules", "পরিচিতি ও নিয়ম")]], runs(g) ? [["manage", L("Manage", "পরিচালনা") + (waiting ? " · " + N(waiting) : "")]] : []);
    const part = { study: groupStudy, people: groupPeople, files: groupLibrary, about: groupAbout, manage: groupManage }[p.tab] || groupPosts;
    html = '<div class="card gcard">' + groupCover(g) + '<div class="ghead">' + groupEmblem(g) + '<span class="grow"><b style="font-size:20px;line-height:1.25">' + title + '</b><span class="small mute" style="display:block">' + groupKind(g.public, g.people.length) + "</span></span></div>" +
      '<div class="row" style="padding:0 14px 10px">' + (g.key ? '<button class="linkbtn small grow" style="text-align:start;text-decoration:none;min-height:44px" data-a="gpKey">🔑 ' + esc(g.key) + " ⧉</button>" : '<span class="grow"></span>') + (runs(g) || g.public ? '<button class="btn" data-a="gpTab" data-v="people">＋ ' + L("Invite", "ডাকো") + "</button>" : "") + "</div>" +
      '<div class="gtabs">' + tabs.map(x => '<button aria-pressed="' + (p.tab === x[0]) + '" data-a="gpTab" data-v="' + x[0] + '">' + x[1] + "</button>").join("") + "</div></div>" + part(g);
  }
  // Back from a practice or a battle, the numbers have changed: ask again whenever the screen is opened anew.
  return { title, nav: false, html, after: () => { if (!g || p.seen !== stack.length + ":" + groupVisit) { p.seen = stack.length + ":" + groupVisit; groupLook(p.id); } } };
};
let groupVisit = 0;
ACT.gpOpen = d => openGroup(d.id);
ACT.gpTab = d => { stack[stack.length - 1].p.tab = d.v; const at = ($(".gtabs") || {}).scrollLeft; groupDraw(); if ($(".gtabs")) $(".gtabs").scrollLeft = at; };
ACT.gpKey = () => copyText(groupNow.key);
ACT.gpYes = async d => { const r = await frDo("PUT", "/group-invites/" + d.id, null, L("You joined the group", "গ্রুপে যোগ দিয়েছ"), "group"); if (r) openGroup(d.id); };
ACT.gpInviteNo = d => frDo("DELETE", "/group-invites/" + d.id, null, "", "group");

// The two lists to pick a subject and a chapter. The chapter list follows the subject.
function pickChapter(title, okText, any, onOk, subjects) {
  const names = (subjects || groupSubjects).map(s => '<option value="' + s.id + '">' + esc(bn() ? s.name_bn : s.name_en) + "</option>").join("");
  modal('<h2 style="margin:0 0 6px;font-size:19px">' + title + '</h2><label class="f" for="gpSub">' + L("Subject", "বিষয়") + '</label><select id="gpSub" class="in">' + names + '</select><label class="f" for="gpCh">' + L("Chapter", "অধ্যায়") + '</label><select id="gpCh" class="in"></select><button class="btn block" style="margin-top:16px" id="gpOk">' + okText + "</button>");
  const sub = $("#gpSub"), ch = $("#gpCh");
  const fill = () => { const s = groupSubjects.find(x => x.id === Number(sub.value)); ch.innerHTML = (any ? '<option value="">' + any + "</option>" : "") + (s ? s.chapters : []).map(c => '<option value="' + c.id + '">' + N(c.number) + ". " + esc(c.name) + "</option>").join(""); };
  sub.onchange = fill; fill();
  $("#gpOk").onclick = () => { const s = Number(sub.value), c = Number(ch.value) || null; if (!any && !c) return; closeModal(); onOk(s, c); };
}
ACT.gpPractice = () => pickChapter(L("Group practice", "গ্রুপ অনুশীলন"), L("Start", "শুরু করো"), L("All chapters", "সব অধ্যায়"), (s, c) => grThen("POST", "/practices", { subject_id: s, chapter_id: c }), groupPlay);
ACT.gpWeak = d => grThen("POST", "/practices", { subject_id: Number(d.s), chapter_id: Number(d.c) }, L("Group practice started", "গ্রুপ অনুশীলন শুরু হয়েছে"));
ACT.gpTask = () => pickChapter(L("Add to the plan", "পরিকল্পনায় যোগ করো"), L("Add", "যোগ করো"), "", (s, c) => grThen("POST", "/tasks", { chapter_id: c }));
ACT.gpUntask = d => grThen("DELETE", "/tasks/" + d.id);
ACT.gpTick = (d, el) => grThen("PUT", "/tasks/" + d.id, { done: !!el.checked });
ACT.gpSit = async (d, b) => {
  b.disabled = true;
  const r = d.at ? await api("GET", "/attempts/" + d.at) : await api("POST", "/groups/" + groupNow.id + "/practices/" + d.id + "/attempt");
  b.disabled = false;
  if (r.status === 200 && r.data && r.data.attempt) { groupVisit++; examRun = null; useSheet(r.data); go("examrun", {}); } else toast(apiErr(r, "group"));
};
ACT.gpBattle = () => {
  modal('<h2 style="margin:0 0 6px;font-size:19px">' + L("Open a live battle", "লাইভ ব্যাটল খোলো") + '</h2><label class="f" for="gpSub">' + L("Subject", "বিষয়") + '</label><select id="gpSub" class="in">' + groupPlay.map(s => '<option value="' + s.id + '">' + esc(bn() ? s.name_bn : s.name_en) + "</option>").join("") + '</select><button class="btn block" style="margin-top:16px" id="gpOk">' + L("Next: invite your group", "এরপর: গ্রুপকে ডাকো") + "</button>");
  $("#gpOk").onclick = async () => { const s = Number($("#gpSub").value); closeModal(); const r = await grDo("POST", "/battles", { subject_id: s }); if (r) { groupVisit++; openBattle(r.data.id); } };
};

const grWrite = async (body, clear) => {
  const r = await grDo("POST", "/posts", Object.assign({ lang: bn() ? "bn" : "en" }, body), "", body.attachments ? 90000 : 30000);
  if (!r) return;
  const el = clear && $(clear); if (el) el.value = "";
  if (body.parent_id) groupReply = 0; else if (clear) groupFiles = [];
  if (r.data && r.data.waiting) toast(L("Sent. The leader reads it first.", "পাঠানো হয়েছে। লিডার আগে পড়বে।"));
  groupLook(groupNow.id);
};
const grAttached = body => groupFiles.length ? Object.assign(body, { attachments: groupFiles.map(f => ({ name: f.name, data: f.data })) }) : body;
ACT.gpPost = async (d, b) => {
  const v = $("#gpText").value.trim(); if (!v && !groupFiles.length) return;
  b.disabled = true; b.textContent = L("Sending…", "পাঠানো হচ্ছে…");
  await grWrite(grAttached({ body: v }), "#gpText");
  b.disabled = false; b.textContent = L("Post", "পোস্ট করো");
};
ACT.gpSend = d => { const v = $("#gpComment").value.trim(); if (v) grWrite({ body: v, parent_id: Number(d.id) }, "#gpComment"); };
ACT.gpReady = d => grWrite(Object.assign({ ready: Number(d.i) }, d.id ? { parent_id: Number(d.id) } : {}));
ACT.gpChapter = () => pickChapter(L("Share a chapter", "অধ্যায় শেয়ার করো"), L("Share", "শেয়ার করো"), "", (s, c) => grWrite(grAttached({ chapter_id: c, body: ($("#gpText") || { value: "" }).value.trim() }), "#gpText"));
ACT.gpReply = d => { groupReply = Number(d.id); const t = ($("#gpText") || {}).value; render(); if (t) $("#gpText").value = t; const el = $("#gpComment"); if (el) el.focus(); };
ACT.gpReact = d => grThen("PUT", "/posts/" + d.id + "/reaction", { kind: d.k });
ACT.gpOlder = () => { groupShown = groupNow.feed.posts.length; groupLook(groupNow.id); };
const findPost = id => { for (const p of groupNow.feed.posts) { if (p.id === id) return [p]; const c = p.comments.find(x => x.id === id); if (c) return [c, p]; } return []; };
// A sheet of choices: [text, what it does].
function choices(title, list) {
  modal('<h2 style="margin:0 0 10px;font-size:19px">' + title + '</h2><div style="display:grid;gap:8px">' + list.map((x, i) => '<button class="btn line block" id="pick' + i + '">' + x[0] + "</button>").join("") + '<button class="btn ghost block" data-a="closeModal">' + L("Cancel", "বাতিল") + "</button></div>");
  list.forEach((x, i) => { $("#pick" + i).onclick = () => { closeModal(); x[1](); }; });
}
function askText(title, value, okText, onOk) {
  modal('<h2 style="margin:0 0 10px;font-size:19px">' + title + '</h2><textarea id="gpAsk" class="in" maxlength="1000" aria-label="' + title + '">' + esc(value) + '</textarea><div class="row" style="margin-top:12px"><button class="btn line grow" data-a="closeModal">' + L("Cancel", "বাতিল") + '</button><button class="btn grow" id="gpOk">' + okText + "</button></div>");
  $("#gpOk").onclick = () => { const v = $("#gpAsk").value.trim(); closeModal(); onOk(v); };
}
ACT.gpMore = d => {
  const [p, parent] = findPost(Number(d.id)); if (!p) return;
  const at = "/posts/" + p.id, list = [];
  if (parent && parent.mine && parent.best_id !== p.id) list.push([L("Mark as best answer", "সেরা উত্তর হিসেবে বাছো"), () => grThen("PUT", "/posts/" + parent.id + "/answer", { comment_id: p.id })]);
  if (!parent && runs(groupNow) && !p.waiting) list.push([p.pinned ? L("Unpin", "পিন সরাও") : L("Pin", "পিন করো"), () => grThen("PUT", at + "/pin", { pinned: !p.pinned })]);
  if (!parent && p.mine && p.kind === "text" && p.body && !p.asked) list.push([L("Ask a teacher", "শিক্ষককে জিজ্ঞেস করো"), () => {
    const send = s => grThen("POST", at + "/question", s ? { subject_id: s } : {}, L("Sent to the Ask a question board.", "প্রশ্নের বোর্ডে পাঠানো হয়েছে।"));
    if (p.chapter_id) return ask(L("Ask a teacher", "শিক্ষককে জিজ্ঞেস করো"), L("This puts your question on the Ask a question board, where students of this subject can read it.", "তোমার প্রশ্ন প্রশ্নের বোর্ডে যাবে, যেখানে এই বিষয়ের শিক্ষার্থীরা পড়তে পারবে।"), L("Send", "পাঠাও"), () => send(0));
    choices(L("Which subject is it about?", "কোন বিষয়ের প্রশ্ন?"), groupSubjects.map(s => [esc(bn() ? s.name_bn : s.name_en), () => send(s.id)]));
  }]);
  if (p.mine && p.kind === "text") list.push([L("Edit", "সম্পাদনা"), () => askText(L("Edit", "সম্পাদনা"), p.body, L("Save", "সংরক্ষণ"), v => v && grThen("PUT", at, { body: v }))]);
  if (p.mine || (!p.waiting && runs(groupNow) && (groupNow.is_owner || p.user_id !== groupNow.owner_id))) list.push([L("Delete", "মুছে ফেলো"), () => ask(L("Delete this post?", "পোস্টটি মুছবে?"), L("You cannot undo this.", "এটি আর ফেরানো যাবে না।"), L("Delete", "মুছে ফেলো"), () => grThen("DELETE", at), true)]);
  if (!p.mine) list.push([L("Report", "রিপোর্ট"), () => askText(L("What is wrong with this post? (optional)", "পোস্টটিতে সমস্যা কী? (না লিখলেও চলবে)"), "", L("Report", "রিপোর্ট"), v => grThen("POST", at + "/reports", { reason: v.slice(0, 300) }, L("Thank you. Our team will look at it.", "ধন্যবাদ। আমাদের টিম দেখবে।")))]);
  choices(p.mine ? L("Your post", "তোমার পোস্ট") : esc(p.name), list);
};
ACT.gpMember = d => {
  const m = groupNow.people.find(x => x.id === Number(d.id)), list = []; if (!m) return;
  if (groupNow.is_owner) list.push(
    m.moderator ? [L("Take back moderator", "মডারেটর থেকে সরাও"), () => grThen("DELETE", "/moderators/" + m.id)] : [L("Make moderator", "মডারেটর বানাও"), () => grThen("POST", "/moderators/" + m.id, null, L("They can now approve posts and let students in.", "এখন সে পোস্ট অনুমোদন দিতে ও শিক্ষার্থী নিতে পারবে।"))],
    [L("Make leader", "লিডার বানাও"), () => ask(L("Make " + m.name + " the leader?", m.name + "-কে লিডার বানাবে?"), L("You stay in the group as a member.", "তুমি সদস্য হিসেবে গ্রুপে থাকবে।"), L("Make leader", "লিডার বানাও"), () => grThen("PUT", "/leader", { user_id: m.id }))]);
  if (groupNow.is_owner || (runs(groupNow) && !m.moderator && m.id !== groupNow.owner_id)) list.push(
    [m.silenced ? L("Let them post again", "আবার পোস্ট করতে দাও") : L("Stop posts for 7 days", "৭ দিন পোস্ট বন্ধ রাখো"), () => grThen("PUT", "/members/" + m.id, { silent: !m.silenced })],
    [L("Remove", "বাদ দাও"), () => ask(L("Remove " + m.name + "?", m.name + "-কে বাদ দেবে?"), L("They cannot come back with the code. You can invite them again.", "কোড দিয়ে আর ফিরতে পারবে না। তুমি আবার ডাকতে পারবে।"), L("Remove", "বাদ দাও"), () => grThen("DELETE", "/members/" + m.id), true)]);
  list.push([L("Report", "রিপোর্ট"), () => ACT.userReport({ id: m.id, n: m.name })]);
  choices(esc(m.name), list);
};
ACT.gpLetIn = d => grThen("PUT", "/requests/" + d.id);
ACT.gpNo = d => grThen("DELETE", "/requests/" + d.id);
ACT.gpInvite = d => grThen("POST", "/invites", { user_id: Number(d.id) }, L("Invitation sent", "আমন্ত্রণ পাঠানো হয়েছে"));
ACT.gpCode = () => ask(L("Make a new code?", "নতুন কোড বানাবে?"), L("The old code stops working.", "পুরোনো কোড আর কাজ করবে না।"), L("New code", "নতুন কোড"), () => grThen("POST", "/code"));
ACT.gpMute = (d, el) => grThen("PUT", "/notifications", { muted: !el.checked });
const groupGone = () => { stack = stack.filter(x => x.v !== "group"); render(); };
ACT.gpLeave = () => ask(L("Leave this group?", "গ্রুপ ছেড়ে দেবে?"), groupNow.is_owner ? L("A moderator, or the member who joined first, becomes the leader.", "একজন মডারেটর, অথবা যে সবার আগে যোগ দিয়েছে, সে লিডার হবে।") : groupNow.public ? L("You can join again any time.", "যেকোনো সময় আবার যোগ দিতে পারবে।") : L("You need the leader to let you in again.", "আবার ঢুকতে লিডারের অনুমতি লাগবে।"), L("Leave", "ছেড়ে দাও"), async () => { if (await grDo("DELETE", "")) groupGone(); }, true);
ACT.gpClose = () => ask(L("Close the group?", "গ্রুপ বন্ধ করবে?"), L("It closes for every member, and its posts are deleted. You cannot undo this.", "সব সদস্যের জন্য বন্ধ হবে, আর পোস্টগুলো মুছে যাবে। এটি আর ফেরানো যাবে না।"), L("Close the group", "গ্রুপ বন্ধ করো"), async () => { if (await grDo("POST", "/closure")) groupGone(); }, true);
ACT.gpSettings = () => groupForm(L("Group settings", "গ্রুপের সেটিংস"), groupNow, groupNow.can_open || groupNow.public, async body => {
  const r = await api("PUT", "/groups/" + groupNow.id, body);
  if (r.status === 204) { toast(L("Saved", "সংরক্ষণ হয়েছে")); groupLook(groupNow.id); }
  return r;
});
/* A question from a finished sheet goes into a group as a post. */
ACT.gpShare = async d => {
  const r = await api("GET", "/friends"), list = (r.data && r.data.groups) || [];
  if (r.status !== 200) return toast(apiErr(r));
  if (!list.length) return toast(L("You are not in a study group yet.", "তুমি এখনো কোনো স্টাডি গ্রুপে নেই।"));
  choices(L("Share this question with a group", "প্রশ্নটি গ্রুপে শেয়ার করো"), list.map(g => [esc(g.name), async () => { const s = await api("POST", "/groups/" + g.id + "/posts", { question_id: Number(d.id) }); toast(s.status === 201 ? L("Shared with your group.", "তোমার গ্রুপে শেয়ার হয়েছে।") : apiErr(s, "group")); }]));
};

/* ---- live battles: 2 or more students answer the same questions at the same time. The seats are the bubbles of an
   answer sheet, and one fills when a student sits down. The lobby asks the server every few seconds; when the countdown
   ends, everyone's questions open in the exam screen by themselves. ---- */
let battleList = null, battleNow = null, battleTimer = null, battleOpening = false;
const battleName = b => esc(bn() ? b.subject_bn : b.subject);
const battleDo = async (method, path, body, field) => {
  const r = await api(method, path, body);
  if (r.status >= 200 && r.status < 300) return r;
  toast(apiErr(r, field || "battle")); return null;
};
function openBattle(id) { battleNow = null; battleText = ""; battleShown = 0; battleOpening = false; go("battle", { id: Number(id) }); }
VIEWS.battles = function () {
  const title = L("Live battle", "লাইভ ব্যাটল");
  if (!S.acct) return needAcct(title);
  const d = battleList;
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else {
    const rows = (head, list, buttons) => list.length ? '<h3 style="margin:16px 4px 8px">' + head + '</h3><div class="list">' + list.map(b => '<div class="li"><span class="t"><b>' + battleName(b) + "</b><span>" + (b.is_host ? L("Your battle", "তোমার ব্যাটল") : esc(b.host)) + " · " + N(b.questions) + L(" questions · ", "টি প্রশ্ন · ") + N(b.players) + L(" players", " জন") + '</span></span>' + buttons(b) + "</div>").join("") + "</div>" : "";
    const open = (label, line) => b => '<button class="btn' + (line ? " line" : "") + '" data-a="btOpen" data-id="' + b.id + '">' + label + "</button>";
    html = rows(L("You are invited", "তোমাকে ডাকা হয়েছে"), d.invites, b => '<button class="btn line" data-a="btNo" data-id="' + b.id + '">' + L("No thanks", "না, থাক") + '</button><button class="btn" data-a="btYes" data-id="' + b.id + '">' + L("Join", "যোগ দাও") + "</button>") +
      rows(L("Open now", "এখন চলছে"), d.open, open(L("Go back in", "আবার ঢোকো")));
    if (!d.on) html += '<div class="empty">' + L("Battles are turned off right now.", "ব্যাটল এখন বন্ধ আছে।") + "</div>";
    else {
      const mins = Math.ceil(d.questions * d.seconds_per_question / 60);
      html += '<div class="card"><h3 style="margin:0 0 4px">' + L("Start a new battle", "নতুন ব্যাটল শুরু করো") + '</h3><p class="small mute" style="margin:0">' + L("Answer the same " + d.questions + " questions at the same time as other students. It takes " + mins + " minutes.", "অন্য শিক্ষার্থীদের সাথে একই সময়ে একই " + N(d.questions) + "টি প্রশ্নের উত্তর দাও। সময় লাগবে " + N(mins) + " মিনিট।") + '</p><label class="f" for="btSub">' + L("Subject", "বিষয়") + '</label><select id="btSub" class="in">' + d.subjects.map(x => '<option value="' + x.id + '">' + esc(bn() ? x.name_bn : x.name_en) + "</option>").join("") + '</select><button class="btn block" style="margin-top:14px" data-a="btNew">' + L("Next: invite players", "এরপর: খেলোয়াড় ডাকো") + "</button></div>";
    }
    html += rows(L("Finished battles", "শেষ হওয়া ব্যাটল"), d.past, open(L("Result", "ফলাফল"), true));
  }
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", "/battles").then(r => {
        battleList = r.status === 200 && r.data ? r.data : { error: r.status === 409 ? L("Pick your group in your profile first.", "আগে প্রোফাইলে তোমার বিভাগ বেছে নাও।") : apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "battles") render();
        setTimeout(() => { battleList = null; }, 0);
      });
    }
  };
};
ACT.btOpen = d => openBattle(d.id);
ACT.btNew = async (d, b) => { b.disabled = true; const r = await battleDo("POST", "/battles", { subject_id: Number($("#btSub").value) }, "subject_id"); b.disabled = false; if (r) openBattle(r.data.id); };
ACT.btYes = async d => { if (await battleDo("POST", "/battles/" + d.id + "/seat")) openBattle(d.id); else render(); };
ACT.btNo = async d => { if (await battleDo("DELETE", "/battles/" + d.id)) render(); };

const battleClock = s => Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");
const battleLeft = b => { const to = b.stage === "countdown" ? b.starts_at : b.ends_at; return to ? Math.max(0, Math.ceil((new Date(to).getTime() - Date.now() - clockSkew) / 1000)) : 0; };
const battleSeats = (b, max) => {
  const sat = b.players.filter(p => p.status === "joined"), letters = bn() ? "কখগঘঙচছজঝঞ" : "ABCDEFGHIJ";
  let html = "";
  for (let i = 0; i < Math.max(max, sat.length); i++) {
    const p = sat[i], first = p ? (window.Intl && Intl.Segmenter ? [...new Intl.Segmenter("bn", { granularity: "grapheme" }).segment(p.name)][0].segment : Array.from(p.name)[0]) : "";
    html += '<li><span class="seat' + (p ? " on" : "") + '">' + (p ? (p.ready ? "✓" : esc(first.toUpperCase())) : letters[i]) + "</span><b>" + (p ? (p.me ? L("You", "তুমি") : esc(p.name)) : L("Empty", "খালি")) + "</b>" + (p && p.host ? "<span>" + L("Host", "আয়োজক") + "</span>" : "") + "</li>";
  }
  return '<ol class="seats">' + html + "</ol>";
};
async function battleLook(id) {
  const r = await api("GET", "/battles/" + id + "?q=" + encodeURIComponent(battleText) + "&shown=" + battleShown), cur = stack[stack.length - 1];
  if (!cur || cur.v !== "battle" || cur.p.id !== id) return;
  // A lost connection keeps the lobby on the screen: the next look may work.
  if (r.status === 200 && r.data) {
    clockSkew = new Date(r.data.battle.now).getTime() - Date.now();
    const same = battleNow && !battleNow.error && JSON.stringify({ ...battleNow, now: 0 }) === JSON.stringify({ ...r.data.battle, now: 0 });
    battleNow = r.data.battle;
    if (!same) {
      // A refresh of the lobby must not take the keyboard away from a student who is searching.
      const typing = document.activeElement && document.activeElement.id === "btSearch", at = typing ? document.activeElement.selectionStart : 0, text = typing ? document.activeElement.value : "";
      render();
      const box = typing && $("#btSearch");
      if (box) { box.value = text; box.focus(); box.setSelectionRange(at, at); }
    }
  } else if (!battleNow) { battleNow = { error: apiErr(r) }; render(); }
}
async function battlePlay(b) {
  if (battleOpening) return;
  battleOpening = true;
  const r = await api("POST", "/battles/" + b.id + "/attempt"), cur = stack[stack.length - 1];
  battleOpening = false;
  if (r.status !== 200 || !r.data || !r.data.attempt || !cur || cur.v !== "battle") return;
  if (r.data.attempt.submitted_at) return battleLook(b.id);
  examRun = null; battleNow = null; useSheet(r.data); go("examrun", {});
}
let battleTicks = 0, battleText = "", battleShown = 0;
const battlePeople = b => {
  const people = (head, list) => list.length ? '<h3 style="margin:14px 0 0">' + head + "</h3>" + list.map(x => personRow(x, '<button class="btn" data-a="btInvite" data-id="' + x.user_id + '">' + L("Invite", "ডাকো") + "</button>")).join("") : "";
  return people(L("Your group", "তোমার গ্রুপ"), b.group || []) + people(L("Your friends", "তোমার বন্ধুরা"), b.friends) + people(L("Other students", "অন্য শিক্ষার্থীরা"), b.others) + ((b.group || []).length + b.friends.length + b.others.length ? "" : noStudent()) + (b.more ? moreButton("btMore", b.others.length) : "");
};
ACT.btMore = d => { battleShown = Number(d.n); battleLook(battleNow.id); };
function battleTick() {
  const cur = stack[stack.length - 1], b = battleNow;
  if (!cur || cur.v !== "battle" || (b && (b.error || b.stage === "done" || b.stage === "closed"))) { clearInterval(battleTimer); battleTimer = null; return; }
  if (++battleTicks % 5 === 0) battleLook(cur.p.id);
  if (!b) return;
  const left = battleLeft(b), el = $("#btLeft");
  if (el) el.textContent = b.stage === "countdown" ? N(left) : N(battleClock(left));
  if (b.status === "joined" && !b.finished && (b.stage === "playing" || (b.stage === "countdown" && left === 0))) battlePlay(b);
}
VIEWS.battle = function (p) {
  const title = L("Live battle", "লাইভ ব্যাটল"), b = battleNow && (battleNow.error || battleNow.id === p.id) ? battleNow : null;
  if (!S.acct) return needAcct(title);
  let html;
  if (!b) html = '<div class="empty"><span class="spin"></span></div>';
  else if (b.error) html = '<div class="empty"><div class="art">📡</div>' + esc(b.error) + "</div>";
  else {
    const sat = b.players.filter(x => x.status === "joined"), asked = b.players.filter(x => x.status === "invited"), me = b.players.find(x => x.me);
    html = '<h2 style="margin:0">' + battleName(b) + '</h2><p class="small mute" style="margin:2px 0 12px">' + (b.is_host ? L("Your battle", "তোমার ব্যাটল") : L(esc(b.host) + "'s battle", esc(b.host) + "-এর ব্যাটল")) + " · " + N(b.questions) + L(" questions · ", "টি প্রশ্ন · ") + N(battleClock(b.seconds)) + "</p>";
    if (b.stage === "closed") html += '<div class="empty">' + L("This battle was closed before it started.", "শুরু হওয়ার আগেই ব্যাটলটি বন্ধ হয়েছে।") + "</div>";
    if (b.stage === "waiting") {
      html += '<div class="card">' + battleSeats(b, b.max_players);
      if (b.status === "invited") html += '<div class="grid2"><button class="btn line" data-a="btLeave">' + L("No thanks", "না, থাক") + '</button><button class="btn" data-a="btSit">' + L("Join", "যোগ দাও") + "</button></div>";
      else if (b.is_host) html += sat.length < 2 ? '<p style="text-align:center;margin:0" role="status"><b>' + L("Waiting for players. Invite someone below.", "খেলোয়াড়ের অপেক্ষা। নিচ থেকে কাউকে ডাকো।") + "</b></p>" : '<button class="btn block" data-a="btStart">' + L("Start now with " + sat.length + " players", N(sat.length) + " জন নিয়ে এখনই শুরু করো") + "</button>";
      else html += '<p style="text-align:center;margin:0" role="status">' + L("You are in. Wait for " + esc(b.host) + " to start.", "তুমি যোগ দিয়েছ। " + esc(b.host) + " শুরু করা পর্যন্ত অপেক্ষা করো।") + "</p>";
      html += "</div>";
      if (b.is_host) {
        html += '<div class="card"><h3 style="margin:0">' + L("Invite players", "খেলোয়াড় ডাকো") + "</h3>" + searchBox("btSearch", battleText) + '<div id="btPeople">' + battlePeople(b) + "</div>" +
          (asked.length ? '<p class="small mute" style="margin-bottom:0">' + L("Invited, no answer yet: ", "ডাকা হয়েছে, এখনো উত্তর আসেনি: ") + asked.map(x => esc(x.name)).join(", ") + "</p>" : "") + "</div>";
      }
      if (b.status === "joined") html += '<button class="btn line block" data-a="btLeave">' + (b.is_host ? L("Close the battle", "ব্যাটল বন্ধ করো") : L("Leave", "বের হও")) + "</button>";
    }
    if (b.stage === "countdown") html += '<div class="card" style="text-align:center"><b>' + L("Get ready", "তৈরি হও") + '</b><div class="seat big" id="btLeft" role="timer">' + N(battleLeft(b)) + "</div>" + battleSeats(b, sat.length) + "</div>";
    if (b.stage === "playing") html += '<div class="card" style="text-align:center"><p role="status">' + (b.finished ? L("Your answers are in. Waiting for the others: ", "তোমার উত্তর জমা হয়েছে। অন্যদের জন্য অপেক্ষা: ") + '<b id="btLeft">' + N(battleClock(battleLeft(b))) + "</b>" : L("Opening the questions…", "প্রশ্ন খুলছে…")) + "</p>" + battleSeats(b, sat.length) + "</div>";
    if (b.stage === "done") {
      html += '<div class="card" style="text-align:center">' + (me && me.correct != null ? '<div class="small mute">' + L("Your right answers", "তোমার সঠিক উত্তর") + '</div><div class="score">' + N(me.correct) + "/" + N(b.questions) + "</div><p>" + (me.rank === 1 && me.correct > 0 ? L("First place. Well played!", "প্রথম স্থান। দারুণ খেলেছ!") : L("Good effort. See the ones you missed, then play again.", "ভালো চেষ্টা। যেগুলো ভুল হয়েছে দেখে আবার খেলো।")) + "</p>" : "<p>" + L("You did not play this time. The next battle is one tap away.", "এবার খেলা হয়নি। পরের ব্যাটল এক চাপেই শুরু করা যায়।") + "</p>") +
        '<p class="small mute">' + L("Together you all got " + b.together + " right.", "সবাই মিলে " + N(b.together) + "টি সঠিক করেছ।") + '</p><div class="grid2">' + (b.attempt_id ? '<button class="btn line" data-a="btSheet" data-id="' + b.attempt_id + '">' + L("See answers", "উত্তর দেখো") + "</button>" : "") + '<button class="btn" data-a="btAgain">' + L("Play again", "আবার খেলো") + "</button></div></div>" +
        '<div class="list">' + sat.map(x => '<div class="li"' + (x.me ? ' style="background:var(--pri-soft)"' : "") + '><span class="num"' + (x.rank === 1 ? ' style="background:#ffc542;border-color:#ffc542;color:#2c1e00"' : "") + ">" + (x.rank ? N(x.rank) : "·") + '</span><span class="t"><b>' + (x.me ? L("You", "তুমি") : esc(x.name)) + "</b>" + (x.correct != null ? "<span>" + N(x.correct) + "/" + N(b.questions) + " · " + N(battleClock(x.seconds || 0)) + "</span>" : "") + "</span>" + (x.me ? "" : '<button class="linkbtn" data-a="userReport" data-place="battle" data-id="' + x.user_id + '" data-n="' + esc(x.name) + '" aria-label="' + L("Report ", "রিপোর্ট ") + esc(x.name) + '">' + L("Report", "রিপোর্ট") + '</button>') + "</div>").join("") + "</div>";
    }
  }
  return {
    title, nav: false, html,
    after: () => {
      if (!b) battleLook(p.id);
      onSearch("btSearch", text => { battleText = text; battleShown = 0; battleLook(p.id); });
      if (!battleTimer && !(b && (b.error || b.stage === "done" || b.stage === "closed"))) battleTimer = setInterval(battleTick, 500);
    }
  };
};
const battleAct = async (method, rest, body) => { const id = battleNow.id; if (await battleDo(method, "/battles/" + id + rest, body)) battleLook(id); };
ACT.btSit = async () => { const b = battleNow; if (await battleDo("POST", "/battles/" + b.id + "/seat")) battleLook(b.id); };
ACT.btStart = () => battleAct("POST", "/start");
ACT.btInvite = d => battleAct("POST", "/invites", { user_id: Number(d.id) });
ACT.btLeave = () => {
  const b = battleNow, out = async () => { if (await battleDo("DELETE", "/battles/" + b.id)) back(); };
  if (b.status === "invited") return out();
  ask(b.is_host ? L("Close this battle?", "ব্যাটলটি বন্ধ করবে?") : L("Leave this battle?", "ব্যাটল ছেড়ে যাবে?"), b.is_host ? L("It closes for everyone who joined.", "যারা যোগ দিয়েছে সবার জন্য বন্ধ হয়ে যাবে।") : L("You can come back while the battle is waiting.", "ব্যাটল শুরু হওয়ার আগে আবার ফিরে আসতে পারবে।"), b.is_host ? L("Close the battle", "ব্যাটল বন্ধ করো") : L("Leave", "বের হও"), out);
};
ACT.btSheet = async d => { const r = await api("GET", "/attempts/" + d.id); if (r.status === 200 && r.data && r.data.attempt) { examRun = null; useSheet(r.data); go("examrun", {}); } else toast(apiErr(r)); };
ACT.btAgain = () => { stack = stack.filter(x => x.v !== "battle" && x.v !== "battles"); go("battles", {}); };

/* ---- school battle: schools ranked by average XP per active student, the class battle inside the student's school,
   and a search to pick the school ---- */
let schoolCache = null;
VIEWS.schools = function () {
  const title = L("School battle", "স্কুল প্রতিযোগিতা");
  if (!S.acct) return needAcct(title);
  const d = schoolCache;
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else {
    html = '<div class="card">' + (d.school ? "<b>" + esc(bn() ? d.school.name_bn : d.school.name_en) + '</b><div class="small mute">' + (d.mine ? L("Rank ", "র‍্যাঙ্ক ") + N(d.mine.rank) + " · " + N(d.mine.avg_xp) + L(" XP average", " গড় XP") : L("Not ranked yet: " + d.min_active + " students need to practise this week.", "এখনো র‍্যাঙ্ক নেই: এই সপ্তাহে " + N(d.min_active) + " জনকে অনুশীলন করতে হবে।")) + "</div>"
      : '<div class="small">' + L("Pick your school to play for it.", "তোমার স্কুল বেছে নাও।") + "</div>") +
      '<div class="row" style="margin-top:8px"><input id="schQ" class="grow" placeholder="' + L("Search school or EIIN", "স্কুল বা EIIN খোঁজো") + '"><button class="btn line" data-a="schFind">' + L("Search", "খোঁজো") + '</button></div><div id="schList"></div></div>';
    if (d.classes && d.classes.length) html += '<h3 style="margin:16px 4px 8px">' + L("Class battle", "ক্লাসের লড়াই") + '</h3><div class="list card" style="padding:0">' + d.classes.map((c, i) => '<div class="li"><span class="num">' + N(i + 1) + '</span><span class="t"><b>' + esc(bn() ? c.name_bn : c.name_en) + "</b><span>" + N(c.active) + L(" students", " জন") + "</span></span><b>" + N(c.avg_xp) + "</b></div>").join("") + "</div>";
    html += '<h3 style="margin:16px 4px 8px">' + L("Top schools this week", "এই সপ্তাহের সেরা স্কুল") + "</h3>" + (d.ranks.length ? '<div class="list card" style="padding:0">' + d.ranks.map(r => '<div class="li"' + (d.mine && r.school_id === d.mine.school_id ? ' style="background:var(--pri-soft)"' : "") + '><span class="num">' + N(r.rank) + '</span><span class="t"><b>' + esc(bn() ? r.name_bn : r.name_en) + "</b><span>" + esc(r.district) + "</span></span><b>" + N(r.avg_xp) + "</b></div>").join("") + "</div>" : '<div class="empty">' + L("No school has enough active students yet.", "এখনো কোনো স্কুলে যথেষ্ট সক্রিয় শিক্ষার্থী নেই।") + "</div>") +
      '<p class="tiny mute" style="text-align:center">' + L("Average XP per student who practised this week, so small schools can win.", "এই সপ্তাহে অনুশীলন করা শিক্ষার্থীদের গড় XP, তাই ছোট স্কুলও জিততে পারে।") + "</p>";
  }
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", "/school-battle").then(r => {
        schoolCache = r.status === 200 && r.data ? r.data : { error: apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "schools") render();
        setTimeout(() => { schoolCache = null; }, 0);
      });
    }
  };
};
ACT.schFind = async () => {
  const q = ($("#schQ") || {}).value || ""; if (q.trim().length < 2) return;
  const r = await api("GET", "/schools?q=" + encodeURIComponent(q.trim()));
  const list = (r.data && r.data.schools) || [], box = $("#schList"); if (!box) return;
  box.innerHTML = list.length ? list.map(x => '<button class="btn line block" style="margin-top:6px;text-align:left" data-a="schPick" data-id="' + x.id + '">' + esc(bn() ? x.name_bn : x.name_en) + ' <span class="tiny mute">' + esc(x.district) + "</span></button>").join("") : '<p class="small mute">' + L("No school found.", "কোনো স্কুল পাওয়া যায়নি।") + "</p>";
};
ACT.schPick = async d => { const r = await api("PUT", "/me/school", { school_id: Number(d.id) }); if (r.status === 204) { toast(L("School saved", "স্কুল সংরক্ষিত")); render(); } else toast(apiErr(r)); };


/* ---- classes: join a teacher's class with its invite code and do the assignments it sets, soonest due first ---- */
let classCache = null;
VIEWS.classes = function () {
  const title = L("My classes", "আমার ক্লাস");
  if (!S.acct) return needAcct(title);
  const d = classCache;
  let html = '<div class="card"><div class="small">' + L("Got a code from your teacher? Join the class here.", "শিক্ষকের কাছ থেকে কোড পেয়েছ? এখানে ক্লাসে যোগ দাও।") +
    '</div><div class="row" style="margin-top:8px"><input id="clCode" class="grow" maxlength="12" autocapitalize="characters" placeholder="' + L("Class code", "ক্লাস কোড") + '"><button class="btn" data-a="clJoin">' + L("Join", "যোগ দাও") + "</button></div></div>";
  if (d == null) html += '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html += '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else {
    if (d.classes.length) html += '<div class="small mute" style="margin:12px 4px">' + d.classes.map(c => '<div class="row" style="padding:4px 0"><span class="grow">' + esc(c.name) + (c.teacher ? " · " + esc(c.teacher) : "") + "</span>" + (c.teacher_id ? chatButton(c.teacher_id) : "") + "</div>").join("") + "</div>";
    html += '<h3 style="margin:16px 4px 8px">' + L("Assignments", "অ্যাসাইনমেন্ট") + "</h3>" + (d.assignments.length ? '<div class="list card" style="padding:0">' + d.assignments.map(a => {
      const due = new Date(a.due_at), state = a.completed_at ? "✅ " + L("Done", "শেষ") : a.late ? L("Past due, you can still do it", "সময় পেরিয়েছে, এখনো করতে পারো") : L("Due ", "শেষ সময় ") + due.toLocaleString(bn() ? "bn-BD" : "en-GB", { weekday: "short", day: "numeric", month: "short", hour: "numeric", minute: "2-digit" });
      return '<div class="li"><span class="t"><b>' + esc(a.title) + "</b><span>" + esc(a.class_name) + " · " + state + "</span></span>" +
        (a.completed_at && a.kind !== "chapter" ? "" : '<button class="btn' + (a.completed_at ? " line" : " ghost") + '" data-a="clStart" data-id="' + a.id + '">' + L("Start", "শুরু") + "</button>") + "</div>";
    }).join("") + "</div>" : '<div class="empty">' + L("No assignments yet.", "এখনো কোনো অ্যাসাইনমেন্ট নেই।") + "</div>");
  }
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", "/classes").then(r => {
        classCache = r.status === 200 && r.data ? r.data : { error: apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "classes") render();
        setTimeout(() => { classCache = null; }, 0);
      });
    }
  };
};
ACT.clJoin = async (d, b) => {
  const code = (($("#clCode") || {}).value || "").trim(); if (!code) return;
  b.disabled = true; const r = await api("POST", "/classes/join", { code }); b.disabled = false;
  if (r.status === 200) { toast(L("Joined ", "যোগ দিয়েছ: ") + r.data.class.name); render(); } else toast(apiErr(r, "code"));
};
ACT.clStart = async (d, b) => {
  b.disabled = true; const r = await api("POST", "/assignments/" + d.id + "/attempt"); b.disabled = false;
  if (r.status === 200 && r.data && r.data.attempt) { examRun = null; useSheet(r.data); go("examrun", {}); } else toast(apiErr(r, "assignment"));
};
/* ---- weekly league: about 30 students of the same group race for XP until Friday. Only the upper part of the table
   is listed, with the student's own line, percentile and personal best; moving down is never announced. ---- */
let leagueCache = null;
VIEWS.league = function () {
  const title = L("My league", "আমার লিগ");
  if (!S.acct) return needAcct(title);
  const d = leagueCache, me = S.acct.user ? S.acct.user.id : 0;
  let html;
  if (d == null) html = '<div class="empty"><span class="spin"></span></div>';
  else if (d.error) html = '<div class="empty"><div class="art">📡</div>' + esc(d.error) + "</div>";
  else if (!d.league) html = '<div class="empty"><div class="art">🌱</div>' + L("Leagues are for Class 6 and up. Keep practising and watch your own XP grow!", "লিগ ষষ্ঠ শ্রেণি ও তার উপরের জন্য। অনুশীলন চালিয়ে যাও, নিজের XP বাড়তে দেখো!") + "</div>";
  else {
    const g = d.league;
    html = (g.last_week ? '<div class="card" style="background:var(--pri-soft)"><b>🎉 ' + L("You moved up to " + esc(g.last_week.tier_en) + "!", "তুমি " + esc(g.last_week.tier_bn) + " লিগে উঠেছ!") + "</b></div>" : "") +
      '<div class="card"><h2 style="margin:0">' + esc(bn() ? g.tier_bn : g.tier_en) + " " + L("league", "লিগ") + '</h2><p class="small mute" style="margin:4px 0 0">' +
      L("The top " + g.promote + " move up on Saturday. Every right answer earns XP.", "শনিবার উপরের " + N(g.promote) + " জন পরের লিগে উঠবে। প্রতিটি সঠিক উত্তরে XP।") + "</p>" +
      '<div class="stat"><div><b>' + N(g.mine.xp) + "</b><span>" + L("XP this week", "এই সপ্তাহের XP") + "</span></div><div><b>" + L("Top ", "সেরা ") + N(g.percentile) + "%</b><span>" + L("of your league", "লিগে") + "</span></div><div><b>" + N(g.best) + "</b><span>" + L("Personal best", "নিজের সেরা") + "</span></div></div></div>" +
      '<div class="list card" style="padding:0">' + g.rows.map(r => '<div class="li"' + (r.user_id === me ? ' style="background:var(--pri-soft)"' : "") + '><span class="num">' + N(r.rank) + '</span><span class="t"><b>' + esc(r.name) + "</b><span>" + (!g.top_tier && r.rank <= g.promote ? L("▲ moving up", "▲ উপরে উঠছে") : "") + "</span></span><b>" + N(r.xp) + " XP</b></div>").join("") + "</div>" +
      '<button class="btn line block" data-a="go" data-v="ranks">' + L("National board", "জাতীয় বোর্ড") + "</button>" +
      '<p class="tiny mute" style="text-align:center">' + L("Every week is a fresh start.", "প্রতি সপ্তাহ নতুন শুরু।") + "</p>";
  }
  return {
    title, nav: false, html,
    after: () => {
      if (d != null) return;
      api("GET", "/league").then(r => {
        leagueCache = r.status === 200 && r.data ? r.data : { error: r.status === 409 ? L("Pick your group in your profile first.", "আগে প্রোফাইলে তোমার বিভাগ বেছে নাও।") : apiErr(r) };
        const cur = stack[stack.length - 1]; if (cur && cur.v === "league") render();
        setTimeout(() => { leagueCache = null; }, 0);
      });
    }
  };
};

/* ---------------- boot ---------------- */
if (window.AndroidBridge) document.documentElement.classList.add("native");
document.addEventListener("keydown", e => { if (e.key === "Escape" && modalOpen) closeModal(); if (e.key === "Enter" && !e.shiftKey && e.target.id === "chatIn") { e.preventDefault(); ACT.chatSend(); } });
document.addEventListener("click", e => { // open web links outside the app
  const a = e.target.closest("a[href^='http']"); if (!a) return;
  if (window.AndroidBridge && window.AndroidBridge.openUrl) { e.preventDefault(); window.AndroidBridge.openUrl(a.href); }
});
render();
/* ---- app version and error reports: "update available", a friendly stop below the minimum version, and crashes and
   script errors sent to the server so the team can fix them ---- */
const APP = (() => { try { return JSON.parse((window.AndroidBridge && AndroidBridge.appInfo && AndroidBridge.appInfo()) || "{}"); } catch (e) { return {}; } })();
function reportError(kind, message, stack, source) {
  S.errq = S.errq || [];
  if (S.errq.length >= 20 || S.errq.some(e => e.message === String(message).slice(0, 1000))) return;
  S.errq.push({ kind, message: String(message || "Error").slice(0, 1000), stack: String(stack || "").slice(0, 8000), source: String(source || "").slice(0, 300), app_version: APP.code || 0, version_name: APP.name || "", device: APP.device || navigator.userAgent.slice(0, 150) });
  save();
}
async function sendErrors() {
  if (!serverUrl()) return;
  while ((S.errq || []).length) {
    const r = await api("POST", "/client-errors", S.errq[0]);
    if (r.status !== 201 && r.status !== 422) return;
    S.errq.shift(); save();
  }
}
window.addEventListener("error", e => reportError("js", e.message, e.error && e.error.stack, (e.filename || "") + ":" + (e.lineno || 0)));
window.addEventListener("unhandledrejection", e => reportError("js", (e.reason && e.reason.message) || String(e.reason), e.reason && e.reason.stack, "promise"));
(() => {
  const crash = window.AndroidBridge && AndroidBridge.takeCrash ? AndroidBridge.takeCrash() : "";
  if (crash) reportError("crash", crash.split("\n")[0], crash, "android");
})();
async function checkVersion() {
  if (!serverUrl() || !APP.code) return;
  const r = await api("GET", "/version");
  if (r.status !== 200 || !r.data) return;
  S.ver = { latest: r.data.latest_version || 0, name: r.data.latest_name || "", min: r.data.min_version || 0, url: r.data.update_url || "" };
  const b = r.data.brand, clean = s => String(s || "").replace(/[<>"]/g, "").trim();
  const was = JSON.stringify(S.brand || null);
  S.brand = b && clean(b.name_en) && clean(b.name_bn) && (b.name_en !== "Prostuti" || b.name_bn !== "প্রস্তুতি")
    ? { en: clean(b.name_en), bn: clean(b.name_bn), letters: clean(b.letters) } : null;
  save();
  if (JSON.stringify(S.brand) !== was && stack.length === 1 && stack[0].v === "home") render();
  updateGate();
}
const updateUrl = () => (S.ver && S.ver.url) || "https://play.google.com/store/apps/details?id=com.prostuti.app";
function updateGate() {
  const v = S.ver; if (!v || !APP.code) return;
  if (v.min && APP.code < v.min && !document.getElementById("updateGate")) {
    const d = document.createElement("div");
    d.id = "updateGate";
    d.setAttribute("role", "dialog"); d.setAttribute("aria-modal", "true");
    d.style.cssText = "position:fixed;inset:0;z-index:9999;background:var(--bg,#F6F4EE);display:flex;align-items:center;justify-content:center;padding:24px";
    d.innerHTML = '<div class="card" style="max-width:360px;text-align:center"><div style="font-size:44px" aria-hidden="true">⬆️</div><h2>' + L("Time to update Prostuti", "প্রস্তুতি আপডেট করো") + '</h2><p class="small mute">' +
      L("This version is too old to keep your progress in step with the website. Update for free to carry on — your saved work stays on this phone.", "এই সংস্করণটি অনেক পুরনো। বিনা খরচে আপডেট করো — তোমার কাজ এই ফোনেই থাকবে।") +
      '</p><button class="btn block" id="updateGo">' + L("Update now", "এখনই আপডেট করো") + "</button></div>";
    document.body.appendChild(d);
    $("#updateGo").onclick = () => window.AndroidBridge && AndroidBridge.openUrl ? AndroidBridge.openUrl(updateUrl()) : window.open(updateUrl(), "_blank");
  }
}
function updateBanner() {
  const v = S.ver;
  if (!v || !APP.code || !(v.latest > APP.code)) return "";
  return '<button class="card row" style="width:100%;text-align:start" data-a="appUpdate"><span style="font-size:22px" aria-hidden="true">⬆️</span><span class="grow"><b>' + L("Update available", "নতুন আপডেট এসেছে") + (v.name ? " · " + esc(v.name) : "") + '</b><span class="small mute" style="display:block">' + L("Get the newest Prostuti from Google Play", "Google Play থেকে নতুন প্রস্তুতি নাও") + '</span></span><span class="small" style="color:var(--pri);font-weight:600">›</span></button>';
}
ACT.appUpdate = () => window.AndroidBridge && AndroidBridge.openUrl ? AndroidBridge.openUrl(updateUrl()) : window.open(updateUrl(), "_blank");
updateGate();
setTimeout(() => { checkVersion().catch(() => {}); sendErrors().catch(() => {}); }, 2500);
setTimeout(() => syncAll(false), 1500);
document.addEventListener("visibilitychange", () => { if (document.visibilityState === "visible" && Date.now() - (S.lastSync || 0) > 10 * 60000) syncAll(false); });
})();
