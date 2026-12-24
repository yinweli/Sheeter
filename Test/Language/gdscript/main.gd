# 以產生的 GDScript 程式碼載入資料，說明見 Test/language_test.go
extends SceneTree


func _init() -> void:
	var argument: PackedStringArray = OS.get_cmdline_user_args()
	var directory: String = argument[0]
	var data: Sheeter = Sheeter.load(func(file: String) -> String: return FileAccess.get_file_as_string(directory.path_join(file)))

	if data == null:
		quit(1)
		return

	dump(data)
	print("---")
	var list: Array = JSON.parse_string(FileAccess.get_file_as_string(argument[1]))

	for item: Dictionary in list:
		# 失敗的原因顯示在標準錯誤，所以先寫出案例的名稱，由 Test/language_test.go 合併
		printerr("案例 ", item["Name"])
		var content: Variant = item["Content"]
		var result: Sheeter = Sheeter.load(func(file: String) -> Variant:
			return content if file == "sample.json" else FileAccess.get_file_as_string(directory.path_join(file)))
		print(item["Name"], "\t", "拒絕 " if result == null else "接受")

	printerr("案例 結束")
	check(data)
	quit()


# 輸出所有內容
func dump(data: Sheeter) -> void:
	for key: int in data.value.keys():
		var item: Sheeter.ValueRow = data.value.fetch(key)
		print("Value ", item.id)
		print("  Flag=", item.flag)
		print("  Count=", item.count)
		print("  Big=", item.big)
		print("  Rate=", single(item.rate))
		print("  Far=", double(item.far))
		print("  Text=", quote(item.text))
		print("  FlagList=", array(item.flag_list, str))
		print("  CountList=", array(item.count_list, str))
		print("  BigList=", array(item.big_list, str))
		print("  RateList=", array(item.rate_list, single))
		print("  FarList=", array(item.far_list, double))
		print("  TextList=", array(item.text_list, quote))

	for item: Sheeter.WordRow in data.word.data.values():
		print("Word ", quote(item.id), " ", quote(item.text))

	for item: Sheeter.NearRow in data.near.data.values():
		print("Near ", item.id)


# 確認其他規則
func check(data: Sheeter) -> void:
	require(data.value.fetch(99) == null and data.word.fetch("none") == null, "沒有這個索引時必須是 null")
	require(data.word.keys() == data.word.data.keys(), "data 的順序必須與 keys 相同")
	require(data.value.fetch(10).rate == 0.1, "float 不轉成 32 位元")
	require(Sheeter.load(Callable()) == null, "read 不能呼叫時必須失敗")


func require(condition: bool, message: String) -> void:
	if condition == false:
		print("錯誤：", message)
		OS.crash(message)


# 浮點數輸出二進位的內容，避免各語言的寫法不同
func single(value: float) -> String:
	var data: PackedByteArray = PackedFloat32Array([value]).to_byte_array()
	data.reverse()
	return data.hex_encode().to_upper()


func double(value: float) -> String:
	var data: PackedByteArray = PackedFloat64Array([value]).to_byte_array()
	data.reverse()
	return data.hex_encode().to_upper()


func quote(value: String) -> String:
	return "\"" + value.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "\\n").replace("\t", "\\t") + "\""


func array(value: Array, one: Callable) -> String:
	return "[" + ", ".join(value.map(func(item: Variant) -> String: return str(one.call(item)))) + "]"
