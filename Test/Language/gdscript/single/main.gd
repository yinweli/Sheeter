# 只有一張表格與整數索引，確認沒有因為用不到的程式碼而產生警告
extends SceneTree


func _init() -> void:
	var data: Sheeter = Sheeter.load(func(_file: String) -> String: return "{\"1\": {\"ID\": 1, \"Cost\": 2}}")
	quit(0 if data != null and data.only.fetch(1).cost == 2 else 1)
