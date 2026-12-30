// Holds texts of plugin.json to schema/plugin.schema.json: a list of texts on stdin, a list
// of what does not fit on stdout, "" for one that fits. It knows the words that the schema
// uses and stops at any other.
import fs from "node:fs";

const schema = JSON.parse(fs.readFileSync(new URL("../../../schema/plugin.schema.json", import.meta.url), "utf8"));
const kinds = {
  object: v => v !== null && typeof v === "object" && !Array.isArray(v), array: Array.isArray, string: v => typeof v === "string",
  boolean: v => typeof v === "boolean", number: v => typeof v === "number", integer: Number.isInteger,
};
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
const length = v => [...v].length;
const patterns = {};
const words = new Set(`$defs $schema $id $comment title description format if then else additionalProperties $ref type const enum pattern minLength
  maxLength minimum maximum exclusiveMinimum minItems maxItems uniqueItems items contains required dependentRequired minProperties maxProperties
  properties propertyNames allOf anyOf oneOf not`.split(/\s+/));

// fault is the first thing wrong with v, or "".
function fault(s, v, at = "") {
  if (typeof s === "boolean") return s ? "" : `${at}: is not allowed`;
  for (const word in s) if (!words.has(word)) throw new Error("the schema has a new word: " + word);
  const text = kinds.string(v), list = kinds.array(v), object = kinds.object(v), number = kinds.number(v);
  const fits = part => !fault(part, v, at), own = name => object && Object.hasOwn(v, name);
  const bad = word => `${at}: ${word} ${JSON.stringify(s[word])?.slice(0, 200)}`;
  if (s.$ref) { const f = fault(schema.$defs[s.$ref.split("/").pop()], v, at); if (f) return f; }
  if (s.type && !kinds[s.type](v)) return bad("type");
  if ("const" in s && !same(s.const, v)) return bad("const");
  if (s.enum && !s.enum.some(one => same(one, v))) return bad("enum");
  if (text && s.pattern && !(patterns[s.pattern] ??= new RegExp(s.pattern, "u")).test(v)) return bad("pattern");
  if (text && length(v) < s.minLength) return bad("minLength");
  if (text && length(v) > s.maxLength) return bad("maxLength");
  if (number && v < s.minimum) return bad("minimum");
  if (number && v > s.maximum) return bad("maximum");
  if (number && v <= s.exclusiveMinimum) return bad("exclusiveMinimum");
  if (list && v.length < s.minItems) return bad("minItems");
  if (list && v.length > s.maxItems) return bad("maxItems");
  if (list && s.uniqueItems && v.some((one, i) => v.slice(0, i).some(other => same(one, other)))) return bad("uniqueItems");
  if (list && s.contains && !v.some(one => !fault(s.contains, one))) return bad("contains");
  if (list && s.items) for (const [i, one] of v.entries()) { const f = fault(s.items, one, `${at}[${i}]`); if (f) return f; }
  if (object) {
    for (const name of s.required ?? []) if (!own(name)) return `${at}: ${name} is missing`;
    for (const [name, others] of Object.entries(s.dependentRequired ?? {})) if (own(name) && !others.every(own)) return bad("dependentRequired");
    if (Object.keys(v).length < s.minProperties) return bad("minProperties");
    if (Object.keys(v).length > s.maxProperties) return bad("maxProperties");
    for (const name in v) {
      const known = Object.hasOwn(s.properties ?? {}, name);
      const f = known && fault(s.properties[name], v[name], `${at}.${name}`) || s.propertyNames && fault(s.propertyNames, name, `${at}.${name}`) ||
        !known && "additionalProperties" in s && fault(s.additionalProperties, v[name], `${at}.${name}`);
      if (f) return f;
    }
  }
  for (const part of s.allOf ?? []) { const f = fault(part, v, at); if (f) return f; }
  if (s.anyOf && !s.anyOf.some(fits)) return bad("anyOf");
  if (s.oneOf && s.oneOf.filter(fits).length !== 1) return bad("oneOf");
  if (s.not && fits(s.not)) return bad("not");
  if (s.if) { const branch = fits(s.if) ? s.then : s.else; if (branch) return fault(branch, v, at); }
  return "";
}

console.log(JSON.stringify(JSON.parse(fs.readFileSync(0, "utf8")).map(text => fault(schema, JSON.parse(text)))));
