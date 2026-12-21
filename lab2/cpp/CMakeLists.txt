cmake_minimum_required(VERSION 3.10)
project(lab2 LANGUAGES CXX)

add_executable(dbms-cpp
    src/main.cpp src/tasks.cpp src/task1.cpp src/task2.cpp src/task3.cpp
    src/task4.cpp src/task5.cpp src/task6_1.cpp src/task6_2.cpp src/task7.cpp
    src/hash_table.cpp src/bst.cpp
    src/array.cpp src/dlist.cpp src/flist.cpp src/queue.cpp src/stack.cpp
    src/string_set.cpp src/fbt.cpp
)
target_include_directories(dbms-cpp PRIVATE include)
target_compile_features(dbms-cpp PRIVATE cxx_std_17)
target_compile_options(dbms-cpp PRIVATE -Wall -Wextra -Wpedantic)
