// Dashboard copy and fallbacks that must match what the setup tool does
// (EchoMuse #1438, #1415; the parts EchoHome has).
//
//     node controller/tests/config_copy.test.mjs

import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const read = (...p) => readFileSync(join(root, ...p), "utf8");
const src = read("controller", "static", "dashboard.jsx");

let fails = 0;
const check = (name, ok) => {
  if (!ok) fails++;
  console.log(`${ok ? "ok  " : "FAIL"} ${name}`);
};

const a = src.indexOf("function DeviceConfigForm(");
const form = src.slice(a, src.indexOf("\n}\n", a));
check("the config form was found", a > 0 && form.length > 5000);

// A key missing from the config shows the shipped default, not a number of
// the page's own. Python literals, so only the plain scalars are compared.
const db = read("controller", "em_db.py");
const defaults = db.slice(db.indexOf("DEFAULT_DEVICE_CONFIG"));
let compared = 0;
for (const [, key, shown] of form.matchAll(/config\.(\w+) \?\? (true|false|-?[\d.]+)\b/g)) {
  const d = (defaults.match(new RegExp(`^    "${key}":\\s*(True|False|-?[\\d.]+)`, "m")) || [])[1];
  if (d === undefined) continue;
  compared++;
  const same = /^[TF]/.test(d) ? d.toLowerCase() === shown : Number(d) === Number(shown);
  check(`${key} unset shows ${shown}, the default is ${d}`, same);
}
check(`fallbacks compared (${compared})`, compared >= 5);

// SSH is one Echo's own: in the section's body it is locked while the section
// follows the fleet. uat/console_check.mjs clicks it; this says why it moved.
const adv = form.slice(form.indexOf('title="Advanced"'));
check("SSH sits outside the lockable body", /after=\{<>\s+\{subHeader\('SSH'\)\}/.test(adv));

check("the Docker update command names the published compose file",
      /CTRL_UPDATE_COMMAND = 'docker compose -f docker-compose\.deploy\.yml pull/.test(src)
      && src.includes("{!isIngress() && <pre"));
check("no message promises mDNS discovery", !/discover the controller via mDNS/.test(src));
check("the Approve box is not drawn from the text colour",
      !/linear-gradient\([^)]*var\(--text\)/.test(src));

console.log(fails ? "\nFAILED" : "\nall ok");
process.exit(fails ? 1 : 0);
