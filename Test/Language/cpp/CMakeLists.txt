cmake_minimum_required(VERSION 3.20)
project(Sheeter LANGUAGES CXX)

# JSON 是 nlohmann/json 的版本，HASH 是它的 SHA256；STANDARD 是 C++ 的版本
file(DOWNLOAD "https://github.com/nlohmann/json/releases/download/v${JSON}/json.hpp" "${CMAKE_BINARY_DIR}/include/nlohmann/json.hpp" EXPECTED_HASH "SHA256=${HASH}")

add_library(single STATIC single/sheeter.cpp)
add_executable(program main.cpp sheet/sheeter.cpp)

foreach(target single program)
    target_compile_features(${target} PRIVATE cxx_std_${STANDARD})
    set_target_properties(${target} PROPERTIES CXX_EXTENSIONS OFF)
    target_include_directories(${target} SYSTEM PRIVATE "${CMAKE_BINARY_DIR}/include")

    if(MSVC) # 不指定原始碼的編碼，確認不依賴專案的設定
        target_compile_options(${target} PRIVATE /W4 /WX /permissive- /external:W0)
    else()
        target_compile_options(${target} PRIVATE -Wall -Wextra -Wpedantic -Wshadow -Wconversion -Werror)
    endif()
endforeach()

set_target_properties(program PROPERTIES RUNTIME_OUTPUT_DIRECTORY "${CMAKE_BINARY_DIR}$<0:>")
