import test from "node:test";
import assert from "node:assert/strict";
import { operationalHint, splitAttrs, isDNValue, OPERATIONAL_HINTS, valueCount, valueCountTitle, formatCount, rangeInfo, rangeNotice, VALUE_PREVIEW } from "../js/entry-model.js";

const attrs = (...names) => names.map((name) => ({ name, values: ["x"] }));

test("operationalHint is case-insensitive and empty for unknown names", () => {
  assert.match(operationalHint("entryUUID"), /unique id/i);
  assert.match(operationalHint("MODIFYTIMESTAMP"), /last changed/i);
  assert.equal(operationalHint("mail"), "");
  assert.equal(operationalHint(""), "");
});

test("splitAttrs trusts the schema and keeps the order of each group", () => {
  const op = new Set(["entryUUID", "createTimestamp"]);
  const r = splitAttrs(attrs("cn", "entryUUID", "mail", "createTimestamp"), (n) => op.has(n));
  assert.deepEqual(r.user.map((a) => a.name), ["cn", "mail"]);
  assert.deepEqual(r.operational.map((a) => a.name), ["entryUUID", "createTimestamp"]);
});

test("splitAttrs falls back to the known names when the schema says nothing", () => {
  const r = splitAttrs(attrs("cn", "entryUUID", "modifyTimestamp", "whenCreated", "memberOf"));
  assert.deepEqual(r.operational.map((a) => a.name), ["entryUUID", "modifyTimestamp"]);
  assert.deepEqual(r.user.map((a) => a.name), ["cn", "whenCreated", "memberOf"]); // ordinary in AD / 389
});

test("a schema that says an attribute is ordinary wins over the known names", () => {
  const r = splitAttrs(attrs("entryUUID"), () => false);
  assert.equal(r.operational.length, 0);
});

test("every hint is a sentence", () => {
  for (const [k, v] of Object.entries(OPERATIONAL_HINTS)) { assert.equal(k, k.toLowerCase()); assert.match(v, /\.$/); }
});

test("isDNValue: the schema decides when it knows the attribute", () => {
  assert.equal(isDNValue("whatever", "uid=a,dc=x", "dn"), true);
  assert.equal(isDNValue("member", "uid=a,dc=x", "text"), false);
});

test("isDNValue without a schema: only well-known attributes and values that look like a DN", () => {
  assert.equal(isDNValue("member", "uid=a,dc=x", undefined), true);
  assert.equal(isDNValue("seeAlso", "cn=b,dc=x", null), true);
  assert.equal(isDNValue("description", "cn=b,dc=x", undefined), false);
  assert.equal(isDNValue("member", "not a dn", undefined), false);
});

test("the value counter appears from two values on", () => {
  assert.equal(valueCount(["a"]), "");
  assert.equal(valueCount([]), "");
  assert.equal(valueCount(undefined), "");
  assert.equal(valueCount(["a", "b"]), "2");
  assert.equal(valueCount(new Array(137).fill("x")), "137");
  assert.equal(valueCountTitle(["a", "b", "c"]), "3 values");
  assert.equal(valueCountTitle(["a"]), "");
});

test("big counts get thousands separators", () => {
  assert.equal(formatCount(5432), "5,432");
  assert.equal(valueCount(new Array(5432).fill("x")), "5,432");
  assert.equal(valueCountTitle(new Array(5432).fill("x")), "5,432 values");
  assert.ok(VALUE_PREVIEW > 0 && VALUE_PREVIEW <= 500);
});

test("an attribute the server sent in pieces is flagged, never counted as complete", () => {
  assert.deepEqual(rangeInfo("member;range=0-1499"), { from: 0, to: 1499, complete: false });
  assert.deepEqual(rangeInfo("member;range=1500-*"), { from: 1500, to: null, complete: true });
  assert.equal(rangeInfo("member"), null);
  assert.equal(rangeInfo("cn;lang-es"), null);
  const v = new Array(1500).fill("x");
  assert.equal(valueCount(v, "member;range=0-1499"), "1,500+");
  assert.match(valueCountTitle(v, "member;range=0-1499"), /more/);
  assert.equal(valueCount(v, "member;range=1500-*"), "1,500");
  assert.match(rangeNotice("member;range=0-1499", v), /1 to 1,500/);
  assert.equal(rangeNotice("member", v), "");
  assert.equal(rangeNotice("member;range=1500-*", v), "");
});
