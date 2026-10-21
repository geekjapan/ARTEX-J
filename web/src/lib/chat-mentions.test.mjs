import { activeMention, mentionKinds, mentionSearch, mentionToken, selectedMentions } from "./chat-mentions.ts";
import assert from "node:assert/strict";
import test from "node:test";

test("mention trigger respects cursor placement without hijacking email", () => {
  assert.equal(activeMention("user@example.com", 16), null);
  const selected = "Selected @[Finding#1 X]";
  assert.equal(activeMention(selected, selected.length), null);
  assert.deepEqual(activeMention("See @Finding later", 12), { start: 4, end: 12, query: "Finding" });
  assert.equal(activeMention("@Finding\nnext line", 18), null);
});

test("English categories and aliases support keyword search", () => {
  assert.equal(mentionSearch("").categories.length, 9);
  assert.equal(mentionSearch("fin").categories[0].kind, "finding");
  assert.equal(mentionSearch("Finding").kind, "finding");
  assert.equal(mentionSearch("Finding SQL injection").query, "SQL injection");
  assert.equal(mentionSearch("ip 192.0.2.1").kind, "ip");
  assert.equal(mentionSearch("Endpoint GET /api").query, "GET /api");
  assert.equal(mentionSearch("api GET /api").kind, "endpoint");
  assert.equal(mentionSearch("acme.com").kind, "");
});

test("all English category tokens roundtrip", () => {
  assert.deepEqual(
    mentionKinds.map(({ label }) => label),
    ["Finding", "Asset", "Company", "Endpoint", "IP", "App", "Domain", "Subdomain", "Service"],
  );
  for (const item of mentionKinds) {
    const token = mentionToken({ kind: item.kind, id: 12, label: "Example" });
    assert.equal(token, `@[${item.label}#12 Example]`);
    assert.equal(selectedMentions(token)[0].kind, item.kind);
  }
});

test("tokens roundtrip labels and removing one reference preserves its neighbors", () => {
  const first = mentionToken({ kind: "finding", id: 12, label: "Title[1]\nDescription" });
  const second = mentionToken({ kind: "ip", id: 13, label: "192.0.2.1" });
  const value = `Analyze ${first} and ${second}`;
  const selected = selectedMentions(value);
  assert.equal(selected.length, 2);
  assert.equal(selected[0].kind, "finding");
  assert.equal(selected[0].id, "12");
  assert.equal(selected[0].text, "Title（1） Description");
  assert.equal(selected[1].kind, "ip");
  const next = value.slice(0, selected[0].start) + value.slice(selected[0].start + selected[0].token.length);
  assert.equal(selectedMentions(next)[0].token, second);
});
