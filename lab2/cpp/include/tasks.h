#pragma once

#include <iosfwd>
#include <string>

bool runTask(const std::string& number, std::istream& input, std::ostream& output);
void arithmetic(std::istream& input, std::ostream& output);
void partitionTask(std::istream& input, std::ostream& output);
void subarrayTask(std::istream& input, std::ostream& output);
void treeTask(std::istream& input, std::ostream& output);
void hashBenchmark(std::istream& input, std::ostream& output);
void hashResizeDemo(std::istream& input, std::ostream& output);
void runLRU(std::istream& input, std::ostream& output);
