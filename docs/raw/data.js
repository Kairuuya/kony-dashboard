import fs from "node:fs";

const raw = fs.readFileSync("raw.json", "utf-8");

const masterWorkCenter = raw[0];
console.log(masterWorkCenter);
