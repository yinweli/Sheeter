// 以產生的 TypeScript 程式碼載入資料, 說明見 Test/language_test.go
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { Sheeter } from "./output/old/sheet/sheeter.js";

const [directory, path] = process.argv.slice(2);
const read = (name) => readFile(join(directory, name), "utf8");
const data = await Sheeter.load(read);
const output = [];

for (const k of data.Value.keys()) {
    const item = data.Value.get(k);
    output.push(`Value ${item.ID}`);
    output.push(`  Flag=${item.Flag}`);
    output.push(`  Count=${item.Count}`);
    output.push(`  Big=${item.Big}`);
    output.push(`  Rate=${float(item.Rate)}`);
    output.push(`  Far=${double(item.Far)}`);
    output.push(`  Text=${text(item.Text)}`);
    output.push(`  FlagList=${list(item.FlagList, String)}`);
    output.push(`  CountList=${list(item.CountList, String)}`);
    output.push(`  BigList=${list(item.BigList, String)}`);
    output.push(`  RateList=${list(item.RateList, float)}`);
    output.push(`  FarList=${list(item.FarList, double)}`);
    output.push(`  TextList=${list(item.TextList, text)}`);
} // for

for (const k of data.Word.keys()) {
    output.push(`Word ${text(data.Word.get(k).ID)} ${text(data.Word.get(k).Text)}`);
} // for

for (const k of data.Near.keys()) {
    output.push(`Near ${data.Near.get(k).ID}`);
} // for

output.push("---");

for (const itor of JSON.parse(await readFile(path, "utf8"))) {
    const error = await failed((name) => (name === "sample.json" ? itor.Content : read(name)));
    output.push(`${itor.Name}\t${error === undefined ? "接受" : `拒絕 ${error.replaceAll("\n", " ")}`}`);
} // for

require(data.Value.get(99) === undefined && data.Word.get("none") === undefined, "沒有這個索引時必須是 undefined");
require(String(data.Word.keys()) === String([...data.Word.data.keys()]), "data 的順序必須與 keys 相同");
require(data.Value.get(10).Rate === 0.1, "float 必須維持 JSON 的數值");

for (const itor of [() => { throw new Error("沒有權限"); }, () => Promise.reject(new Error("沒有權限"))]) {
    const error = await failed(itor);
    require(error.includes(".json") && error.includes("沒有權限"), "必須保留原本的原因");
} // for

// 同時讀取所有檔案, 不等待前一個完成
let count = 0;
const name = await failed(() => { count++; return Promise.resolve().then(() => String(count)); });
require(count > 10 && name !== undefined, "必須同時讀取所有檔案");
console.log(output.join("\n"));

async function failed(read) {
    try {
        await Sheeter.load(read);
        return undefined;
    } catch (error) {
        require(error instanceof Error, "必須以 Error 拒絕");
        return error.message;
    } // try
}

function require(condition, message) {
    if (condition === false) {
        throw new Error(message);
    } // if
}

// 浮點數輸出二進位的內容, 避免各語言的寫法不同
function float(value) {
    const view = new DataView(new ArrayBuffer(4));
    view.setFloat32(0, value);
    return view.getUint32(0).toString(16).toUpperCase().padStart(8, "0");
}

function double(value) {
    const view = new DataView(new ArrayBuffer(8));
    view.setFloat64(0, value);
    return view.getBigUint64(0).toString(16).toUpperCase().padStart(16, "0");
}

function text(value) {
    return `"${value.replaceAll("\\", "\\\\").replaceAll('"', '\\"').replaceAll("\n", "\\n").replaceAll("\t", "\\t")}"`;
}

function list(value, one) {
    return `[${value.map(one).join(", ")}]`;
}
