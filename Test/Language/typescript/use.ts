// 確認遊戲專案取得的型別; 只編譯, 不執行
import { Sheeter } from "./sheet/sheeter.js";
import type { Value, ValueReader } from "./sheet/sheeter.js";

export async function use(): Promise<string[]> {
    const data: Sheeter = await Sheeter.load(async (name) => name);
    await Sheeter.load((name) => name);
    const reader: ValueReader = data.Value;
    const item: Value | undefined = reader.get(1);
    const key: number[] = reader.keys();
    const text: string[] = data.Word.keys();

    if (item === undefined) {
        return text;
    } // if

    const flag: boolean = item.Flag;
    const count: number = item.Count + item.Big + item.Rate + item.Far + key.length;
    const list: number[] = item.BigList;
    return [...item.TextList, item.Text, String(flag), String(count), String(list), String(reader.data.size)];
}
