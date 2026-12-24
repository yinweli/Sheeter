"""以產生的 Python 程式碼載入資料，說明見 Test/language_test.go"""

import json
import struct
import sys
from collections.abc import Callable, Iterable
from pathlib import Path
from typing import TypeVar, cast

from sheet.sheeter import Sheeter, Value, ValueReader
from single.sheeter import Sheeter as Single

T = TypeVar("T")


def main() -> None:
    directory = Path(sys.argv[1])
    data = Sheeter.load(lambda name: (directory / name).read_bytes())
    output = dump(data)
    output.append("---")

    for itor in cast("list[dict[str, str | None]]", json.loads(Path(sys.argv[2]).read_bytes())):
        content = itor["Content"]

        def read(name: str, content: str | None = content) -> str | bytes:
            return cast(str, content) if name == "sample.json" else (directory / name).read_bytes()

        error = failed(read)
        output.append(f"{itor['Name']}\t" + ("接受" if error is None else "拒絕 " + str(error).replace("\n", " ")))

    check(data, directory)
    sys.stdout.buffer.write(("\n".join(output) + "\n").encode())


def dump(data: Sheeter) -> list[str]:
    """輸出所有內容"""
    output: list[str] = []
    reader: ValueReader = data.Value

    for k in reader.keys():
        item = reader.data[k]
        output.append(f"Value {item.ID}")
        output.append(f"  Flag={flag(item.Flag)}")
        output.append(f"  Count={item.Count}")
        output.append(f"  Big={item.Big}")
        output.append(f"  Rate={single(item.Rate)}")
        output.append(f"  Far={double(item.Far)}")
        output.append(f"  Text={text(item.Text)}")
        output.append(f"  FlagList={array(item.FlagList, flag)}")
        output.append(f"  CountList={array(item.CountList, str)}")
        output.append(f"  BigList={array(item.BigList, str)}")
        output.append(f"  RateList={array(item.RateList, single)}")
        output.append(f"  FarList={array(item.FarList, double)}")
        output.append(f"  TextList={array(item.TextList, text)}")

    for word in data.Word.data.values():
        output.append(f"Word {text(word.ID)} {text(word.Text)}")

    for near in data.Near.data.values():
        output.append(f"Near {near.ID}")

    for far in data.Far.data.values():
        output.append(f"Far {far.ID} {far.Big} {array(far.BigList, str)}")

    return output


def check(data: Sheeter, directory: Path) -> None:
    """確認其他規則"""
    item = cast(Value, data.Value.get(1))
    require(data.Value.get(99) is None and data.Word.get("none") is None, "沒有這個索引時必須是 None")
    require(data.Word.keys() == list(data.Word.data), "data 的順序必須與 keys 相同")
    require(cast(Value, data.Value.get(10)).Rate == 0.1, "float 必須維持 JSON 的數值")
    require(type(item.Rate) is float and type(item.Far) is float, "整數內容也必須是 float")
    Sheeter.load(lambda name: (directory / name).read_text("utf-8"))
    only = Single.load(lambda _: '{"1": {"ID": 1, "Cost": 2}}').Only.get(1)
    require(only is not None and only.Cost == 2, "只有一張表格時必須能載入")
    cause = OSError("沒有權限")

    def denied(_: str) -> str:
        raise cause

    error = failed(denied)
    require(error is not None and error.__cause__ is cause and ".json" in str(error), "必須保留原本的例外")
    require(failed(lambda _: b"\xff") is not None, "不是 UTF-8 時必須失敗")

    try:
        setattr(item, "Cots", 1)
    except AttributeError:
        return

    raise RuntimeError("指定不存在的欄位時必須失敗")


def failed(read: Callable[[str], str | bytes]) -> ValueError | None:
    try:
        Sheeter.load(read)
    except ValueError as error:
        return error

    return None


def require(condition: bool, message: str) -> None:
    if not condition:
        raise RuntimeError(message)


def flag(value: bool) -> str:
    return "true" if value else "false"


def single(value: float) -> str:
    """浮點數輸出二進位的內容，避免各語言的寫法不同"""
    return struct.pack(">f", value).hex().upper()


def double(value: float) -> str:
    return struct.pack(">d", value).hex().upper()


def text(value: str) -> str:
    return '"' + value.replace("\\", "\\\\").replace('"', '\\"').replace("\n", "\\n").replace("\t", "\\t") + '"'


def array(value: Iterable[T], one: Callable[[T], str]) -> str:
    return "[" + ", ".join(one(itor) for itor in value) + "]"


main()
