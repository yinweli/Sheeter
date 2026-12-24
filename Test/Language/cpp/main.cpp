// 以產生的 C++ 程式碼載入資料，說明見 Test/language_test.go
#include "sheet/sheeter.h"

#include <clocale>
#include <cstdio>
#include <cstring>
#include <fstream>
#include <iostream>
#include <iterator>
#include <optional>
#include <stdexcept>
#include <type_traits>
#include <utility>

#include <nlohmann/json.hpp>

#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#endif

namespace {

std::string open(const std::string& path) {
    std::ifstream file(path, std::ios::binary);

    if (file.is_open() == false) {
        throw std::runtime_error("cannot open");
    }

    return std::string(std::istreambuf_iterator<char>(file), {});
}

// 浮點數輸出二進位的內容，避免各語言的寫法不同
template <typename T, typename U>
std::string bits(U value, const char* format) {
    T number = 0;
    static_assert(sizeof(T) == sizeof(U), "size");
    std::memcpy(&number, &value, sizeof(T));
    char text[32];
    std::snprintf(text, sizeof(text), format, static_cast<unsigned long long>(number));
    return text;
}

std::string show(bool value) { return value ? "true" : "false"; }
std::string show(std::int32_t value) { return std::to_string(value); }
std::string show(std::int64_t value) { return std::to_string(value); }
std::string show(float value) { return bits<std::uint32_t>(value, "%08llX"); }
std::string show(double value) { return bits<std::uint64_t>(value, "%016llX"); }

std::string show(const std::string& value) {
    std::string result = "\"";

    for (const char itor : value) {
        switch (itor) {
        case '\\': result += "\\\\"; break;
        case '"': result += "\\\""; break;
        case '\n': result += "\\n"; break;
        case '\t': result += "\\t"; break;
        default: result += itor;
        }
    }

    return result + "\"";
}

template <typename T>
std::string show(const std::vector<T>& value) {
    std::string result;

    for (const auto& itor : value) {
        result += (result.empty() ? "" : ", ") + show(static_cast<const T&>(itor));
    }

    return "[" + result + "]";
}

void dump(const sheeter::Sheeter& data) {
    for (const auto key : data.Value.Keys()) {
        const auto* item = data.Value.Get(key);
        std::cout << "Value " << show(item->ID) << "\n";
        std::cout << "  Flag=" << show(item->Flag) << "\n";
        std::cout << "  Count=" << show(item->Count) << "\n";
        std::cout << "  Big=" << show(item->Big) << "\n";
        std::cout << "  Rate=" << show(item->Rate) << "\n";
        std::cout << "  Far=" << show(item->Far) << "\n";
        std::cout << "  Text=" << show(item->Text) << "\n";
        std::cout << "  FlagList=" << show(item->FlagList) << "\n";
        std::cout << "  CountList=" << show(item->CountList) << "\n";
        std::cout << "  BigList=" << show(item->BigList) << "\n";
        std::cout << "  RateList=" << show(item->RateList) << "\n";
        std::cout << "  FarList=" << show(item->FarList) << "\n";
        std::cout << "  TextList=" << show(item->TextList) << "\n";
    }

    for (const auto& itor : data.Word.Data) {
        std::cout << "Word " << show(itor.second.ID) << " " << show(itor.second.Text) << "\n";
    }

    for (const auto& itor : data.Near.Data) {
        std::cout << "Near " << show(itor.second.ID) << "\n";
    }

    for (const auto& itor : data.Far.Data) {
        std::cout << "Far " << show(itor.second.ID) << " " << show(itor.second.Big) << " " << show(itor.second.BigList) << "\n";
    }
}

std::optional<std::string> failed(const std::function<std::string(const std::string&)>& read) {
    try {
        sheeter::Sheeter::Load(read);
    } catch (const std::runtime_error& error) {
        return error.what();
    }

    return std::nullopt;
}

void require(bool condition, const char* message) {
    if (condition == false) {
        throw std::logic_error(message);
    }
}

// 確認其他規則
void check(const sheeter::Sheeter& data, const std::function<std::string(const std::string&)>& read) {
    require(data.Value.Get(99) == nullptr && data.Word.Get("none") == nullptr, "missing key must be nullptr");
    require(failed(nullptr).has_value(), "empty read must fail");
    const auto denied = failed([](const std::string&) -> std::string { throw std::runtime_error("denied"); });
    require(denied.has_value() && denied->find("denied") != std::string::npos && denied->find(".json") != std::string::npos, "must keep the reason");
    require(failed([](const std::string&) -> std::string { throw 1; }).has_value(), "unknown exception must fail");
    require(failed([](const std::string&) { return std::string("{\"\xFF\": {}}"); }).has_value(), "invalid UTF-8 must fail");

    // 使用逗號當小數點的地區設定不影響結果；電腦沒有這個設定時略過
    if (std::setlocale(LC_ALL, "de_DE.UTF-8") != nullptr) {
        const auto other = sheeter::Sheeter::Load(read);
        const auto same = other.Value.Get(10)->Far == data.Value.Get(10)->Far;
        std::setlocale(LC_ALL, "C");
        require(same, "locale must not change the result");
    }
}

} // namespace

int main(int argc, char** argv) {
#ifdef _WIN32
    _setmode(_fileno(stdout), _O_BINARY);
#endif

    try {
        require(argc == 3, "usage: program <data> <failed>");
        const std::string directory = argv[1];
        const auto read = [&directory](const std::string& name) { return open(directory + "/" + name); };
        const auto data = sheeter::Sheeter::Load(read);
        dump(data);
        std::cout << "---\n";
        const auto list = nlohmann::json::parse(open(argv[2]));

        for (const auto& itor : list) {
            const auto error = failed([&](const std::string& name) {
                if (name != "sample.json") {
                    return read(name);
                }

                if (itor.at("Content").is_null()) {
                    throw std::runtime_error("missing");
                }

                return itor.at("Content").get<std::string>();
            });
            std::cout << itor.at("Name").get<std::string>() << "\t" << (error ? "\xE6\x8B\x92\xE7\xB5\x95 " + *error : "\xE6\x8E\xA5\xE5\x8F\x97") << "\n"; // 拒絕、接受
        }

        check(data, read);
    } catch (const std::exception& error) {
        std::cerr << error.what() << "\n";
        return 1;
    }

    return 0;
}
